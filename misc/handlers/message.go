package handlers

import (
	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	tele "gopkg.in/telebot.v4"
)

// MessageHandler обрабатывает входящие сообщения и отвечает на них
func MessageHandler(c tele.Context) error {
	ctx := context.Background()
	if c.Message().Chat.Type == "private" {
		c.Bot().Forward(&tele.Chat{ID: config.SupportID}, c.Message())
		c.Bot().Send(&tele.Chat{ID: config.SupportID}, fmt.Sprintf("%d", c.Sender().ID))

		c.Reply("Ваше сообщение успешно отправлено в предложку DVACHE!")
	}

	if c.Message().Chat.ID == config.SupportID {
		if c.Message().Sender.ID == 707693258 && c.Message().Text == `📝 Команда отключена.
Ограничение: Раздел «Раздел Правила» (45)
` {
			return c.Delete()
		}
		if c.Message().ReplyTo != nil {
			userIDText := c.Message().ReplyTo.Text
			userID, err := strconv.ParseInt(userIDText, 10, 64)
			if err != nil {
				return c.Reply("Ошибка при получении ID пользователя.")
			}
			_, err = c.Bot().Send(&tele.Chat{ID: userID}, "💬 "+c.Message().Text)
			if err != nil {
				return c.Reply("Не удалось отправить сообщение пользователю.")
			}
		}
	}

	if c.Message().Chat.ID == config.GroupID {
		randomFloat := rand.Float64()
		if randomFloat <= 0.1 {
			randomSugar := rand.Intn(50) + 1
			functions.AddSugar(ctx, int(c.Sender().ID), randomSugar)
		}

		if c.Message().ReplyTo != nil {
			if c.Message().ReplyTo.Sender.Username == config.BotUsername {
				userName := c.Message().Sender.Username
				replyText, err := functions.GenerateResponseWithTimeout(c.Message().Chat.ID, c.Message().Sender.FirstName, c.Message().Text, userName, int(c.Sender().ID))
				if err == nil {
					sentences := strings.Split(replyText, "|")
					for _, sentence := range sentences {
						sentence = strings.TrimSpace(sentence)
						if sentence != "" {
							time.Sleep(time.Duration(rand.Float64() * float64(time.Second)))
							if err := c.Send(sentence, tele.ModeMarkdown, tele.NoPreview); err != nil {
								return err
							}
						}
					}
					return nil
				}
			}
		}

		triggerWords := []string{"алиса", "бот", "алиска", "алисочка"}

		messageWords := strings.Fields(strings.ToLower(c.Message().Text))

		for _, word := range messageWords {
			cleanWord := strings.Trim(word, ".,!?\"'()[]{}:;")
			for _, trigger := range triggerWords {
				if cleanWord == trigger {
					userName := c.Message().Sender.Username
					replyText, err := functions.GenerateResponseWithTimeout(c.Message().Chat.ID, c.Message().Sender.FirstName, c.Message().Text, userName, int(c.Sender().ID))
					if err == nil {
						sentences := strings.Split(replyText, "|")
						for _, sentence := range sentences {
							sentence = strings.TrimSpace(sentence)
							if sentence != "" {
								time.Sleep(time.Duration(rand.Float64() * float64(time.Second)))
								useReply := rand.Float64() < 0.7
								if useReply {
									if err := c.Reply(sentence, tele.ModeMarkdown, tele.NoPreview); err != nil {
										return err
									}
								} else {
									if err := c.Send(sentence, tele.ModeMarkdown, tele.NoPreview); err != nil {
										return err
									}
								}
							}
						}
						return nil
					}
				}
			}
		}
	}

	return nil
}
