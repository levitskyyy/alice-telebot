package handlers

import (
	"alica-telebot/misc/functions"
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	tele "gopkg.in/telebot.v4"
)

var basketballCooldown sync.Map

const cooldownDuration = 20 * time.Second

func BasketballHandler(c tele.Context) error {
	c.Delete()
	userID := int(c.Sender().ID)
	mention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", userID, c.Sender().FirstName)
	threadID := c.Message().ThreadID

	if lastTime, ok := basketballCooldown.Load(userID); ok {
		if time.Since(lastTime.(time.Time)) < cooldownDuration {
			remaining := cooldownDuration - time.Since(lastTime.(time.Time))
			return c.Send("⏳ "+mention+", подожди "+strconv.Itoa(int(remaining.Seconds()))+" секунд перед следующим броском!", &tele.SendOptions{
				ParseMode: tele.ModeHTML,
				ThreadID:  threadID,
			})
		}
	}

	parts := strings.SplitN(c.Text(), " ", 2)
	if len(parts) != 2 {
		return c.Send("☝️ "+mention+", пожалуйста, используйте: <code>/basketball ставка</code>", &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	}

	amount, err := strconv.Atoi(parts[1])
	if err != nil || amount < 5 {
		return c.Send("Минимальная ставка - 5", &tele.SendOptions{
			ThreadID: threadID,
		})
	}

	sugar, err := functions.GetColumnByID(context.Background(), "users", "sugar", userID)
	if err != nil {
		return c.Send("Произошла ошибка при получении данных", &tele.SendOptions{
			ThreadID: threadID,
		})
	}

	sugarInt, ok := sugar[0].(int64)
	if !ok {
		return c.Send("Ставка должна быть числом.", &tele.SendOptions{
			ThreadID: threadID,
		})
	}

	if sugarInt < int64(amount) {
		return c.Send("‼️ "+mention+", возможно у вас недостаточно средств.", &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	}

	basketballCooldown.Store(userID, time.Now())

	diceMsg, err := c.Bot().Send(c.Recipient(), &tele.Dice{Type: "🏀"}, &tele.SendOptions{
		ThreadID: threadID,
	})
	if err != nil {
		return c.Send("Ошибка при бросании мяча", &tele.SendOptions{
			ThreadID: threadID,
		})
	}

	time.Sleep(5 * time.Second)
	c.Bot().Delete(diceMsg)

	var winAmount int64
	switch diceMsg.Dice.Value {
	case 5:
		winAmount = int64(amount * 2)
		newSugar := sugarInt + winAmount - int64(amount)
		_, err = functions.UpdateColumnByID(context.Background(), "sugar", newSugar, userID)
		if err != nil {
			return c.Send("Ошибка при обновлении баланса", &tele.SendOptions{
				ThreadID: threadID,
			})
		}
		balance, _ := functions.GetColumnByID(context.Background(), "users", "sugar", userID)
		balanceInt := balance[0].(int64)
		return c.Send("🤑 "+mention+", выигрыш! (х2) \n\n💰 Ставка: "+strconv.Itoa(amount)+" (+"+strconv.FormatInt(winAmount, 10)+")\n👛 Баланс: "+strconv.FormatInt(balanceInt, 10), &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	case 4:
		winAmount = int64(float64(amount) * 1.75)
		newSugar := sugarInt + winAmount - int64(amount)
		_, err = functions.UpdateColumnByID(context.Background(), "sugar", newSugar, userID)
		if err != nil {
			return c.Send("Ошибка при обновлении баланса", &tele.SendOptions{
				ThreadID: threadID,
			})
		}
		balance, _ := functions.GetColumnByID(context.Background(), "users", "sugar", userID)
		balanceInt := balance[0].(int64)
		return c.Send("🏀 "+mention+", <b>победа!</b> (х1.75) \n\n💰 Ставка: "+strconv.Itoa(amount)+" (+"+strconv.FormatInt(winAmount, 10)+")\n👛 Баланс: "+strconv.FormatInt(balanceInt, 10), &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	default:
		newSugar := sugarInt - int64(amount)
		_, err = functions.UpdateColumnByID(context.Background(), "sugar", newSugar, userID)
		if err != nil {
			return fmt.Errorf("Ошибка при обновлении баланса: %w", err)
		}
		balance, _ := functions.GetColumnByID(context.Background(), "users", "sugar", userID)
		balanceInt := balance[0].(int64)
		return c.Send("😢 "+mention+", вы проиграли! \n\n💰 Ставка: "+strconv.Itoa(amount)+"\n👛 Баланс: "+strconv.FormatInt(balanceInt, 10), &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	}
}

var slotMachineCooldown sync.Map

const slotCooldownDuration = 20 * time.Second

func SlotMachineHandler(c tele.Context) error {
	c.Delete()
	userID := int(c.Sender().ID)
	mention := fmt.Sprintf("<a href='tg://user?id=%d'>%s</a>", userID, c.Sender().FirstName)
	threadID := c.Message().ThreadID

	if lastTime, ok := slotMachineCooldown.Load(userID); ok {
		if time.Since(lastTime.(time.Time)) < slotCooldownDuration {
			remaining := slotCooldownDuration - time.Since(lastTime.(time.Time))
			return c.Send("⌛️ "+mention+", подожди "+strconv.Itoa(int(remaining.Seconds()))+" секунд перед следующим спином!", &tele.SendOptions{
				ParseMode: tele.ModeHTML,
				ThreadID:  threadID,
			})
		}
	}

	parts := strings.SplitN(c.Text(), " ", 2)
	if len(parts) != 2 {
		return c.Send("☝️ "+mention+", пожалуйста, используйте: <code>/slots ставка</code>", &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	}

	amount, err := strconv.Atoi(parts[1])
	if err != nil || amount < 5 {
		return c.Send(mention+", минимальная ставка - <b>5</b>", &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	}

	sugar, err := functions.GetColumnByID(context.Background(), "users", "sugar", userID)
	if err != nil {
		return fmt.Errorf("Произошла ошибка при получении данных: %w", err)
	}

	sugarInt, ok := sugar[0].(int64)
	if !ok {
		return c.Send("‼️ Ставка должна быть числом.", &tele.SendOptions{
			ThreadID: threadID,
		})
	}

	if sugarInt < int64(amount) {
		return c.Send("‼️ "+mention+", возможно у вас недостаточно средств.", &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	}

	slotMachineCooldown.Store(userID, time.Now())

	diceMsg, err := c.Bot().Send(c.Recipient(), &tele.Dice{Type: "🎰"}, &tele.SendOptions{
		ThreadID: threadID,
	})
	if err != nil {
		return c.Send("Ошибка при запуске слотов", &tele.SendOptions{
			ThreadID: threadID,
		})
	}

	time.Sleep(4 * time.Second)
	c.Bot().Delete(diceMsg)

	var winMultiplier float64
	switch diceMsg.Dice.Value {
	case 64:
		winMultiplier = 10
	case 1, 22, 43:
		winMultiplier = 3.5
	default:
		winMultiplier = 0
	}

	var winAmount int64
	if winMultiplier > 0 {
		winAmount = int64(float64(amount) * winMultiplier)
		sugarInt += winAmount - int64(amount)
	} else {
		sugarInt -= int64(amount)
	}

	_, err = functions.UpdateColumnByID(context.Background(), "sugar", sugarInt, userID)
	if err != nil {
		return fmt.Errorf("Ошибка при обновлении баланса: %w", err)
	}

	balance, _ := functions.GetColumnByID(context.Background(), "users", "sugar", userID)
	balanceInt := balance[0].(int64)

	if winMultiplier > 0 {
		return c.Send(fmt.Sprintf(`🎰 %s, <b>выигрыш!</b> (х%.2f)

💰 Ставка: %d (+%d)
👛 Баланс: %d`, mention, winMultiplier, amount, winAmount, balanceInt), &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	} else {
		return c.Send(fmt.Sprintf(`😢 %s, не повезло!

💰 Ставка: %d
👛 Баланс: %d`, mention, amount, balanceInt), &tele.SendOptions{
			ParseMode: tele.ModeHTML,
			ThreadID:  threadID,
		})
	}
}
