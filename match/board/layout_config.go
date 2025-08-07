package board

import (
	"os"

	"gopkg.in/yaml.v3"
)

type LayoutConfig struct {
	// Title is the title of the board.
	Title    string   `yaml:"title"`
	Waiting  []string `yaml:"waiting"`  // Lines to be displayed when waiting for players to join
	Practice []string `yaml:"practice"` // Lines to be displayed in practice mode

	Scattering []string `yaml:"scattering"` // Lines to be displayed during scattering
	Started    []string `yaml:"started"`
}

func Read() LayoutConfig {
	if _, err := os.Stat("assets/board.yml"); os.IsNotExist(err) {
		panic("board: 'assets/board.yml' does not exist, please create it with the required fields")
	}

	payload, err := os.ReadFile("assets/board.yml")
	if err != nil {
		panic("board: read 'assets/board.yml': " + err.Error())
	}

	var c LayoutConfig
	if err := yaml.Unmarshal(payload, &c); err != nil {
		panic("board: unmarshal 'assets/board.yml': " + err.Error())
	}

	if c.Title == "" {
		panic("board: Title is required in 'assets/board.yml'")
	}

	if len(c.Waiting) == 0 {
		panic("board: Waiting lines are required in board.yml")
	}

	if len(c.Practice) == 0 {
		panic("board: Practice lines are required in board.yml")
	}

	return c
}
