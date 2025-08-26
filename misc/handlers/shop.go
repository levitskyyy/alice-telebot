package handlers

import (
	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	tele "gopkg.in/telebot.v4"
)

var (
	userOrders = make(map[int64]string)
	ordersLock = sync.Mutex{}
)

func ShopHandler(c tele.Context) error {
	if c.Message().Chat.Type != "private" {
		err := c.Send("❌ Эта команда доступна только в личных сообщениях.")
		return err
	}

	inlineKeys := [][]tele.InlineButton{
		{{Text: "🎮 Активности на стримах", Data: "stream_activities"}},
	}

	keyboard := &tele.ReplyMarkup{InlineKeyboard: inlineKeys}
	message := `<b>🏪 Добро пожаловать в магазин @GRCMLBB!</b>

Выберите категорию:`

	_, err := c.Bot().Send(&tele.Chat{ID: c.Message().Chat.ID}, message, keyboard, tele.ModeHTML)
	return err
}

func CallbackHandler(c tele.Context) error {
	data := c.Callback().Data
	if strings.HasPrefix(data, "confirm_") {
		return ConfirmPurchaseHandler(c)
	}
	switch data {
	case "stream_activities":
		return handleStreamActivities(c)
	case "back_to_shop":
		return ShopHandler(c)
	default:
		return handleActivity(c, data)
	}
}

func handleActivity(c tele.Context, data string) error {
	activities := map[string]struct {
		name     string
		price    int
		currency string
	}{
		"hero_twin":     {"Заказ героя (твин)", 30000, "сахара"},
		"hero_main":     {"Заказ героя (основа)", 100000, "сахара"},
		"order_track":   {"Заказ трека", 40000, "сахара"},
		"account_check": {"Чек аккаунта", 10000, "сахара"},
		"long_stream":   {"12ч стрим", 1000000, "сахара"},
		"twerk":         {"Тверк", 300000, "сахара"},
		"write_nick":    {"Ник маркером", 150000, "сахара"},
		"party_twin":    {"Рега твин", 30000, "сахара"},
		"party_main":    {"Рега основа", 80000, "сахара"},
		"cosplay":       {"Косплей (+оплата затрат на косплей)", 4000, "столичной"},
		"stream_banner": {"Баннер на стрим", 150000, "сахара"},
		"shoutout":      {"Роспись", 10000, "сахара"},
	}

	if activity, ok := activities[data]; ok {
		return handleOrderConfirmation(c, activity.name, activity.price, activity.currency)
	}
	return c.Reply("❌ Неизвестная команда")
}

func handleOrderConfirmation(c tele.Context, activity string, price int, currency string) error {
	message := fmt.Sprintf(`‼️ Ты покупаешь:

%s за %d %s. Ты уверен(а)?`, activity, price, currency)

	inlineKeys := [][]tele.InlineButton{
		{{Text: "✅ Да, списать", Data: fmt.Sprintf("confirm_%s|%d|%s", activity, price, currency)}},
		{{Text: "❌ Назад", Data: "back_to_shop"}},
	}

	keyboard := &tele.ReplyMarkup{InlineKeyboard: inlineKeys}
	return c.Reply(message, keyboard, tele.ModeHTML)
}

func ConfirmPurchaseHandler(c tele.Context) error {
	data := c.Callback().Data[8:]
	parts := strings.Split(data, "|")
	if len(parts) != 3 {
		return c.Reply("❌ Ошибка обработки заказа.")
	}

	activity := parts[0]
	price, err := strconv.Atoi(parts[1])
	if err != nil {
		return c.Reply("❌ Ошибка обработки заказа.")
	}
	currency := parts[2]

	userID := c.Sender().ID
	ctx := context.Background()

	var balanceCheckErr error
	if currency == "сахара" {
		balance, err := functions.GetColumnByID(ctx, "users", "sugar", int(userID))
		if err != nil {
			return c.Reply("❌ Ошибка при проверке баланса.")
		}
		balanceInt, ok := balance[0].(int64)
		if !ok {
			return c.Reply("❌ Ошибка при проверке баланса.")
		}
		if balanceInt < int64(price) {
			return c.Reply(fmt.Sprintf("❌ Недостаточно средств. У вас: %d сахара", balanceInt))
		}
		_, balanceCheckErr = functions.RemSugar(ctx, int(userID), price)
	} else if currency == "столичной" {
		balance, err := functions.GetColumnByID(ctx, "users", "stolichnaya", int(userID))
		if err != nil {
			return c.Reply("❌ Ошибка при проверке баланса.")
		}
		balanceInt, ok := balance[0].(int64)
		if !ok {
			return c.Reply("❌ Ошибка при проверке баланса.")
		}
		if balanceInt < int64(price) {
			return c.Reply(fmt.Sprintf("❌ Недостаточно средств. У вас: %d столичной", balanceInt))
		}
		_, balanceCheckErr = functions.RemStolichnaya(ctx, int(userID), price)
	} else {
		return c.Reply("❌ Неизвестная валюта.")
	}

	if balanceCheckErr != nil {
		return c.Reply("❌ Недостаточно средств.")
	}

	ordersLock.Lock()
	userOrders[userID] = activity
	ordersLock.Unlock()

	c.Bot().Send(&tele.Chat{ID: config.SupportID}, fmt.Sprintf("🛒 Покупка: %s\n👤 Пользователь: %d (@%s, %s)\n💰 Списано: %d %s", activity, userID, c.Sender().Username, c.Sender().FirstName, price, currency))

	return c.Reply(fmt.Sprintf(`✅ Покупка подтверждена: %s за %d %s

Если у тебя будут подробности на счёт своей покупки - отправь их прямо сюда.`, activity, price, currency))
}

func handleStreamActivities(c tele.Context) error {
	inlineKeys := [][]tele.InlineButton{
		{{Text: "🎮 Герой (твин) - 30000 сахера", Data: "hero_twin"}},
		{{Text: "🎮 Герой (основа) - 80000 сахера", Data: "hero_main"}},
		{{Text: "🎵 Трек на стриме - 40000 сахера", Data: "order_track"}},
		{{Text: "✍️ Чек аккаунта - 10000 сахера", Data: "account_check"}},
		{{Text: "⏰ 12ч стрим - 1🍋 сахера", Data: "long_stream"}},
		{{Text: "💃 Тверк - 300000 сахера", Data: "twerk"}},
		{{Text: "✒️ Ник маркером - 150000 сахера", Data: "write_nick"}},
		{{Text: "🎮 Рег (твин) - 30000 сахера", Data: "party_twin"}},
		{{Text: "🎮 Рег (основа) - 80000 сахера", Data: "party_main"}},
		{{Text: "👗 Косплей - 4000 стол (+затраты)", Data: "cosplay"}},
		{{Text: "🖼️ Баннер на стрим - 150000 сахера", Data: "stream_banner"}},
		{{Text: "🎨 Роспись - 10000 сахера", Data: "shoutout"}},
		{{Text: "« Назад", Data: "back_to_shop"}},
	}

	keyboard := &tele.ReplyMarkup{InlineKeyboard: inlineKeys}
	message := "🗳 Выберите активность для заказа:"

	return c.Edit(message, keyboard)
}
