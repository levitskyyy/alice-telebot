package handlers

import (
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"math/rand"
	"time"

	tele "gopkg.in/telebot.v4"
)

const sugarCooldown = 4 * time.Hour

func SugarShakeHandler(c tele.Context) error {
	userID := int(c.Sender().ID)
	userMention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", userID, c.Sender().FirstName)

	// Получаем время последнего тряска
	lastShakeAny, err := functions.GetColumnByID(context.Background(), "users", "stime", userID)
	if err != nil || len(lastShakeAny) == 0 {
		return c.Send("❌ Ошибка при получении данных из сахарницы.")
	}

	var lastShake time.Time
	switch v := lastShakeAny[0].(type) {
	case time.Time:
		lastShake = v
	case string:
		t, err := time.Parse(time.RFC3339, v)
		if err == nil {
			lastShake = t
		}
	case []uint8:
		t, err := time.Parse("2006-01-02 15:04:05", string(v))
		if err != nil {
			fmt.Println("ошибка парсинга []uint8 времени:", err)
		} else {
			lastShake = t
		}
	default:
		fmt.Printf("неизвестный тип: %T\n", v)
	}

	// Проверка кулдауна
	if time.Since(lastShake) < sugarCooldown {
		remaining := sugarCooldown - time.Since(lastShake)

		h := int(remaining.Hours())
		m := int(remaining.Minutes()) % 60
		s := int(remaining.Seconds()) % 60

		return c.Send(fmt.Sprintf("⏳ %s, сахарница еще не наполнилась! Попробуй снова через %d %s, %d %s, %d %s.",
			userMention,
			h, pluralize(h, "час", "часа", "часов"),
			m, pluralize(m, "минута", "минуты", "минут"),
			s, pluralize(s, "секунда", "секунды", "секунд")),
			tele.ModeHTML)
	}

	// Генерация сахара
	amount := rand.Intn(2501) + 500

	// Обновление баланса
	if _, err := functions.AddSugar(context.Background(), userID, amount); err != nil {
		return c.Send("❌ Не удалось добавить сахар.")
	}

	// Обновляем время последнего тряска
	now := time.Now()
	if _, err := functions.UpdateColumnByID(context.Background(), "stime", now.Format("2006-01-02 15:04:05"), userID); err != nil {
		fmt.Println("Ошибка при обновлении stime:", err)
		return c.Send("❌ Не удалось обновить данные сахарницы.")
	}

	return c.Send(fmt.Sprintf("🍬 %s потряс(ла) сахарницу и получил(а) %d сахара!", userMention, amount), tele.ModeHTML)
}

// Склонение числительных
func pluralize(n int, one, few, many string) string {
	nMod10 := n % 10
	nMod100 := n % 100
	switch {
	case nMod10 == 1 && nMod100 != 11:
		return one
	case nMod10 >= 2 && nMod10 <= 4 && (nMod100 < 10 || nMod100 >= 20):
		return few
	default:
		return many
	}
}
