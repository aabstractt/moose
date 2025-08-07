package handler

import (
	"math/rand"

	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/peex"
	peexWorld "github.com/aabstractt/peex/world"
	"github.com/aabstractt/peex/world/context"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

type handleLeavesDecay struct{}

func (handleLeavesDecay) HandleLeavesDecay(tx *world.Tx, ctx *context.LeavesDecayContext) {
	if rand.Float64()*100.0 > match.Current().AppleRate() {
		return
	}

	opts := world.EntitySpawnOpts{Position: ctx.Pos().Vec3(), Velocity: mgl64.Vec3{rand.Float64()*0.2 - 0.1, 0.2, rand.Float64()*0.2 - 0.1}}
	tx.AddEntity(entity.NewItem(opts, item.NewStack(item.Apple{}, 1)))
}

func Inject() {
	peexWorld.LeavesDecayRegistry().Store(handleLeavesDecay{}, peex.NormalPriority)
}