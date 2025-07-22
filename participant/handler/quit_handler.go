package handler

import (
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/player"
)

type quitHandler struct{}

func (quitHandler) HandleQuit(p *player.Player) {
	part := participant.ByXUID(p.XUID())
	if part == nil {
		panic("participant/handler: HandleQuit called with nil participant for player " + p.Name())
	}

	part.ToggleOffline()
}
