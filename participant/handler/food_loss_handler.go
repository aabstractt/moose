package handler

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type foodLossHandler struct{}

func (foodLossHandler) HandleFoodLoss(p *player.Player, ctx *context.FoodLossContext) {
	if p.Tx().World() != moose.SpawnWorld {
		return
	}

	ctx.SetTo(20)
	ctx.Cancel()
}
