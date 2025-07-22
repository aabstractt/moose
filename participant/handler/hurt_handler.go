package handler

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type hurtHandler struct{}

func (hurtHandler) HandleHurt(p *player.Player, ctx *context.HurtContext) {
	if ctx.Immune() {
		return
	}

	part := participant.ByXUID(p.XUID())
	if part == nil || p.Tx().World() == moose.SpawnWorld {
		ctx.Cancel()
	} else if part.NoCleanTrackable().HandleHurt(p, ctx) {
		ctx.Cancel()
	}
}
