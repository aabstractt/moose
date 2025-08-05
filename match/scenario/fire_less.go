package scenario

import (
	"github.com/aabstractt/moose/match"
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

	// The fire damage can be cancelled if this state is enabled or if
	// the 'FirelessUntilPvPDisabled' flag is set to true.
	if !fl.Enabled() && !match.Current().FirelessUntilPvPDisabled() {
		return
	}

	ctx.Cancel()
}
