package handlers

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"alica-telebot/misc/functions"

	tele "gopkg.in/telebot.v4"
)

func SetName(c tele.Context) error {
	args := strings.SplitN(c.Text(), " ", 2)

	if len(args) < 2 {
		return c.Reply("Пожалуйста, используйте: /setname <псевдоним>")
	}

	nickname := args[1]
	if utf8.RuneCountInString(nickname) > 20 {
		return c.Reply("Псевдоним не может быть длиннее 20 символов.")
	}

	_, err := functions.UpdateColumnByID(
		context.Background(),
		"name",
		nickname,
		int(c.Sender().ID),
	)
	if err != nil {
		fmt.Printf("Ошибка: " + err.Error())
	}

	return c.Reply("Ваш псевдоним успешно установлен: " + nickname)
}
