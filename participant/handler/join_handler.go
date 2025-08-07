package handler

import (
	"strings"
	"time"
	_ "unsafe"

	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/board"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex"
	peexPlayer "github.com/aabstractt/peex/player"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/scoreboard"
	"github.com/df-mc/dragonfly/server/session"
	"go.uber.org/atomic"
)

type joinHandler struct {
	boardTitle     string // Title of the board to be displayed on join
	waitingLayout  board.WaitingLayout
	practiceLayout board.PracticeLayout

	scatteringLayout board.ScatteringLayout
	startedLayout    board.StartedLayout
}

func (h joinHandler) HandleJoin(p *player.Player) {
	m := match.Current()
	if m == nil {
		panic("participant/handler: joinHandler.HandleJoin called when no match is running")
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

	match.ResetAttributes(p)

	// Teleport the player to default spawn
	p.Teleport(moose.SpawnWorld.Spawn().Vec3())

	go func() {
		tc := time.NewTicker(time.Millisecond * 100)
		defer tc.Stop()

		for range tc.C {
			// Cancel the ticker if the player is offline
			if t.Offline() {
				return
			}

			t.DoNotDisturbTrackable().Expire(p, false)

			b := scoreboard.New(h.boardTitle)
			b.RemovePadding()

			var l board.Layout
			if m.Started() {
				l = h.startedLayout
			} else if m.Scattering() {
				l = h.scatteringLayout
			} else if t.Practice() {
				l = h.practiceLayout
			} else {
				l = h.waitingLayout
			}

			lineSlot := atomic.NewInt32(0)
			for _, content := range l.LinesFor(t, m, sess) {
				if strings.TrimSpace(content) == "" {
					continue
				}

				// Add the line to the scoreboard
				b.Set(int(lineSlot.Inc()), content)
			}

			p.SendScoreboard(b)
		}
	}()
}

func Inject(conf board.LayoutConfig) {
	peexPlayer.JoinRegistry().Store(
		joinHandler{
			boardTitle:     lang.Colour(conf.Title),
			waitingLayout:  board.NewWaitingLayout(conf.Waiting),
			practiceLayout: board.NewPracticeLayout(conf.Practice),

			scatteringLayout: board.NewScatteringLayout(conf.Scattering),
			startedLayout:    board.NewStartedLayout(conf.Started),
		},
		peex.NormalPriority,
	)

	peexPlayer.BlockBreakRegistry().Store(blockBreakHandler{}, peex.NormalPriority)
	peexPlayer.FoodLossRegistry().Store(foodLossHandler{}, peex.NormalPriority)
	peexPlayer.RespawnRegistry().Store(respawnHandler{}, peex.NormalPriority)
	peexPlayer.DeathRegistry().Store(deathHandler{}, peex.NormalPriority)
	peexPlayer.HurtRegistry().Store(hurtHandler{}, peex.HighestPriority)
	peexPlayer.ChatRegistry().Store(chatHandler{}, peex.HighestPriority)
	peexPlayer.QuitRegistry().Store(quitHandler{}, peex.NormalPriority)
	peexPlayer.MoveRegistry().Store(moveHandler{}, peex.NormalPriority)

	for p := range moose.Srv.Accept() {
		peexPlayer.Inject(moose.Srv, p)
		p.ShowCoordinates()
	}
}

//go:linkname sessionFromPlayer github.com/df-mc/dragonfly/server/player.(*Player).session
func sessionFromPlayer(*player.Player) *session.Session
