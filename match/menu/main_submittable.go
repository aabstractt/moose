package menu

import (
	_ "unsafe" // For go:linkname

	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/scenario"
	"github.com/aabstractt/moose/participant"
	"github.com/bedrock-gophers/inv/inv"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/session"
)

var (
	mainScenariosSlot         = 12
	mainBorderOptionsSlot     = 14
	mainPracticeToggleSlot    = 20
	mainAdditionalOptionsSlot = 22
	mainModeSlot              = 24
	mainTeamSizeSlot          = 31
)

type MainSubmittable struct{ inv.Submittable }

func ShowMainMenu(p *player.Player) {
	buildAndShowMainMenu(
		p,
		match.Current(),
		inv.NewMenu(MainSubmittable{}, lang.SetupMainMenuTitle.Build(), inv.ContainerChest{DoubleChest: true}),
		true,
	)
}

func buildAndShowMainMenu(p *player.Player, prop *match.Properties, m inv.Menu, send bool) {
	var stacks = make([]item.Stack, 54)

	// Scenarios
	stacks[mainScenariosSlot] = item.NewStack(item.Compass{}, 1).
		WithCustomName(lang.SetupMainScenariosDisplayName.Build()).
		WithLore(lang.SetupMainScenariosDescription.BuildMany(scenario.MenuDescription())...)

	// Border Options
	stacks[mainBorderOptionsSlot] = item.NewStack(block.Bedrock{}, 1).
		WithCustomName(lang.SetupMainBorderOptionsDisplayName.Build()).
		WithLore(lang.SetupMainBorderOptionsDescription.BuildMany(
			prop.Border().InitialSize(),
			lang.NiceBorderTime(prop.Border().FirstShrinkAt()),
			lang.NiceBorderTime(prop.Border().ShrinkInterval()),
		)...)

	stacks[mainPracticeToggleSlot] = item.NewStack(item.Sword{Tier: item.ToolTierDiamond}, 1).
		WithCustomName(lang.SetupMainPracticeToggleDisplayName.Build()).
		WithLore(lang.SetupMainPracticeToggleDescription.BuildMany(lang.NiceState(match.Current().Practice().Enabled()))...)

	stacks[mainModeSlot] = item.NewStack(item.Diamond{}, 1).
		WithCustomName(lang.SetupMainModeDisplayName.Build()).
		WithLore(lang.SetupMainModeDescription.BuildMany("Classic")...)

	stacks[mainAdditionalOptionsSlot] = item.NewStack(block.EnchantingTable{}, 1).
		WithCustomName(lang.SetupMainAdditionalOptionsDisplayName.Build()).
		WithLore(lang.SetupMainAdditionalOptionsDescription.BuildMany(
			lang.NiceBorderTime(prop.PvPAt()),
			lang.NiceBorderTime(prop.HealAt()),
			lang.NiceState(false),
			prop.ShearsRate(),
			prop.AppleRate(),
		)...)

	stacks[mainTeamSizeSlot] = item.NewStack(item.Helmet{Tier: item.ArmourTierGold{}}, 1).
		WithCustomName(lang.SetupMainTeamSizeDisplayName.Build()).
		WithLore(lang.SetupMainTeamSizeDescription.BuildMany(match.Current().TeamSize().DisplayName())...)

	m = m.WithStacks(stacks...)

	if send {
		inv.SendMenu(p, m)
	} else {
		inv.UpdateMenu(p, m)
	}
}

func (MainSubmittable) Submit(p *player.Player, slot int, _ item.Stack) {
	part := participant.ByXUID(p.XUID())
	if part == nil {
		panic("participant not found for player " + p.Name())
	}

	prop := match.Current()
	if slot == mainPracticeToggleSlot {
		match.Current().Practice().ToggleEnabled()
		buildAndShowMainMenu(p, prop, last_menu(part.Session()), false)
	} else if slot == mainAdditionalOptionsSlot {
		inv.UpdateMenu(p, buildAdditional(prop))
	}
}

//go:linkname last_menu github.com/bedrock-gophers/inv/inv.lastMenu
func last_menu(*session.Session) inv.Menu
