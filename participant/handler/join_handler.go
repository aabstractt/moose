package handler

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex"
	peexPlayer "github.com/aabstractt/peex/player"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/scoreboard"
	"github.com/df-mc/dragonfly/server/world"
	"reflect"
	"time"
)

type joinHandler struct{}

func (joinHandler) HandleJoin(p *player.Player) {
	data := dataFromEntityHandle(p.H())
	// If the data is an empty EntityData, panic
	// This means that the EntityHandle does not have the 'data' field set
	if data == (world.EntityData{}) {
		panic("participant/handler: dataFromEntityHandle cannot find 'data' field in EntityHandle for player " + p.Name())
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
	peexPlayer.JoinRegistry().Store(joinHandler{}, peex.NormalPriority)
	peexPlayer.QuitRegistry().Store(quitHandler{}, peex.NormalPriority)

	for p := range srv.Accept() {
		peexPlayer.Inject(srv, p)
	}
}

// dataFromEntityHandle retrieves the EntityData from the EntityHandle.
func dataFromEntityHandle(h *world.EntityHandle) world.EntityData {
	field := reflect.ValueOf(h).Elem().FieldByName("data")
	if !field.IsValid() || field.IsNil() {
		var zero world.EntityData
		return zero
	} else if v, ok := field.Interface().(world.EntityData); ok {
		return v
	}

	panic("participant/handler: dataFromEntityHandle cannot find 'data' field as world.EntityData in EntityHandle")
}
