package handler

import (
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type deathHandler struct{}

func (deathHandler) HandleDeath(p *player.Player, ctx *context.DeathContext) {
	part := participant.ByXUID(p.XUID())
	if part == nil {
		panic("handler/death_handler: HandleDeath called with nil participant")
	}

	if part.Practice() {
		part.IncrementFFADeaths()
	}

	p.Inventory().Clear()
	p.Armour().Clear()

	ctx.SetKeepInventory(false) // Disable keep inventory on death

	killer := ctx.Killer()
	if killer == nil {
		return
	}

	killerParticipant := participant.ByXUID(killer.XUID())
	if killerParticipant == nil {
		panic("handler/death_handler: HandleDeath called with nil participant for killer")
	}

	if killerParticipant.Practice() {
		killerParticipant.IncrementFFAKills()
	}
}
