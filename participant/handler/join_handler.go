package handler

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/board"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex"
	peexPlayer "github.com/aabstractt/peex/player"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/scoreboard"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"go.uber.org/atomic"
	"reflect"
	"time"
	_ "unsafe"
)

type joinHandler struct {
	boardTitle    string // Title of the board to be displayed on join
	waitingLayout board.WaitingLayout
}

func (h joinHandler) HandleJoin(p *player.Player) {
	m := match.Current()
	if m == nil {
		panic("participant/handler: joinHandler.HandleJoin called when no match is running")
	}

	data := dataFromEntityHandle(p.H())
	// If the data is an empty EntityData, panic
	// This means that the EntityHandle does not have the 'data' field set
	if data == (world.EntityData{}) {
		panic("participant/handler: dataFromEntityHandle cannot find 'data' field in EntityHandle for player " + p.Name())
	}

	sess := sessionFromPlayer(p)
	if sess == nil {
		panic("participant/handler: sessionFromPlayer returned nil for player " + p.Name())
	}

	t := participant.ByXUID(p.XUID())
	if t == nil {
		t = participant.Store(p, sess)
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

			b := scoreboard.New(h.boardTitle)
			b.RemovePadding()

			lineSlot := atomic.NewInt32(0)
			for _, content := range h.waitingLayout.LinesFor(t, m, sess) {
				if content == "" {
					continue
				}

				// Add the line to the scoreboard
				b.Set(int(lineSlot.Inc()), content)
			}

			p.SendScoreboard(b)
		}
	}()
}

func Inject(conf board.LayoutConfig, srv *server.Server) {
	peexPlayer.JoinRegistry().Store(
		joinHandler{
			boardTitle:    lang.Colour(conf.Title),
			waitingLayout: board.NewWaitingLayout(conf.Waiting),
		},
		peex.NormalPriority,
	)

	peexPlayer.QuitRegistry().Store(quitHandler{}, peex.NormalPriority)

	for p := range srv.Accept() {
		peexPlayer.Inject(srv, p)
	}
}

//go:linkname sessionFromPlayer github.com/df-mc/dragonfly/server/player.(*Player).session
func sessionFromPlayer(*player.Player) *session.Session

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
