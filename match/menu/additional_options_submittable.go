package menu

import (
	"errors"
	"time"

	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/bedrock-gophers/inv/inv"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/sandertv/gophertunnel/minecraft/text"
)

var (
	random500x500Slot       = 11
	doNotDisturbSlot        = 13
	matchPostSlot           = 15
	gracePeriodDurationSlot = 19
	finalHealSlot           = 20
	safeLootSlot            = 22
	initialFoodSlot         = 24
	openingAtSlot           = 25
	idkButSoonSlot          = 31
	fireLessBeforePvpSlot   = 38
	appleRateSlot           = 39
	shearsRateSlot          = 41
	netherSlot              = 42
)

type additionalOptionsSubmittable struct{ inv.Submittable }

func buildAdditional(prop *match.Properties) inv.Menu {
	var stacks = make([]item.Stack, 54)

	stacks[random500x500Slot] = item.NewStack(block.Grass{}, 1).
		WithCustomName(lang.SetupAdditionalOption500x500DisplayName.Build()).
		WithLore(lang.SetupAdditionalOption500x500Description.BuildMany(lang.NiceState(prop.Border().ShouldRandomizeTeleportAtThreshold()))...)

	stacks[doNotDisturbSlot] = item.NewStack(item.Sword{Tier: item.ToolTierGold}, 1).
		WithCustomName(lang.SetupAdditionalOptionDoNotDisturbDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionDoNotDisturbDescription.BuildMany(lang.NiceState(prop.DNDAtThreshold()))...)

	stacks[matchPostSlot] = item.NewStack(block.Flower{}, 1).
		WithCustomName(lang.SetupAdditionalOptionMatchPostDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionMatchPostDescription.BuildMany(lang.NiceState(prop.Announced()))...)

	stacks[gracePeriodDurationSlot] = item.NewStack(item.BlazePowder{}, 1).
		WithCustomName(lang.SetupAdditionalOptionGracePeriodDurationDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionGracePeriodDurationDescription.BuildMany(lang.NiceBorderTime(prop.PvPAt()))...)

	stacks[finalHealSlot] = item.NewStack(item.Cookie{}, 1).
		WithCustomName(lang.SetupAdditionalOptionFinalHealDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionFinalHealDescription.BuildMany(lang.NiceBorderTime(prop.HealAt()))...)

	stacks[safeLootSlot] = item.NewStack(block.EnderChest{}, 1).
		WithCustomName(lang.SetupAdditionalOptionSafeLootDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionSafeLootDescription.BuildMany(lang.NiceState(prop.SafeLootAtThreshold()))...)

	stacks[initialFoodSlot] = item.NewStack(item.Beef{Cooked: true}, 1).
		WithCustomName(lang.SetupAdditionalOptionInitialFoodDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionInitialFoodDescription.BuildMany(prop.InitialFood())...)

	stacks[openingAtSlot] = item.NewStack(item.Compass{}, 1).
		WithCustomName(lang.SetupAdditionalOptionOpeningAtDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionOpeningAtDescription.BuildMany(lang.DurationToRoundedTime(prop.OpeningAt().Sub(time.Now())))...)

	stacks[fireLessBeforePvpSlot] = item.NewStack(item.FlintAndSteel{}, 1).
		WithCustomName(lang.SetupAdditionalOptionFireLessBeforePvpDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionFireLessBeforePvpDescription.BuildMany(lang.NiceState(prop.FirelessBeforePvP()))...)
	stacks[appleRateSlot] = item.NewStack(item.Apple{}, 1).
		WithCustomName(lang.SetupAdditionalOptionAppleRateDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionAppleRateDescription.BuildMany(int(prop.AppleRate()))...)
	stacks[shearsRateSlot] = item.NewStack(item.Shears{}, 1).
		WithCustomName(lang.SetupAdditionalOptionShearsRateDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionShearsRateDescription.BuildMany(int(prop.ShearsRate()))...)
	stacks[netherSlot] = item.NewStack(block.Netherrack{}, 1).
		WithCustomName(lang.SetupAdditionalOptionNetherDisplayName.Build()).
		WithLore(lang.SetupAdditionalOptionNetherDescription.BuildMany(lang.NiceState(false))...)

	return inv.NewMenu(additionalOptionsSubmittable{}, lang.SetupAdditionalOptionsTitle.Build(), inv.ContainerChest{DoubleChest: true}).WithStacks(stacks...)
}

func (additionalOptionsSubmittable) Submit(p *player.Player, slot int, it item.Stack) {
	part := participant.ByXUID(p.XUID())
	if part == nil {
		panic("no part item")
	}

	prop := match.Current()
	if slot == random500x500Slot {
		prop.Border().ToggleRandomTeleportAtThreshold()
		_, _ = chat.Global.WriteString(lang.SetupAdditionalOption500x500BroadcastToggle.Build(p.Name(), lang.NiceState(prop.Border().ShouldRandomizeTeleportAtThreshold())))
	} else if slot == doNotDisturbSlot {
		prop.SetDNDAtThreshold(!prop.DNDAtThreshold())
		_, _ = chat.Global.WriteString(lang.SetupAdditionalOptionDoNotDisturbBroadcastToggle.Build(p.Name(), lang.NiceState(prop.DNDAtThreshold())))
	} else if slot == matchPostSlot {
		if err := prop.Announce(p.Name()); err != nil && !errors.Is(err, match.ErrAlreadyAnnounced) {
			panic("could not toggle match post: " + err.Error())
		} else if err != nil {
			p.Message(text.Red + "This match has already been announced and cannot be toggled again.")
		}
	} else if slot == gracePeriodDurationSlot {
		// TODO: Handle the grace period duration change
		p.Message(text.Red + "This feature is not implemented yet.")
	} else if slot == finalHealSlot {
		// TODO: Handle the final heal change
		p.Message(text.Red + "This feature is not implemented yet.")
	} else if slot == safeLootSlot {
		_, _ = chat.Global.WriteString(lang.SetupAdditionalOptionSafeLootBroadcastToggle.Build(p.Name(), lang.NiceState(prop.ToggleSafeLootAtThreshold())))
	} else if slot == initialFoodSlot {
		// TODO: Handle the initial food change
		p.Message(text.Red + "This feature is not implemented yet.")
	} else if slot == openingAtSlot {
		// TODO: Handle the opening at change
	} else if slot == fireLessBeforePvpSlot {
		_, _ = chat.Global.WriteString(lang.SetupAdditionalOptionFireLessBeforePvpBroadcastToggle.Build(p.Name(), lang.NiceState(prop.ToggleFirelessBeforePvP())))
	} else if slot == appleRateSlot {
		// TODO: Handle the apple rate change
		p.Message(text.Red + "This feature is not implemented yet.")
	} else if slot == shearsRateSlot {
		// TODO: Handle the shears rate change
	} else if slot == netherSlot {
		// TODO: Handle the nether change
	}

	inv.UpdateMenu(p, buildAdditional(prop))
}
