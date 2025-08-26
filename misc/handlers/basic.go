package handlers

import (
	"fmt"
	"math/rand"

	"alica-telebot/config"

	tele "gopkg.in/telebot.v4"
)

func FunctionsHandler(c tele.Context) error {
	if c.Message().Chat.ID != config.GroupID {
		return c.Reply("Эта команда доступна только в чате @GRCMLBB.")
	}
	message := `<a href='https://telegra.ph/Spisok-funkcij-Alisy-03-15'>Список доступных команд</a>`
	return c.Send(message, tele.ModeHTML)
}

func RulesHandler(c tele.Context) error {
	if c.Message().Chat.ID != config.GroupID {
		return c.Reply("Эта команда доступна только в чате @GRCMLBB.")
	}

	//if c.Message().ReplyTo != nil && c.Message().ReplyTo.Sender.ID != c.Message().Sender.ID {
	//	sender := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", c.Message().Sender.ID, c.Message().Sender.FirstName)
	//	target := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", c.Message().ReplyTo.Sender.ID, c.Message().ReplyTo.Sender.FirstName)
	//	message := fmt.Sprintf("‼️ %s хочет, чтобы %s ознакомился(-ась) с правилами чата:\n\n%s", sender, target, config.RulesMessage)
	//	c.Delete()
	//	_, err := c.Bot().Send(&tele.Chat{ID: config.GroupID}, message, tele.ModeHTML)
	//	return err
	//}

	c.Delete()
	sender := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", c.Message().Sender.ID, c.Message().Sender.FirstName)
	_, err := c.Bot().Send(&tele.Chat{ID: config.GroupID}, fmt.Sprintf("‼️ %s, правила нашего чата: \n\n%s", sender, config.RulesMessage), tele.ModeHTML)
	return err
}

func StartHandler(c tele.Context) error {
	if c.Message().Chat.Type != "private" {
		return nil
	}
	message := config.StartMessages[rand.Intn(len(config.StartMessages))]
	return c.Send(message)
}
