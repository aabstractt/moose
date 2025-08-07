package handler

import (
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type deathHandler struct{}

func (deathHandler) HandleDeath(p *player.Player, ctx *context.DeathContext) {
	victimTrack := participant.ByXUID(p.XUID())
	if victimTrack == nil {
		panic("handler/death_handler: HandleDeath called with nil participant")
	}

	if victimTrack.Practice() {
		victimTrack.IncrementFFADeaths()
	}

	if prop := match.Current(); prop == nil {
		panic("handler/death_handler: HandleDeath called when no match is running")
	} else if prop.Started() {
		victimTrack.DeathInventory().Backup(p)
	}

	ctx.SetKeepInventory(false) // Disable keep inventory on death

	killer := ctx.Killer()
	if killer == nil {
		return
	}

	killerTrack := participant.ByXUID(killer.XUID())
	if killerTrack == nil {
		panic("handler/death_handler: HandleDeath called with nil participant for killer")
	}

	if killerTrack.Practice() {
		killerTrack.IncrementFFAKills()
	}
}
