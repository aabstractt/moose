package handler

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/participant"
	peex "github.com/aabstractt/peex/player"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/scoreboard"
	"github.com/df-mc/dragonfly/server/world"
	"time"
	_ "unsafe" // For go:linkname
)

type joinHandler struct{}

func (joinHandler) HandleJoin(p *player.Player) {
	data := data_from_entity_handle(p.H())
	if data == nil {
		panic("participant/handler: HandleJoin called with nil data")
	}

	t := participant.ByXUID(p.XUID())
	if t == nil {
		t = participant.Store(p)
	} else {
		t.ToggleOffline()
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
	peex.JoinRegistry().Store(joinHandler{})
	peex.QuitRegistry().Store(quitHandler{})
	peex.HurtRegistry().Store(hurtHandler{})

	for p := range srv.Accept() {
		peex.Inject(srv, p)
	}
}

//go:linkname data_from_entity_handle github.com/df-mc/dragonfly/server/world.(*EntityHandle).data
func data_from_entity_handle(*world.EntityHandle) *world.EntityData
