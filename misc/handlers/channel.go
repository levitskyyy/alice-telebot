package handlers

import (
	"alica-telebot/config"

	tele "gopkg.in/telebot.v4"
)

func MessageChannelHandler(c tele.Context) error {
	if c.Message().Chat.ID == -1002241952659 {
		msg1, err := c.Bot().Forward(&tele.Chat{ID: config.GroupID}, c.Message(), &tele.SendOptions{ThreadID: 3})
		if err != nil {
			return err
		}
		if err := c.Bot().Pin(msg1); err != nil {
			return err
		}

		msg2, err := c.Bot().Forward(&tele.Chat{ID: config.GroupID}, c.Message(), &tele.SendOptions{ThreadID: 11})
		if err != nil {
			return err
		}
		if err := c.Bot().Pin(msg2); err != nil {
			return err
		}
	}

	return nil
}
