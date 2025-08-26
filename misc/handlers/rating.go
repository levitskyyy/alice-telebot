package handlers

import (
	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"strings"

	tele "gopkg.in/telebot.v4"
)

func SugarLeaderboardHandler(c tele.Context) error {
	if c.Message().Chat.ID != config.GroupID {
		return c.Reply("Эта команда доступна только в чате @GRCMLBB.")
	}

	ctx := context.Background()
	topUsers, err := functions.GetTopUsersBySugar(ctx, 10)
	if err != nil {
		return fmt.Errorf("failed to get leaderboard: %w", err)
	}

	var leaderboard strings.Builder
	leaderboard.WriteString("🏆 <b>Топ-10 по сахару</b> 🍬\n\n")

	for i, user := range topUsers {
		leaderboard.WriteString(fmt.Sprintf(
			"<b>%d.</b> %s » <b>%d</b> сахара\n",
			i+1, user.Link, user.Sugar,
		))
	}

	c.Send(leaderboard.String(), tele.ModeHTML)
	return nil
}
