package main

import (
	"log"
	"time"

	"alica-telebot/config"
	"alica-telebot/misc/functions"
	"alica-telebot/misc/handlers"
	"alica-telebot/misc/middlewares"

	tele "gopkg.in/telebot.v4"
)

func main() {
	pref := tele.Settings{
		Token:  config.BotToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	b.Use(middlewares.LinkMentionMiddleware)

	//functions.HandleAliases(b, []string{
	//	"rules", "правила",
	//	"запреты", "рулс",
	//	"рулес",
	//}, handlers.RulesHandler)

	functions.HandleAliases(b, []string{
		"account", "аккаунт",
		"акаунт", "акк",
		"ак", "а", "a",
	}, handlers.ProfileHandler)

	functions.HandleAliases(b, []string{
		"functions", "func",
		"функции", "функ",
		"ф", "f",
	}, handlers.FunctionsHandler)

	functions.HandleAliases(b, []string{
		"setname", "sn",
		"setnome", "сетнейм",
		"псевдоним", "сн",
	}, handlers.SetName)

	functions.HandleAliases(b, []string{
		"setemoji", "sete",
		"emoji", "se",
	}, handlers.SetEmojiHandler)

	functions.HandleAliases(b, []string{
		"basketball", "баскетбол",
		"баскет", "basket",
		"bk", "b",
	}, handlers.BasketballHandler)

	functions.HandleAliases(b, []string{
		"slotmachine", "slots",
		"slot", "s",
	}, handlers.SlotMachineHandler)

	b.Handle("/start", handlers.StartHandler)

	functions.HandleAliases(b, []string{
		"addsugar", "adds",
	}, handlers.AddSugarHandler)

	functions.HandleAliases(b, []string{
		"addv", "addvodka",
	}, handlers.AddVodkaHandler)

	functions.HandleAliases(b, []string{
		"swap", "exchange",
		"trade", "sw",
	}, handlers.TradeHandler)

	functions.HandleAliases(b, []string{
		"pay", "p",
		"send",
	}, handlers.PayHandler)

	functions.HandleAliases(b, []string{
		"rating", "leaderboard",
		"рейтинг", "лидерборд",
		"лидеры", "рейт",
	}, handlers.SugarLeaderboardHandler)

	functions.HandleAliases(b, []string{
		"shop", "магазин",
		"маг", "м",
	}, handlers.ShopHandler)

	functions.HandleAliases(b, []string{
		"shake", "сахарница",
		"sugar", "трясти",
		"тряска",
	}, handlers.SugarShakeHandler)

	b.Handle(tele.OnPhoto, handlers.MessageHandler)
	b.Handle(tele.OnVideo, handlers.MessageHandler)
	b.Handle(tele.OnText, handlers.MessageHandler)
	b.Handle(tele.OnUserJoined, handlers.JoinHandler)

	b.Handle(tele.OnChannelPost, handlers.MessageChannelHandler)

	b.Handle(tele.OnCallback, handlers.CallbackHandler)

	b.Start()
}
