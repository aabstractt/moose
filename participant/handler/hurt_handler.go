package handler

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type hurtHandler struct{}

func (hurtHandler) HandleHurt(p *player.Player, ctx *context.HurtContext) {
	if ctx.Cancelled() {
		return // If the hurt context is cancelled, do nothing.
	}

	// If the player is in the spawn world, do not apply any hurt handling.
	if p.Tx().World() == moose.SpawnWorld {
		ctx.Cancel()
		return
	}

	if part := participant.ByXUID(p.XUID()); part == nil {
		panic("participant/handler/hurt_handler: HandleHurt called on a player without a participant")
	} else if m := match.Current(); m == nil {
		panic("participant/handler/hurt_handler: HandleHurt called with nil match in HurtContext")
	} else if !m.PvP() && !part.Practice() {
		ctx.Cancel()
	}
}
