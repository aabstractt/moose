package moose

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/aabstractt/moose/lang"
	world2 "github.com/aabstractt/peex/world"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/mcdb"
	"go.uber.org/atomic"
)

var (
	SecondsNeededToBroadcast = []int{840, 780, 720, 660, 600, 540, 480, 420, 360, 300, 240, 180, 120, 60, 30, 10, 5, 4, 3, 2, 1}
	LastScatterBroadcasted   = -1 // The last time a scatter broadcast was sent.
	LastPvPBroadcasted       = -1
	LastFinalHealBroadcasted = -1

	ScatteredSize = atomic.NewInt32(0) // The number of players that have been scattered in the match.
	Srv           *server.Server

	SpawnWorld    *world.World
	PracticeWorld *world.World
	MatchWorld    *world.World
)

func LoadWorld(name string) (*world.World, error) {
	var dim world.Dimension
	if name == "nether" {
		dim = world.Nether
	} else if name == "end" {
		dim = world.End
	} else {
		dim = world.Overworld
	}

	slog.Info("Initializing world", "name", name, "dimension", dim)

	path := "worlds/" + name
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("%s does not exist", path)
	}

	db, err := mcdb.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening %s: %w", name, err)
	}

	w := world.Config{
		Log:               slog.Default(),
		Dim:               dim,
		PortalDestination: nil,
		Provider:          db,
		ReadOnly:          true,
		Entities:          entity.DefaultRegistry,
	}.New()

	world2.Apply(w)

	slog.Info("Loaded world", "name", name, "dimension", dim)

	return w, nil
}

func GoldenHead() item.Stack {
	return item.NewStack(item.GoldenApple{}, 1).
		WithCustomName(lang.Colour("&r&g&lGolden Head")).
		WithValue("Head", true)
}
