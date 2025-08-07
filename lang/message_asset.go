package lang

import (
	"fmt"
	"log/slog"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var (
	Prefix = newMessageAsset("defaults.prefix")

	BooleanTrueAsState  = newMessageAsset("defaults.boolean.true_as_state")
	BooleanFalseAsState = newMessageAsset("defaults.boolean.false_as_state")

	SetupMainMenuTitle                 = newMessageAsset("setup.main_menu.title")
	SetupMainPracticeToggleDisplayName = newMessageAsset("setup.main_menu.practice_toggle.display_name")
	SetupMainPracticeToggleDescription = newMessageAsset("setup.main_menu.practice_toggle.description", "state")
	SetupMainScenariosDisplayName      = newMessageAsset("setup.main_menu.scenarios.display_name")
	SetupMainScenariosDescription      = newMessageAsset("setup.main_menu.scenarios.description", "values")
	SetupMainBorderOptionsDisplayName  = newMessageAsset("setup.main_menu.border_options.display_name")
	SetupMainBorderOptionsDescription  = newMessageAsset(
		"setup.main_menu.border_options.description",
		"initial_size",
		"first_shrink_at",
		"shrink_interval",
	)
	SetupMainModeDisplayName              = newMessageAsset("setup.main_menu.mode.display_name")
	SetupMainModeDescription              = newMessageAsset("setup.main_menu.mode.description", "current")
	SetupMainAdditionalOptionsDisplayName = newMessageAsset("setup.main_menu.additional_options.display_name")
	SetupMainAdditionalOptionsDescription = newMessageAsset(
		"setup.main_menu.additional_options.description",
		"pvp_at",
		"heal_at",
		"nether_state",
		"shears_rate",
		"apple_rate",
	)
	SetupMainTeamSizeDisplayName = newMessageAsset("setup.main_menu.team_size.display_name")
	SetupMainTeamSizeDescription = newMessageAsset("setup.main_menu.team_size.description", "current")

	SetupAdditionalOptionsTitle = newMessageAsset("setup.additional_options.title")

	SetupAdditionalOption500x500DisplayName     = newMessageAsset("setup.additional_options.500x500_random.display_name")
	SetupAdditionalOption500x500Description     = newMessageAsset("setup.additional_options.500x500_random.description", "state")
	SetupAdditionalOption500x500BroadcastToggle = newMessageAsset("setup.additional_options.500x500_random.broadcast_toggle", "player", "state")

	SetupAdditionalOptionDoNotDisturbDisplayName     = newMessageAsset("setup.additional_options.do_not_disturb.display_name")
	SetupAdditionalOptionDoNotDisturbDescription     = newMessageAsset("setup.additional_options.do_not_disturb.description", "state")
	SetupAdditionalOptionDoNotDisturbBroadcastToggle = newMessageAsset("setup.additional_options.do_not_disturb.broadcast_toggle", "player", "state")

	SetupAdditionalOptionMatchPostDisplayName     = newMessageAsset("setup.additional_options.match_post.display_name")
	SetupAdditionalOptionMatchPostDescription     = newMessageAsset("setup.additional_options.match_post.description", "state")
	SetupAdditionalOptionMatchPostBroadcastToggle = newMessageAsset("setup.additional_options.match_post.broadcast_toggle", "player", "state")

	SetupAdditionalOptionGracePeriodDurationDisplayName      = newMessageAsset("setup.additional_options.grace_period_duration.display_name")
	SetupAdditionalOptionGracePeriodDurationDescription      = newMessageAsset("setup.additional_options.grace_period_duration.description", "current")
	SetupAdditionalOptionGracePeriodDurationPrompt           = newMessageAsset("setup.additional_options.grace_period_duration.prompt", "current")
	SetupAdditionalOptionGracePeriodDurationPromptCancelled  = newMessageAsset("setup.additional_options.grace_period_duration.prompt_cancelled")
	SetupAdditionalOptionGracePeriodDurationBroadcastChanged = newMessageAsset("setup.additional_options.grace_period_duration.broadcast_changed", "player", "value")

	SetupAdditionalOptionFinalHealDisplayName             = newMessageAsset("setup.additional_options.final_heal.display_name")
	SetupAdditionalOptionFinalHealDescription             = newMessageAsset("setup.additional_options.final_heal.description", "current")
	SetupAdditionalOptionFinalHealDurationPrompt          = newMessageAsset("setup.additional_options.final_heal.duration_prompt", "current")
	SetupAdditionalOptionFinalHealDurationPromptCancelled = newMessageAsset("setup.additional_options.final_heal.duration_prompt_cancelled")
	SetupAdditionalOptionFinalHealBroadcastChanged        = newMessageAsset("setup.additional_options.final_heal.broadcast_changed", "player", "value")

	SetupAdditionalOptionSafeLootDisplayName     = newMessageAsset("setup.additional_options.safe_loot.display_name")
	SetupAdditionalOptionSafeLootDescription     = newMessageAsset("setup.additional_options.safe_loot.description", "state")
	SetupAdditionalOptionSafeLootBroadcastToggle = newMessageAsset("setup.additional_options.safe_loot.broadcast_toggle", "player", "state")

	SetupAdditionalOptionInitialFoodDisplayName      = newMessageAsset("setup.additional_options.initial_food.display_name")
	SetupAdditionalOptionInitialFoodDescription      = newMessageAsset("setup.additional_options.initial_food.description", "current")
	SetupAdditionalOptionInitialFoodPrompt           = newMessageAsset("setup.additional_options.initial_food.prompt", "current")
	SetupAdditionalOptionInitialFoodPromptCancelled  = newMessageAsset("setup.additional_options.initial_food.prompt_cancelled")
	SetupAdditionalOptionInitialFoodBroadcastChanged = newMessageAsset("setup.additional_options.initial_food.broadcast_changed", "player", "value")

	SetupAdditionalOptionOpeningAtDisplayName      = newMessageAsset("setup.additional_options.opening_at.display_name")
	SetupAdditionalOptionOpeningAtDescription      = newMessageAsset("setup.additional_options.opening_at.description", "current")
	SetupAdditionalOptionOpeningAtPrompt           = newMessageAsset("setup.additional_options.opening_at.prompt", "current")
	SetupAdditionalOptionOpeningAtPromptCancelled  = newMessageAsset("setup.additional_options.opening_at.prompt_cancelled")
	SetupAdditionalOptionOpeningAtBroadcastChanged = newMessageAsset("setup.additional_options.opening_at.broadcast_changed", "player", "value")

	SetupAdditionalOptionFireLessBeforePvpDisplayName     = newMessageAsset("setup.additional_options.fire_less_before_pvp.display_name")
	SetupAdditionalOptionFireLessBeforePvpDescription     = newMessageAsset("setup.additional_options.fire_less_before_pvp.description", "state")
	SetupAdditionalOptionFireLessBeforePvpBroadcastToggle = newMessageAsset("setup.additional_options.fire_less_before_pvp.broadcast_toggle", "player", "state")

	SetupAdditionalOptionAppleRateDisplayName      = newMessageAsset("setup.additional_options.apple_rate.display_name")
	SetupAdditionalOptionAppleRateDescription      = newMessageAsset("setup.additional_options.apple_rate.description", "current")
	SetupAdditionalOptionAppleRatePrompt           = newMessageAsset("setup.additional_options.apple_rate.prompt", "current")
	SetupAdditionalOptionAppleRatePromptCancelled  = newMessageAsset("setup.additional_options.apple_rate.prompt_cancelled")
	SetupAdditionalOptionAppleRateBroadcastChanged = newMessageAsset("setup.additional_options.apple_rate.broadcast_changed", "player", "value")

	SetupAdditionalOptionShearsRateDisplayName      = newMessageAsset("setup.additional_options.shears_rate.display_name")
	SetupAdditionalOptionShearsRateDescription      = newMessageAsset("setup.additional_options.shears_rate.description", "current")
	SetupAdditionalOptionShearsRatePrompt           = newMessageAsset("setup.additional_options.shears_rate.prompt", "current")
	SetupAdditionalOptionShearsRatePromptCancelled  = newMessageAsset("setup.additional_options.shears_rate.prompt_cancelled")
	SetupAdditionalOptionShearsRateBroadcastChanged = newMessageAsset("setup.additional_options.shears_rate.broadcast_changed", "player", "value")

	SetupAdditionalOptionNetherDisplayName     = newMessageAsset("setup.additional_options.nether.display_name")
	SetupAdditionalOptionNetherDescription     = newMessageAsset("setup.additional_options.nether.description", "state")
	SetupAdditionalOptionNetherBroadcastToggle = newMessageAsset("setup.additional_options.nether.broadcast_toggle", "player", "state")

	MatchTimerSet          = newMessageAsset("match.timer_set", "countdown")
	MatchTimerSetBroadcast = newMessageAsset("match.timer_set_broadcast", "countdown")

	MatchPvPSet           = newMessageAsset("match.pvp_set", "countdown")
	MatchPvPSetBroadcast  = newMessageAsset("match.pvp_set_broadcast", "countdown")
	MatchHealSet          = newMessageAsset("match.heal_set", "countdown")
	MatchHealSetBroadcast = newMessageAsset("match.heal_set_broadcast", "countdown")

	MatchScatteringBroadcastCountdownEnd = newMessageAsset("match.scattering_broadcast_countdown_end")
	MatchScatteringBroadcastCountdown    = newMessageAsset(
		"match.scattering_broadcast_countdown",
		"remaining",
	)
	MatchSuccessfullyScattered = newMessageAsset("match.successfully_scattered", "scattered_count")
	MatchSuccessfullyStarted   = newMessageAsset("match.successfully_started", "pvp_remaining", "border_remaining")

	MatchPvPBroadcastCountdown = newMessageAsset(
		"match.pvp_broadcast_countdown",
		"remaining",
	)
	MatchPvPBroadcastCountdownEnd = newMessageAsset("match.pvp_broadcast_countdown_end")
	MatchHealBroadcastCountdown   = newMessageAsset(
		"match.heal_broadcast_countdown",
		"remaining",
	)
	MatchHealBroadcastCountdownEnd = newMessageAsset("match.heal_broadcast_countdown_end")

	ScenarioCutCleanDisplayName = newMessageAsset("scenario.cut_clean.display_name")
	ScenarioCutCleanDescription = newMessageAsset("scenario.cut_clean.description")
	ScenarioFireLessDisplayName = newMessageAsset("scenario.fire_less.display_name")
	ScenarioFireLessDescription = newMessageAsset("scenario.fire_less.description")

	ScenarioNoCleanDisplayName           = newMessageAsset("scenario.no_clean.display_name")
	ScenarioNoCleanDescription           = newMessageAsset("scenario.no_clean.description")
	ScenarioNoCleanVictimUnderProtection = newMessageAsset(
		"scenario.no_clean.victim_under_protection",
		"player",
	)
	ScenarioNoCleanLossProtection  = newMessageAsset("scenario.no_clean.loss_protection")
	ScenarioNoCleanGivenProtection = newMessageAsset("scenario.no_clean.given_protection")

	ScenarioDoNotDisturbDisplayName   = newMessageAsset("scenario.do_not_disturb.display_name")
	ScenarioDoNotDisturbDescription   = newMessageAsset("scenario.do_not_disturb.description")
	ScenarioDoNotDisturbSuccessLinked = newMessageAsset(
		"scenario.do_not_disturb.success_linked",
		"player",
	)
	ScenarioDoNotDisturbVictimCannotBeAttacked = newMessageAsset(
		"scenario.do_not_disturb.victim_cannot_be_attacked",
		"player",
	)
	ScenarioDoNotDisturbCannotAttack = newMessageAsset(
		"scenario.do_not_disturb.cannot_attack",
		"player",
	)
	ScenarioDoNotDisturbExpired = newMessageAsset("scenario.do_not_disturb.expired", "player")

	PracticeJoinedSuccess = newMessageAsset(
		"practice.joined_success",
	)
	PracticeLeftSuccess = newMessageAsset(
		"practice.left_success",
	)
	PracticePlayerJoined = newMessageAsset(
		"practice.player_joined",
		"player", "online_count",
	)
	PracticePlayerLeft = newMessageAsset(
		"practice.player_left",
		"player", "online_count",
	)

	BoardPracticeOnlineCounter = newMessageAsset("board.practice_online_counter", "online_count", "practice_count")
	BoardPracticeKills         = newMessageAsset("board.practice_kills", "amount", "kdr")

	BoardPlayerPing    = newMessageAsset("board.player_ping", "ping")
	BoardOnlineCounter = newMessageAsset("board.online_counter", "online_count", "max_slots")

	BoardGameTime               = newMessageAsset("board.game_time", "duration")
	BoardRemainingCounter       = newMessageAsset("board.remaining_counter", "count", "max_count")
	BoardBorderWithoutRemaining = newMessageAsset("board.border_without_remaining", "size")
	BoardBorderWithRemaining    = newMessageAsset("board.border_with_remaining", "size", "remaining")

	BoardGameType                  = newMessageAsset("board.game_type", "value")
	BoardMatchHost                 = newMessageAsset("board.match_host", "name")
	BoardScatteringCountdown       = newMessageAsset("board.scattering_countdown", "remaining")
	BoardScenarios                 = newMessageAsset("board.scenarios.content", "first_scenario", "second_scenario", "third_scenario")
	BoardScenariosMoreThanExpected = newMessageAsset("board.scenarios.more_than_expected", "exceeded_count")
	BoardScatteredPlayers          = newMessageAsset("board.scattered_players", "count", "max_count", "online_count")
	BoardCleanProtection           = newMessageAsset("board.clean_protection", "remaining")
	BoardDoNotDisturb              = newMessageAsset("board.do_not_disturb", "remaining")

	registry map[string]any // payload is the raw data from the assets/messages.yml file.

	colors = []string{
		"&0",
		"&1",
		"&2",
		"&3",
		"&4",
		"&5",
		"&7",
		"&6",
		"&8",
		"&9",
		"&a",
		"&b",
		"&d",
		"&c",
		"&e",
		"&f",
		"&g",
		"&h",
		"&i",
		"&j",
		"&k",
		"&l",
		"&m",
		"&n",
		"&o",
		"&p",
		"&q",
		"&r",
		"&s",
		"&t",
		"&u",
	}
	defaultMissingKey = Colour("&f<Missing key '&a%s&f'>")
)

type MessageAsset struct {
	path    string   // path is the key for the translation message.
	content string   // content is the translation message itself, fetched from the registry.
	params  []string // params are the parameters for the translation message.
}

func newMessageAsset(path string, params ...string) MessageAsset {
	if registry == nil {
		slog.Info("lang/message_asset: registry is nil, adjusting...")
		adjust()
	}

	content := msg(path)
	if strings.Contains(content, "<!") {
		content = regexp.MustCompile(`<!([^>]+)>`).ReplaceAllStringFunc(content, func(match string) string {
			return msg(match[2 : len(match)-1]) // Recursively call content to resolve the input
		})
	}

	return MessageAsset{
		path:    path,
		content: Colour(content),
		params:  params,
	}
}

func (msgAsset MessageAsset) Build(replacements ...any) string {
	if msgAsset.content == "" {
		return fmt.Sprintf(defaultMissingKey, msgAsset.path)
	}

	if len(msgAsset.params) > len(replacements) {
		panic(fmt.Sprintf("lang/message_asset > %s: not enough replacements provided for parameters. Expected %d, got %d", msgAsset.path, len(msgAsset.params), len(replacements)))
	}

	var replacers []string
	for i, param := range msgAsset.params {
		replacers = append(replacers, fmt.Sprintf("<%s>", param))
		replacers = append(replacers, fmt.Sprint(replacements[i]))
	}

	return strings.NewReplacer(replacers...).Replace(msgAsset.content)
}

func (msgAsset MessageAsset) BuildMany(replacements ...any) []string {
	return strings.Split(msgAsset.Build(replacements), "\n")
}

func msg(path string) string {
	if str, ok := registry[path].(string); ok {
		return str
	}

	base := registry

	split := strings.Split(path, ".")
	for i := 0; i < len(split); i++ {
		if reg, ok := base[split[i]].(map[string]any); ok {
			base = reg
		} else if str, ok := base[split[i]].(string); ok {
			return Colour(str)
		} else if m2, ok := base[split[i]].([]any); ok {
			var m2Strings []string
			for _, v := range m2 {
				if str, ok := v.(string); ok {
					m2Strings = append(m2Strings, str)
				}
			}

			if len(m2Strings) == 0 {
				panic("lang/message_asset: content called with a path that resolves to an empty string slice, this should not happen")
			}

			return Colour(strings.Join(m2Strings, "\n"))
		}
	}

	return ""
}

// minecraftReplacer and ansiReplacer are used to translate ANSI formatting codes to Minecraft formatting
// codes and vice versa.
var minecraftReplacer *strings.Replacer

func adjust() {
	if _, err := os.Stat("assets/messages.yml"); os.IsNotExist(err) {
		panic("lang/message_asset: assets/messages.yml does not exist, please create it with the required fields")
	}

	payloadAsBytes, err := os.ReadFile("assets/messages.yml")
	if err != nil {
		panic("lang/message_asset: read assets/messages.yml: " + err.Error())
	}

	if err := yaml.Unmarshal(payloadAsBytes, &registry); err != nil {
		panic("lang/message_asset: unmarshal assets/messages.yml: " + err.Error())
	}

	var stringToMinecraft []string
	for _, color := range colors {
		stringToMinecraft = append(stringToMinecraft, color, strings.Replace(color, "&", "§", -1))
	}

	minecraftReplacer = strings.NewReplacer(stringToMinecraft...)
}

func Colour(s string) string {
	if minecraftReplacer == nil {
		panic("lang/message_asset: minecraft replacer not set")
	}

	return minecraftReplacer.Replace(s)
}

func DurationToRoundedTime(dur time.Duration) string {
	return SecondsToRoundedTime(DurationToSeconds(dur))
}

func SecondsToRoundedTime(sec int) string {
	var format string

	if sec < 60 {
		format = strconv.Itoa(sec) + " second"
	} else {
		format = strconv.Itoa(int(sec)/60) + " minute"
	}

	if sec != 1 && sec != 60 {
		format += "s"
	}

	return format
}

func DurationToSeconds(dur time.Duration) int {
	if dur < 100*time.Millisecond { // If the duration is less than 100 milliseconds, return 0
		return 0
	}

	return int(dur.Milliseconds() / 1000)
}

func FormatCountdown(dur time.Duration) string {
	if dur < 100*time.Millisecond { // If the duration is less than 100 milliseconds, return "00:00"
		return ""
	}

	totalSeconds := float64(dur.Milliseconds()) / 1000.0

	minutes := int(totalSeconds) / 60
	seconds := totalSeconds - float64(minutes*60)

	secondsInt := int(math.Floor(seconds))
	if minutes > 0 {
		// Format with minutes: "m:ss.d"
		return fmt.Sprintf("%d:%02d", minutes, secondsInt)
	}

	// Format with just seconds: "ss.d"
	return fmt.Sprintf("%d.%d", secondsInt, int((seconds-float64(secondsInt))*10)) + "s"
}

func NiceBorderTime(dur time.Duration) string {
	if dur < 100*time.Millisecond { // If the duration is less than 100 milliseconds, return "0s"
		return "0s"
	}

	totalSeconds := float64(dur.Milliseconds()) / 1000.0

	minutes := int(totalSeconds) / 60
	if minutes > 0 {
		return fmt.Sprintf("%dm", minutes)
	}

	// Format with just seconds: "ss.d"
	seconds := totalSeconds - float64(minutes*60)
	secondsInt := int(math.Floor(seconds))
	return fmt.Sprintf("%d.%d", secondsInt, int((seconds-float64(secondsInt))*10)) + "s"
}

func NiceGameTime(dur time.Duration) string {
	if dur < 100*time.Millisecond { // If the duration is less than 100 milliseconds, return "0s"
		return "00:00"
	}

	totalSeconds := float64(dur.Milliseconds()) / 1000.0

	minutes := int(totalSeconds) / 60
	seconds := totalSeconds - float64(minutes*60)
	if minutes >= 60 {
		return fmt.Sprintf("%02d:%02d:%02d", minutes/60, minutes%60, int(seconds))
	} else {
		return fmt.Sprintf("%02d:%02d", minutes, int(seconds))
	}
}

// ParseDurationString parses a duration string like "2d3h5m" and returns the total milliseconds.
// Returns -1 if the input is invalid or empty.
func ParseDurationString(input string) time.Duration {
	if input == "" {
		return -1
	}

	var result time.Duration
	var number strings.Builder

	for _, c := range input {
		if c >= '0' && c <= '9' {
			number.WriteRune(c)
		} else if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			numberString := number.String()
			if numberString == "" {
				continue
			}

			value, err := strconv.Atoi(numberString)
			if err != nil {
				return -1
			}

			result += convert(value, c)
			number.Reset()
		}
	}

	if result == 0 {
		return -1
	}
	return result
}

// convert transforms a value and a unit character into milliseconds.
// Supported units: y (year), M (month), d (day), h (hour), m (minute), s (second).
func convert(value int, unit rune) time.Duration {
	var multiplier time.Duration
	switch unit {
	case 'M':
		multiplier = 30 * 24 * time.Hour / time.Millisecond
	case 'd':
		multiplier = 24 * time.Hour / time.Millisecond
	case 'h':
		multiplier = time.Hour / time.Millisecond
	case 'm':
		multiplier = time.Minute / time.Millisecond
	case 's':
		multiplier = time.Second / time.Millisecond
	case 'y':
		multiplier = 365 * 24 * time.Hour / time.Millisecond
	default:
		return -1
	}

	if value <= 0 {
		return -1
	}

	return time.Duration(value) * multiplier
}

func NiceState(b bool) string {
	if b {
		return BooleanTrueAsState.Build()
	} else {
		return BooleanFalseAsState.Build()
	}
}

func EmptyBoardLine(id int) string {
	return Colour(colors[id])
}
