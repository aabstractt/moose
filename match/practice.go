package match

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/participant"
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
	enabled      *atomic.Bool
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

// NoClean returns whether the practice mode has no-clean enabled.
func (prac *Practice) NoClean() bool {
	if prac.noClean == nil {
		panic("match/practice: NoClean called on a Practice without 'noClean' initialized")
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
		broadcastMsg    string
		senderNotifyMsg string
		dest            *world.World
	)
	if oldTxt.World() == moose.PracticeWorld {
		broadcastMsg = "<dark_aqua>" + p.Name() + "</dark_aqua> <yellow>has left the <dark_aqua>Practice Mode</dark_aqua>!</yellow>"
		senderNotifyMsg = "<yellow>You have left the <dark_aqua>Practice Mode</dark_aqua>!</yellow>"
		dest = moose.SpawnWorld
	} else {
		broadcastMsg = "<dark_aqua>" + p.Name() + "</dark_aqua> <yellow>has joined to the <dark_aqua>Practice Mode</dark_aqua>!</yellow>"
		senderNotifyMsg = "<yellow>You have joined to the <dark_aqua>Practice Mode</dark_aqua>!</yellow>"
		dest = moose.PracticeWorld
	}

	// Remove the player from the old world using the old transaction provided by
	// the command handler, so we can teleport them to the new world.
	oldTxt.RemoveEntity(p)

	// The world going to queue a new transaction to add the player to the new world.
	// This is done to ensure the player is added to the new world after the old world
	dest.Exec(func(newTx *world.Tx) {
		newTx.AddEntity(p.H())

		if dest == moose.PracticeWorld {
			participant.GivePracticeAttributes(p)
			p.Teleport(prac.RandomSpawn(oldTxt))
		} else {
			p.Teleport(dest.Spawn().Vec3Centre())
		}
	})

	_, err := chat.Global.WriteString(moose.Prefix() + broadcastMsg)
	if err != nil {
		panic("match/practice: Quit failed to send message: " + err.Error())
	}

	p.Message(moose.Prefix() + senderNotifyMsg)
}

func (prac *Practice) RandomSpawn(tx *world.Tx) mgl64.Vec3 {
	worldSize := prac.WorldSize()

	x := rand.Intn(int(worldSize))
	if rand.Intn(2) == 0 {
		x = -x
	}

	z := rand.Intn(int(worldSize))
	if rand.Intn(2) == 0 {
		z = -z
	}

	return mgl64.Vec3{float64(x) + 0.5, float64(tx.HighestBlock(x, z)) + 0.5, float64(z) + 0.5}
}
