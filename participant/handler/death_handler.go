package handler

import (
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
	"log/slog"
)

type deathHandler struct{}

func (deathHandler) HandleDeath(p *player.Player, ctx *context.DeathContext) {
	slog.Info("player death handler called")
	p.Inventory().Clear()
	p.Armour().Clear()
	
	ctx.SetKeepInventory(false) // Disable keep inventory on death
}
