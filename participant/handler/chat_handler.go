package handler

import (
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var listeners = make(map[string]func(ctx *context.ChatContext))

type chatHandler struct{}

func (chatHandler) HandleChat(p *player.Player, ctx *context.ChatContext) {
	if l, ok := listeners[p.XUID()]; ok {
		l(ctx)
	}

	if ctx.Cancelled() {
		return
	}
}

func ListenInput(xuid string, l func(ctx *context.ChatContext)) {
	if l == nil {
		delete(listeners, xuid)
	} else {
		listeners[xuid] = l
	}
}