package functions

import (
	tele "gopkg.in/telebot.v4"
)

var CmdChars = []string{"!", "/", "."}

func HandleAliases(b *tele.Bot, cmds []string, handler tele.HandlerFunc) {
	for _, elem := range cmds {
		for _, ch := range CmdChars {
			cmd := ch + elem
			b.Handle(cmd, handler)
		}
	}
}
