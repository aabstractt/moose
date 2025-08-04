package scenario

import (
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"strings"
)

var (
	conversionsAsStack = map[string]world.Item{
		"minecraft:coal_ore":          item.Coal{},
		"minecraft:iron_ore":          item.IronIngot{},
		"minecraft:gold_ore":          item.GoldIngot{},
		"minecraft:diamond_ore":       item.Diamond{},
		"minecraft:lapis_ore":         item.LapisLazuli{},
		"minecraft:emerald_ore":       item.Emerald{},
		"minecraft:quartz_ore":        item.NetherQuartz{},
		"minecraft:copper_ore":        item.CopperIngot{},
		"minecraft:nether_gold_ore":   item.GoldIngot{},
		"minecraft:nether_quartz_ore": item.NetherQuartz{},
		"minecraft:ancient_debris":    item.NetheriteScrap{},
	}

	conversionsAsXP = map[string]int{
		"minecraft:diamond":    5,
		"minecraft:emerald":    5,
		"minecraft:gold_ingot": 2,
		"minecraft:iron_ingot": 2,
		"minecraft:redstone":   2,
		"minecraft:coal":       1,
	}
)

type CutClean struct {
	*State

	multiplier   int
	xpMultiplier int
}

func (cc *CutClean) BlockBreak(p *player.Player, ctx *context.BlockBreakContext) {
	if ctx.Cancelled() || !match.Current().Started() {
		return
	}

	if !cc.Enabled() {
		return
	}

	part := participant.ByXUID(p.XUID())
	if part == nil {
		panic("match/scenario: participant not found for player " + p.Name())
	}

	if !part.Playing() {
		ctx.Cancel()
		return
	}

	ctx.SetXP(0)

	b, ok := p.Tx().Block(ctx.Pos()).(interface {
		block.Breakable
		world.Block
	})
	if !ok {
		return
	}

	held, _ := p.HeldItems()
	it, ok := held.Item().(item.Tool)
	if !ok {
		it = item.ToolNone{}
	}

	name, _ := b.EncodeBlock()
	if strings.HasSuffix(name, "_ore") && !b.BreakInfo().Effective(it) && !b.BreakInfo().Harvestable(it) {
		return
	}

	conv, ok := conversionsAsStack[name]
	if !ok {
		return
	}

	ctx.SetDrops([]item.Stack{item.NewStack(conv, cc.multiplier)})

	var xpAmount int
	encName, _ := conv.EncodeItem()
	if xp, ok := conversionsAsXP[encName]; ok {
		xpAmount = xp
	} else if _, ok := b.(block.LapisOre); ok {
		xpAmount = 4
	} else if _, ok := b.(block.Quartz); ok {
		xpAmount = 3
	}

	if xpAmount > 0 {
		ctx.SetXP(xpAmount * cc.xpMultiplier)
	}
}
