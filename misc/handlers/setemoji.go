package handlers

import (
	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	tele "gopkg.in/telebot.v4"
)

func isOnlyEmoji(text string) bool {
	emojiRegex := regexp.MustCompile(`^[\p{So}\p{Sk}]+$`)
	return emojiRegex.MatchString(text)
}

func SetEmojiHandler(c tele.Context) error {
	if c.Message().Chat.ID != config.GroupID {
		return c.Reply("Эта команда доступна только в чате @GRCMLBB.")
	}
	message := strings.SplitN(c.Message().Text, " ", 2)
	if len(message) < 2 {
		return c.Reply("Пожалуйста, укажите эмодзи для установки.")
	}
	emoji := strings.TrimSpace(message[1])

	if utf8.RuneCountInString(emoji) > 2 {
		return c.Reply("В эмодзи можно установить не более 2 символов.")
	}
	if !isOnlyEmoji(emoji) {
		err := c.Send("❌ Можно установить только эмодзи!")
		return err
	}

	userID := int(c.Sender().ID)
	ctx := context.Background()

	sugarData, err := functions.GetColumnByID(ctx, "users", "sugar", userID)
	if err != nil {
		_ = c.Send("❌ Ошибка при получении данных сахара!")
		return err
	}

	sugarStr := fmt.Sprintf("%v", sugarData[0])
	var sugar int
	fmt.Sscanf(sugarStr, "%d", &sugar)

	if sugar < 5000 {
		return c.Reply("❌ У вас недостаточно сахара для установки эмодзи. Нужно минимум 5000 сахара.")
	}

	_, err = functions.RemSugar(ctx, userID, 5000)
	if err != nil {
		_ = c.Send(c.Chat(), "❌ Ошибка при списании сахара!")
		return err
	}

	_, err = functions.UpdateColumnByID(ctx, "emoji", emoji, userID)
	if err != nil {
		_ = c.Send(c.Chat(), "❌ Ошибка при установке эмодзи!")
		return err
	}

	err = c.Send("✅ Эмодзи успешно установлено! С вашего счета снято 5000 сахара.")
	return err
}
