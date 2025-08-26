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

func getTargetDetails(c tele.Context) (int, string, int, error) {
	if c.Message().ReplyTo == nil || c.Sender().ID != config.OwnerID {
		return 0, "", 0, fmt.Errorf("unauthorized or no reply")
	}

	targetID := int(c.Message().ReplyTo.Sender.ID)
	mention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", targetID, c.Message().ReplyTo.Sender.FirstName)
	message := strings.SplitN(c.Message().Text, " ", 2)

	if len(message) < 2 {
		return 0, "", 0, fmt.Errorf("message format is incorrect")
	}

	amount, err := strconv.Atoi(strings.TrimSpace(message[1]))
	return targetID, mention, amount, err
}

func handleReward(c tele.Context, addFunc func(context.Context, int, int), emoji string, resource string) error {
	targetID, mention, amount, err := getTargetDetails(c)
	if err != nil {
		return c.Delete()
	}

	addFunc(context.Background(), targetID, amount)
	_, err = c.Bot().Send(&tele.Chat{ID: config.GroupID}, fmt.Sprintf("%s %s начислено %d %s!", emoji, mention, amount, resource), tele.ModeHTML)
	if err != nil {
		return c.Send("❌ Ошибка при отправке сообщения!")
	}
	return c.Delete()
}

func AddSugarHandler(c tele.Context) error {
	return handleReward(c, func(ctx context.Context, id int, amount int) {
		_, _ = functions.AddSugar(ctx, id, amount)
	}, "🍭", "сахара")
}

func AddVodkaHandler(c tele.Context) error {
	return handleReward(c, func(ctx context.Context, id int, amount int) {
		_, _ = functions.AddStolichnaya(ctx, id, amount)
	}, "🍾", "столичной")
}
