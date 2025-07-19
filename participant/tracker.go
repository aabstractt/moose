package participant

import (
	"github.com/df-mc/dragonfly/server/player"
	"go.uber.org/atomic"
	"sync"
)

type Tracker struct {
	xuid string
	name string

	offline *atomic.Bool

	ffaKills  *atomic.Int64
	ffaDeaths *atomic.Int64
}

// XUID returns the XUID of the participant.
func (t *Tracker) XUID() string {
	return t.xuid
}

// Name returns the name of the participant.
func (t *Tracker) Name() string {
	return t.name
}

// Offline returns whether the participant is currently offline.
func (t *Tracker) Offline() bool {
	if t.offline == nil {
		panic("participant/tracker: Offline called on a tracker without 'offline' initialized")
	}

	return t.offline.Load()
}

// FFAKills returns the number of kills in FFA mode.
func (t *Tracker) FFAKills() int64 {
	if t.ffaKills == nil {
		panic("participant/tracker: FFAKills called on a tracker without 'ffaKills' initialized")
	}

	return t.ffaKills.Load()
}

// IncrementFFAKills increments the number of kills in FFA mode by 1.
func (t *Tracker) IncrementFFAKills() {
	if t.ffaKills == nil {
		panic("participant/tracker: IncrementFFAKills called on a tracker without 'ffaKills' initialized")
	}

	t.ffaKills.Add(1)
}

// FFADeaths returns the number of deaths in FFA mode.
func (t *Tracker) FFADeaths() int64 {
	if t.ffaDeaths == nil {
		panic("participant/tracker: FFADeaths called on a tracker without 'ffaDeaths' initialized")
	}

	return t.ffaDeaths.Load()
}

// IncrementFFADeaths increments the number of deaths in FFA mode by 1.
func (t *Tracker) IncrementFFADeaths() {
	if t.ffaDeaths == nil {
		panic("participant/tracker: IncrementFFADeaths called on a tracker without 'ffaDeaths' initialized")
	}

	t.ffaDeaths.Add(1)
}

var (
	valuesMu sync.RWMutex        // Mutex to protect access to the values map
	values   map[string]*Tracker // Map of participant trackers indexed by their XUID
)

func ByXUID(xuid string) *Tracker {
	valuesMu.RLock()
	defer valuesMu.RUnlock()

	if values == nil {
		panic("participant/tracker: ByXUID() called before initialization")
	}

	return values[xuid]
}

func Store(p *player.Player) *Tracker {
	valuesMu.Lock()
	defer valuesMu.Unlock()

	if values == nil {
		panic("participant/tracker: Store() called before initialization")
	}

	t := &Tracker{
		xuid:      p.XUID(),
		name:      p.Name(),
		offline:   atomic.NewBool(false),
		ffaKills:  atomic.NewInt64(0),
		ffaDeaths: atomic.NewInt64(0),
	}

	values[p.XUID()] = t

	return t
}
