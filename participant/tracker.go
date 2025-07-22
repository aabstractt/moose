package participant

import (
	"github.com/aabstractt/moose"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/enchantment"
	"github.com/df-mc/dragonfly/server/player"
	"go.uber.org/atomic"
	"math/rand"
	"sync"
)

type Tracker struct {
	xuid string
	name string

	offline *atomic.Bool

	ffaKills  *atomic.Int64
	ffaDeaths *atomic.Int64

	cleanProtTrackable *CleanProtectionTrackable
	dndTrackable       *DoNotDisturbTrackable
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

func (t *Tracker) ToggleOffline() {
	if t.offline == nil {
		panic("participant/tracker: ToggleOffline called on a tracker without 'offline' initialized")
	}

	t.offline.Store(!t.offline.Load())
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

// CleanProtectionTrackable returns the CleanProtectionTrackable for the participant, if it exists.
func (t *Tracker) CleanProtectionTrackable() *CleanProtectionTrackable {
	if t.cleanProtTrackable == nil {
		panic("participant/tracker: CleanProtectionTrackable called on a tracker without 'cleanProtTrackable' initialized")
	}

	return t.cleanProtTrackable
}

func (t *Tracker) DoNotDisturbTrackable() *DoNotDisturbTrackable {
	if t.dndTrackable == nil {
		panic("participant/tracker: DoNotDisturbTrackable called on a tracker without 'dndTrackable' initialized")
	}

	return t.dndTrackable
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

		cleanProtTrackable: &CleanProtectionTrackable{},
		dndTrackable:       &DoNotDisturbTrackable{},
	}

	values[p.XUID()] = t

	return t
}

func GivePracticeAttributes(p *player.Player) {
	p.Inventory().Clear()
	p.Armour().Clear()

	p.Armour().SetHelmet(item.NewStack(item.Helmet{Tier: randomArmourTier(item.ArmourTierDiamond{}, item.ArmourTierIron{})}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Protection, rand.Intn(2)+1)))
	p.Armour().SetChestplate(item.NewStack(item.Chestplate{Tier: randomArmourTier(item.ArmourTierDiamond{}, item.ArmourTierIron{})}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Protection, rand.Intn(2)+1)))
	p.Armour().SetLeggings(item.NewStack(item.Leggings{Tier: randomArmourTier(item.ArmourTierDiamond{}, item.ArmourTierIron{})}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Protection, rand.Intn(2)+1)))
	p.Armour().SetBoots(item.NewStack(item.Boots{Tier: randomArmourTier(item.ArmourTierDiamond{}, item.ArmourTierIron{})}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Protection, rand.Intn(2)+1)))

	var swordTier item.ToolTier
	if rand.Intn(10) > 5 {
		swordTier = item.ToolTierDiamond
	} else {
		swordTier = item.ToolTierIron
	}

	_, _ = p.Inventory().AddItem(item.NewStack(item.Sword{Tier: swordTier}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Sharpness, rand.Intn(2)+1)))
	_, _ = p.Inventory().AddItem(item.NewStack(item.Bow{}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Power, rand.Intn(2)+1)))

	_, _ = p.Inventory().AddItem(item.NewStack(item.RabbitFoot{}, 64))
	_, _ = p.Inventory().AddItem(item.NewStack(item.GoldenApple{}, rand.Intn(6)+1))
	_, _ = p.Inventory().AddItem(moose.GoldenHead())
	_, _ = p.Inventory().AddItem(moose.GoldenHead())
	_, _ = p.Inventory().AddItem(moose.GoldenHead())
	_, _ = p.Inventory().AddItem(item.NewStack(item.Pickaxe{Tier: item.ToolTierDiamond}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Efficiency, rand.Intn(2)+1)))
	_, _ = p.Inventory().AddItem(item.NewStack(item.Axe{Tier: item.ToolTierDiamond}, 1).
		WithEnchantments(item.NewEnchantment(enchantment.Efficiency, rand.Intn(2)+1)))
	_, _ = p.Inventory().AddItem(item.NewStack(block.Planks{}, 64))
	_, _ = p.Inventory().AddItem(item.NewStack(item.Arrow{}, 64))
	_, _ = p.Inventory().AddItem(item.NewStack(block.Cobblestone{}, 64))
	_, _ = p.Inventory().AddItem(item.NewStack(item.Bucket{Content: item.LiquidBucketContent(block.Water{})}, 1))
	_, _ = p.Inventory().AddItem(item.NewStack(item.Bucket{Content: item.LiquidBucketContent(block.Water{})}, 1))
	_, _ = p.Inventory().AddItem(item.NewStack(item.Bucket{Content: item.LiquidBucketContent(block.Lava{})}, 1))
	_, _ = p.Inventory().AddItem(item.NewStack(item.Bucket{Content: item.LiquidBucketContent(block.Lava{})}, 1))
}
func randomArmourTier(first, second item.ArmourTier) item.ArmourTier {
	if rand.Intn(10) > 5 {
		return first
	}
	return second
}
