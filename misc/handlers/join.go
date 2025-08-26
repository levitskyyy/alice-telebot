package handlers

import (
	"alica-telebot/config"
	"fmt"
	"log"
	"time"

	tele "gopkg.in/telebot.v4"
)

func JoinHandler(c tele.Context) error {
	if c.Message().Chat.ID != config.GroupID {
		return nil
	}

	userID := c.Sender().ID
	username := c.Sender().FirstName
	mention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", userID, username)

	messageText := fmt.Sprintf(
		"Привет, бака %s! 👋\n\n"+
			"Ты попал в чат канала @DVACHESLA\n\n"+
			"Меня заставили приветствовать тут всяких проходимцев, поэтому, так уж и быть, чувствуй себя как дома, но смотри мне, будешь дурить, мало не покажется! 😈", mention)

	sentMessage, _ := c.Bot().Send(&tele.Chat{ID: config.GroupID}, messageText, tele.ModeHTML, tele.NoPreview)
	go c.Delete()

	go func() {
		time.Sleep(45 * time.Second)
		err := c.Bot().Delete(sentMessage)
		if err != nil {
			log.Printf("Error deleting message: %v", err)
		}
	}()

	return nil
}
