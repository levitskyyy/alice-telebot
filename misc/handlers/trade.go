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

func getTradeDetails(c tele.Context) (int, string, int, error) {
	message := strings.SplitN(c.Message().Text, " ", 2)
	if len(message) < 2 {
		return 0, "", 0, fmt.Errorf("message format is incorrect")
	}

	amount, err := strconv.Atoi(strings.TrimSpace(message[1]))
	if err != nil {
		return 0, "", 0, err
	}

	userID := int(c.Sender().ID)
	mention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", userID, c.Sender().FirstName)
	return userID, mention, amount, nil
}

func TradeHandler(c tele.Context) error {
	if c.Message().Chat.ID != config.GroupID {
		return c.Reply("Эта команда доступна только в чате @GRCMLBB.")
	}
	userID, mention, amount, err := getTradeDetails(c)
	if err != nil || amount <= 0 {
		return c.Delete()
	}

	balanceAny, err := functions.GetColumnByID(context.Background(), "users", "stolichnaya", userID)
	balance, ok := balanceAny[0].(int64)
	if !ok {
		err := c.Send("Ошибка при получении баланса!")
		return err
	}
	balance = balanceAny[0].(int64)
	if err != nil || !ok || balance < int64(amount) {
		err := c.Send(fmt.Sprintf("❌ %s у вас недостаточно столичной для обмена!", mention), tele.ModeHTML)
		return err
	}
	if _, err := functions.RemStolichnaya(context.Background(), userID, amount); err != nil {
		return err
	}

	sugarAmount := amount * 100
	_, _ = functions.AddSugar(context.Background(), userID, sugarAmount)
	_, err = c.Bot().Send(&tele.Chat{ID: config.GroupID}, fmt.Sprintf("🔄 %s обменял(а) %d столичной на %d сахара!", mention, amount, sugarAmount), tele.ModeHTML)
	if err != nil {
		fmt.Println("Error sending message:", err)
	}

	return c.Delete()
}
