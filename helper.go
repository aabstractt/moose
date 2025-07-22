package moose

import (
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
)

var (
	practicePrefix = "&r&l&6Practice &r&f"
	prefix         = "&r&l&6Moose &r&f"
	SpawnWorld     *world.World
	PracticeWorld  *world.World
	MatchWorld     *world.World
)

func InitWorld(name string) *world.World {
}

func GoldenHead() item.Stack {
	return item.NewStack(item.GoldenApple{}, 1).
		WithCustomName("&r&g&lGolden Head").
		WithValue("Head", true)
}

func PracticePrefix() string {
	return practicePrefix
}

func Prefix() string {
	return prefix
}
