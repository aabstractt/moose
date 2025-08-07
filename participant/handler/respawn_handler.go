package handler

import (
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type respawnHandler struct{}

func (respawnHandler) HandleRespawn(p *player.Player, ctx *context.RespawnContext) {
	ListenInput(p.XUID(), nil) // Unregister any chat listeners

	part := participant.ByXUID(p.XUID())
	if part == nil {
		panic("participant/handler/death_handler: HandleRespawn called on a player without a participant")
	}

	if part.Practice() {
		match.Current().Practice().HandleRespawn(part, p, ctx)
	}
}
