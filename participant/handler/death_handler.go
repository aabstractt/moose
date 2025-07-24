package handler

import (
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type deathHandler struct{}

func (deathHandler) HandleDeath(p *player.Player, ctx *context.DeathContext) {
	p.Inventory().Clear()
	p.Armour().Clear()

	ctx.SetKeepInventory(false) // Disable keep inventory on death
}
