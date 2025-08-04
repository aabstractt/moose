package scenario

import (
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type FireLess struct {
	set *Setting
}

func (fl *FireLess) Setting() *Setting {
	if fl.set == nil {
		panic("scenario/fire_less: Setting called on a FireLess without 'set' initialized")
	}
	
	return fl.set
}

func (fl *FireLess) HandleHurt(_ *player.Player, ctx *context.HurtContext) {
	if ctx.Cancelled() {
		return
	}

	src := ctx.Source()
	if src == nil || !src.Fire() {
		return
	}

	if fl.set == nil || !fl.set.Enabled() {
		return
	}

	ctx.Cancel()
}
