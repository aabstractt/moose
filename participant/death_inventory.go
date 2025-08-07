package participant

import (
	"strconv"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
)

type DeathInventory struct {
	// Inventory holds the items that were in the participant's inventory at the time of death.
	inventory []item.Stack
	// Armour holds the items that were in the participant's armour slots at the time of death.
	armour []item.Stack

	// HeldSlot indicates which slot was held by the participant at the time of death.
	heldSlot int
}

func (d *DeathInventory) Inventory() []item.Stack {
	return d.inventory
}

func (d *DeathInventory) Armour() []item.Stack {
	return d.armour
}

func (d *DeathInventory) HeldSlot() int {
	return d.heldSlot
}

func (d *DeathInventory) Backup(p *player.Player) {
	d.inventory = p.Inventory().Items()
	d.armour = p.Armour().Items()
	d.heldSlot = p.HeldSlot()
}

func (d *DeathInventory) Restore(p *player.Player) {
	p.Inventory().Clear()
	p.Armour().Clear()

	for slot, it := range d.inventory {
		p.Inventory().SetItem(slot, it)
	}

	for slot, it := range d.armour {
		if slot == 0 {
			p.Armour().SetHelmet(it)
		} else if slot == 1 {
			p.Armour().SetChestplate(it)
		} else if slot == 2 {
			p.Armour().SetLeggings(it)
		} else if slot == 3 {
			p.Armour().SetBoots(it)
		} else {
			panic("participant/death_inventory: Invalid armour slot index: " + strconv.Itoa(slot))
		}
	}

	if err := p.SetHeldSlot(d.heldSlot); err != nil {
		panic("participant/death_inventory: Restore failed to set held slot: " + err.Error())
	}
}
