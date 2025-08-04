package scenario

import (
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type FireLess struct {
	*State
}

func (fl *FireLess) HandleHurt(_ *player.Player, ctx *context.HurtContext) {
	if ctx.Cancelled() {
		return
	}

	src := ctx.Source()
	if src == nil || !src.Fire() {
		return
	}

	if !fl.Enabled() {
		return // If the FireLess scenario is not enabled, do nothing.
	}

	ctx.Cancel()
}
