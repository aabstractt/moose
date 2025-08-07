package handler

import (
	"math/rand/v2"

	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

type blockBreakHandler struct{}

func (blockBreakHandler) BlockBreak(p *player.Player, ctx *context.BlockBreakContext) {
	it, _ := p.HeldItems()
	if _, ok := it.Item().(item.Shears); !ok {
		return
	}

	if _, ok := p.Tx().Block(ctx.Pos()).(block.Leaves); !ok {
		return
	}

	if rand.Float64()*100.0 > match.Current().ShearsRate() {
		return
	}

	opts := world.EntitySpawnOpts{Position: ctx.Pos().Vec3(), Velocity: mgl64.Vec3{rand.Float64()*0.2 - 0.1, 0.2, rand.Float64()*0.2 - 0.1}}
	p.Tx().AddEntity(entity.NewItem(opts, item.NewStack(item.Apple{}, 1)))
}
