package handlers

import (
	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"context"
	"fmt"

	tele "gopkg.in/telebot.v4"
)

func ProfileHandler(c tele.Context) error {
	if c.Message().Chat.ID != config.GroupID {
		return c.Reply("Эта команда доступна только в чате @GRCMLBB.")
	}
	userID := c.Sender().ID
	ctx := context.Background()

	errChan := make(chan error, 1)
	sugarChan := make(chan any, 1)
	stolichnayaChan := make(chan any, 1)
	nameChan := make(chan any, 1)
	emojiChan := make(chan any, 1)

	go func() {
		sugar, err := functions.GetColumnByID(ctx, "users", "sugar", int(userID))
		if err != nil {
			errChan <- err
			return
		}
		sugarChan <- sugar
	}()

	go func() {
		stolichnaya, err := functions.GetColumnByID(ctx, "users", "stolichnaya", int(userID))
		if err != nil {
			errChan <- err
			return
		}
		stolichnayaChan <- stolichnaya
	}()

	go func() {
		name, err := functions.GetColumnByID(ctx, "users", "name", int(userID))
		if err != nil {
			errChan <- err
			return
		}
		nameChan <- name
	}()

	go func() {
		emoji, err := functions.GetColumnByID(ctx, "users", "emoji", int(userID)) // Получаем данные эмодзи
		if err != nil {
			errChan <- err
			return
		}
		emojiChan <- emoji
	}()

	var sugar, stolichnaya, name, emoji any

	select {
	case err := <-errChan:
		return err
	case sugar = <-sugarChan:
	}

	select {
	case err := <-errChan:
		return err
	case stolichnaya = <-stolichnayaChan:
	}

	select {
	case err := <-errChan:
		return err
	case name = <-nameChan:
	}

	select {
	case err := <-errChan:
		return err
	case emoji = <-emojiChan: // Получаем эмодзи
	}

	sugarStr := fmt.Sprintf("%v", sugar.([]any)[0])
	stolichnayaStr := fmt.Sprintf("%v", stolichnaya.([]any)[0])

	displayName := c.Sender().FirstName
	if name != nil && len(name.([]any)) > 0 && name.([]any)[0] != nil {
		nameStr := fmt.Sprintf("%s", name.([]any)[0])
		displayName = nameStr
	}

	mention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", userID, displayName)

	// Заменяем стандартный эмодзи на значение из столбца "emoji", если оно есть
	emojiStr := "👤" // Стандартное значение
	if emoji != nil && len(emoji.([]any)) > 0 && emoji.([]any)[0] != nil {
		emojiStr = fmt.Sprintf("%s", emoji.([]any)[0]) // Эмодзи из столбца "emoji"
	}

	profileText := fmt.Sprintf(`<b>%s Аккаунт %s</b>

💰 Мешков сахара: <b>%s</b>
🍾 Столичной: <b>%s</b>`, emojiStr, mention, sugarStr, stolichnayaStr)

	c.Delete()
	return c.Send(
		&tele.Photo{
			File:    tele.FromDisk("static/media/alice.jpg"),
			Caption: profileText,
		}, tele.ModeHTML,
	)
}
