package middlewares

import (
	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"slices"
	"strings"

	tele "gopkg.in/telebot.v4"
)

func LinkMentionMiddleware(next tele.HandlerFunc) tele.HandlerFunc {
	return func(c tele.Context) error {
		sender := c.Sender()
		ctx := context.Background()
		if c.Message().Chat.ID == config.GroupID {
			if sender != nil {
				exists, err := functions.UserExists(ctx, int(sender.ID))
				if err != nil {
					return err
				}
				if !exists {
					var newErr error
					_, newErr = functions.CreateUser(ctx, int(sender.ID))
					if newErr != nil {
						return newErr
					}
				}
			}

			if sender != nil {
				member, err := c.Bot().ChatMemberOf(c.Chat(), sender)
				if err == nil && (member.Role == "administrator" || member.Role == "creator") {
					return next(c)
				}
			}

			if c.Message().Chat.ID != config.GroupID {
				return next(c)
			}

			if c.Message().OriginalChat != nil && c.Message().OriginalChat.Username == "DVACHESLA" {
				return next(c)
			}

			if c.Message().SenderChat != nil {
				senderChatID := fmt.Sprintf("%d", c.Message().SenderChat.ID)
				isException := slices.Contains(config.ChannelExceptions, senderChatID)
				if !isException {
					c.Delete()
					return nil
				}
			}

			text := c.Message().Text
			if c.Message().Caption != "" {
				text = c.Message().Caption
			}

			entities := append(c.Message().Entities, c.Message().CaptionEntities...)
			for _, entity := range entities {
				entityText := text[entity.Offset : entity.Offset+entity.Length]
				if containsAny(entityText, config.Exceptions) {
					continue
				}
				if entity.Type == "url" || entity.Type == "text_link" {
					c.Delete()
					c.Bot().Send(&tele.Chat{ID: config.SupportID},
						fmt.Sprintf(
							"🗑 Удалено сообщение! \n👤 %s %s (@%s) \n\n%s",
							c.Sender().FirstName,
							c.Sender().LastName,
							c.Sender().Username,
							text,
						),
					)
					return nil
				}
			}
			return next(c)
		}
		return next(c)
	}
}

func containsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}
