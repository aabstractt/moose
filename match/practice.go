package match

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/enchantment"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
	"go.uber.org/atomic"
	"math/rand"
)

type Practice struct {
	worldSize    *atomic.Uint32 // The size of the practice world, used to determine the dimensions of the practice area
	doNotDisturb *atomic.Bool   // Indicates if the practice mode has do-not-disturb enabled
	noClean      *atomic.Bool   // Indicates if the practice mode has no-clean enabled
	enabled      *atomic.Bool   // Indicates if the practice mode is enabled

	boardLines map[string]lang.MessageAsset // Lines to be displayed on the practice board, used for displaying messages in the practice world
}

func newPractice() *Practice {
	return &Practice{
		worldSize:    atomic.NewUint32(100),
		doNotDisturb: atomic.NewBool(true),
		noClean:      atomic.NewBool(true),
		enabled:      atomic.NewBool(true),
	}
}

func (prac *Practice) WorldSize() uint32 {
	if prac.worldSize == nil {
		panic("match/practice: WorldSize called on a Practice without 'worldSize' initialized")
	}

	return prac.worldSize.Load()
}

// DoNotDisturb returns whether the practice mode has do-not-disturb enabled.
func (prac *Practice) DoNotDisturb() bool {
	if prac.doNotDisturb == nil {
		panic("match/practice: DoNotDisturb called on a Practice without 'doNotDisturb' initialized")
	}

	return prac.doNotDisturb.Load()
}

// ToggleDoNotDisturb toggles the do-not-disturb state of the practice mode.
func (prac *Practice) ToggleDoNotDisturb() {
	if prac.doNotDisturb == nil {
		panic("match/practice: ToggleDoNotDisturb called on a Practice without 'doNotDisturb' initialized")
	}

	prac.doNotDisturb.Store(!prac.doNotDisturb.Load())
}

// NoCleanEnabled returns whether the practice mode has no-clean enabled.
func (prac *Practice) NoCleanEnabled() bool {
	if prac.noClean == nil {
		panic("match/practice: NoCleanEnabled called on a Practice without 'noClean' initialized")
	}

	return prac.noClean.Load()
}

// ToggleNoClean toggles the no-clean state of the practice mode.
func (prac *Practice) ToggleNoClean() {
	if prac.noClean == nil {
		panic("match/practice: ToggleNoClean called on a Practice without 'noClean' initialized")
	}

	prac.noClean.Store(!prac.noClean.Load())
}

// Enabled returns whether the practice mode is enabled.
func (prac *Practice) Enabled() bool {
	if prac.enabled == nil {
		panic("match/practice: Enabled called on a Practice without 'enabled' initialized")
	}

	return prac.enabled.Load()
}

// ToggleEnabled toggles the enabled state of the practice mode.
func (prac *Practice) ToggleEnabled() {
	if prac.enabled == nil {
		panic("match/practice: ToggleEnabled called on a Practice without 'enabled' initialized")
	}

	prac.enabled.Store(!prac.enabled.Load())
}

// Submit allows a player to join or leave the practice mode.
// If the player is currently in the practice world, they will be teleported to the spawn world.
// If the player is currently in the spawn world, they will be teleported to a random spawn point in the practice world.
// It also broadcasts a message to all players in the chat indicating the player's action.
// It updates the player's attributes if they join the practice mode.
// If the player leaves the practice mode, they will be teleported to the spawn world.
func (prac *Practice) Submit(p *player.Player, oldTxt *world.Tx) {
	var (
		msgToBroadcast lang.MessageAsset
		msgToSender    lang.MessageAsset
		dest           *world.World
	)
	if oldTxt.World() == moose.PracticeWorld {
		msgToBroadcast = lang.PracticePlayerLeft
		msgToSender = lang.PracticeLeftSuccess
		dest = moose.SpawnWorld
	} else {
		msgToBroadcast = lang.PracticePlayerJoined
		msgToSender = lang.PracticeJoinedSuccess
		dest = moose.PracticeWorld
	}

	// Count the number of players in the provided transaction.
	countWorldPlayers := func(tx *world.Tx) int {
		count := 0
		for range tx.Players() {
			count++
		}

		return count
	}

	var counter int
	// Count the online players from the old transaction if the destination is the spawn world,
	// this is because the old transaction is from the practice world,
	// and we want to count the players in the practice world.
	// Also, we need do this before the new transaction gets executed,
	// because when the new is executed, the old is already closed,
	// and we can't count the players in the old transaction.
	if dest == moose.SpawnWorld {
		counter = countWorldPlayers(oldTxt)
	}

	// Remove the player from the old world using the old transaction provided by
	// the command handler, so we can teleport them to the new world.
	oldTxt.RemoveEntity(p)

	// The world going to queue a new transaction to add the player to the new world.
	// This is done to ensure the player is added to the new world after the old world
	dest.Exec(func(newTx *world.Tx) {
		newPlayer, ok := newTx.AddEntity(p.H()).(*player.Player)
		if !ok {
			panic("match/practice: Submit failed to add player to new world transaction")
		}

		ResetAttributes(newPlayer)

		if dest == moose.PracticeWorld {
			GivePracticeAttributes(newPlayer)
			newPlayer.Teleport(RandomSpawn(newTx, prac.WorldSize()))

			// Count the online players from the new transaction,
			// this is because the new transaction is from the practice world,
			// and we want to count the players in the practice world.
			counter = countWorldPlayers(newTx)
		} else {
			newPlayer.Teleport(dest.Spawn().Vec3Centre())
		}

		p.Message(msgToSender.Build())

		_, err := chat.Global.WriteString(msgToBroadcast.Build(p.Name(), counter))
		if err != nil {
			panic("match/practice: Quit failed to send message: " + err.Error())
		}
	})
}

func (prac *Practice) HandleRespawn(part *participant.Tracker, p *player.Player, ctx *context.RespawnContext) {
	if !part.Practice() {
		panic("match/practice: HandleRespawn called on a participant that is not in practice mode")
	}

	ctx.SetDestination(RandomSpawn(p.Tx(), prac.WorldSize()))
	ResetAttributes(p)
	GivePracticeAttributes(p)
}

// RandomSpawn returns a random spawn point in the practice world.
// It generates random coordinates within the world size and ensures the spawn point is above the highest block at that position.
// The coordinates are adjusted to be in the center of a block, and the y-coordinate is set to be just above the highest block at that position.
// The function uses the provided transaction to access the world data and determine the highest block at the generated coordinates.
func RandomSpawn(tx *world.Tx, worldSize uint32) mgl64.Vec3 {
	x := rand.Intn(int(worldSize))
	if rand.Intn(2) == 0 {
		x = -x
	}

	z := rand.Intn(int(worldSize))
	if rand.Intn(2) == 0 {
		z = -z
	}

	pos := cube.Pos{x, tx.HighestBlock(x, z) + 1, z}
	b := tx.Block(pos)
	if _, ok := b.(block.Air); ok {
		return pos.Vec3Centre()
	} else if _, ok := b.(block.Water); ok {
		return pos.Vec3Centre()
	} else if _, ok := b.(world.Liquid); ok {
		return pos.Vec3Centre()
	} else if _, ok := b.(block.Lava); ok {
		return pos.Vec3Centre()
	} else if _, ok := b.(block.Flower); ok {
		return pos.Vec3Centre()
	} else if _, ok := b.(block.DoubleFlower); ok {
		return pos.Vec3Centre()
	} else if _, ok := b.(block.DoubleTallGrass); ok {
		return pos.Vec3Centre()
	}

	return RandomSpawn(tx, worldSize)
}

func ResetAttributes(p *player.Player) {
	p.Heal(p.MaxHealth(), entity.FoodHealingSource{})
	p.SetGameMode(world.GameModeSurvival)
	p.EnableInstantRespawn()
	p.SetFood(20)

	p.Inventory().Clear()
	p.Armour().Clear()
}

func GivePracticeAttributes(p *player.Player) {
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

	_, _ = p.Inventory().AddItem(item.NewStack(item.Beef{Cooked: true}, 64))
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
