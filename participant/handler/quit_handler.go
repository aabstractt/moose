package handler

import (
	"log/slog"

	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/player"
)

type quitHandler struct{}

func (quitHandler) HandleQuit(p *player.Player) {
	ListenInput(p.XUID(), nil) // Unregister any chat listeners

	part := participant.ByXUID(p.XUID())
	if part == nil {
		slog.Error("participant/handler: HandleQuit called on a player that is not a participant", "xuid", p.XUID(), "name", p.Name())
		return
	}

	part.ToggleOffline()
}
