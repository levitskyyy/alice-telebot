package handlers

import (
	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"strconv"
	"strings"

	tele "gopkg.in/telebot.v4"
)

func getPayDetails(c tele.Context) (int, int, int, string, error) {
	message := strings.SplitN(c.Message().Text, " ", 2)
	if len(message) < 2 {
		return 0, 0, 0, "", fmt.Errorf("message format is incorrect")
	}

	amount, err := strconv.Atoi(strings.TrimSpace(message[1]))
	if err != nil {
		return 0, 0, 0, "", err
	}

	senderID := int(c.Sender().ID)
	senderMention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", senderID, c.Sender().FirstName)

	if c.Message().ReplyTo == nil {
		return 0, 0, 0, "", fmt.Errorf("you must reply to a user's message to send sugar")
	}

	receiverID := int(c.Message().ReplyTo.Sender.ID)
	return senderID, receiverID, amount, senderMention, nil
}

func PayHandler(c tele.Context) error {
	senderID, receiverID, amount, senderMention, err := getPayDetails(c)
	if err != nil || amount <= 0 {
		return c.Delete()
	}

	// Проверка баланса отправителя
	balanceAny, err := functions.GetColumnByID(context.Background(), "users", "sugar", senderID)
	if err != nil || len(balanceAny) == 0 {
		_ = c.Send("Ошибка при получении баланса!")
		return err
	}
	balance, ok := balanceAny[0].(int64)
	if !ok || balance < int64(amount) {
		_ = c.Send(fmt.Sprintf("❌ %s у вас недостаточно сахара для перевода!", senderMention), tele.ModeHTML)
		return nil
	}

	// Транзакция
	tx, err := functions.DB.BeginTx(context.Background(), nil)
	if err != nil {
		return c.Send("Не удалось начать транзакцию.")
	}

	// Списание у отправителя
	_, err = tx.Exec("UPDATE users SET sugar = sugar - ? WHERE id = ? AND sugar >= ?", amount, senderID, amount)
	if err != nil {
		tx.Rollback()
		return c.Send("Не удалось списать сахар.")
	}

	// Добавление получателю
	_, err = tx.Exec("UPDATE users SET sugar = sugar + ? WHERE id = ?", amount, receiverID)
	if err != nil {
		tx.Rollback()
		return c.Send("Не удалось начислить сахар.")
	}

	// Фиксируем
	if err := tx.Commit(); err != nil {
		return c.Send("Не удалось завершить перевод.")
	}

	receiverMention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", receiverID, c.Message().ReplyTo.Sender.FirstName)
	_, err = c.Bot().Send(&tele.Chat{ID: config.GroupID}, fmt.Sprintf("💸 %s перевел(а) %d сахара пользователю %s", senderMention, amount, receiverMention), tele.ModeHTML)
	if err != nil {
		return c.Send("Не удалось отправить уведомление о переводе.")
	}

	return c.Delete()
}
