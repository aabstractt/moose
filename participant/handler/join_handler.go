package handler

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/scoreboard"
	"github.com/df-mc/dragonfly/server/world"
	"log/slog"
	"time"
	_ "unsafe" // For go:linkname
)

type joinHandler struct{}

func (joinHandler) HandleJoin(p *player.Player, tx world.Tx) {
	data := data_from_entity_handle(p.H())
	if data == nil {
		panic("participant/handler: HandleJoin called with nil data")
	}

	t := participant.ByXUID(p.XUID())
	if t == nil {
		t = participant.Store(p)
	}

	// Teleport the player to default spawn
	p.Teleport(moose.SpawnWorld.Spawn().Vec3())
	p.Inventory().Clear()

	go func() {
		tc := time.NewTicker(time.Millisecond * 100)
		defer tc.Stop()

		for range tc.C {
			// Cancel the ticker if the player is offline
			if t.Offline() {
				return
			}

			board := scoreboard.New("<red><b>Warfine</b></red> <gray>-</gray> <white>UHC</white>")
			board.RemovePadding()

			p.SendScoreboard(board)

			// Update the scoreboard for the participant
		}
	}()
}

func Inject(srv *server.Server) {
	for p := range srv.Accept() {
		apply(p)
	}
	// TODO: Register all handlers at cache
}

func apply(p *player.Player) {
	defer func() {
		err := recover()
		if err == nil {
			return
		}

		p.Disconnect("<red>An error occurred while joining the game. Please try again later.</red>")
		slog.Error("[Player - %s] Error applying participant handler: %v", p.Name(), err)
	}()
}

//go:linkname data_from_entity_handle github.com/df-mc/dragonfly/server/world.(*EntityHandle).data
func data_from_entity_handle(*world.EntityHandle) *world.EntityData
