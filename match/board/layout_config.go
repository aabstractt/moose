package board

import (
	"gopkg.in/yaml.v3"
	"os"
)

type LayoutConfig struct {
	// Title is the title of the board.
	Title    string   `yaml:"title"`
	Waiting  []string `yaml:"waiting"`  // Lines to be displayed when waiting for players to join
	Practice []string `yaml:"practice"` // Lines to be displayed in practice mode
}

func Read() LayoutConfig {
	var c LayoutConfig
	if _, err := os.Stat("board.yml"); os.IsNotExist(err) {
		panic("board: board.yml does not exist, please create it with the required fields")
	}

	data, err := os.ReadFile("board.yml")
	if err != nil {
		panic("board: read board.yml: " + err.Error())
	}

	if err := yaml.Unmarshal(data, &c); err != nil {
		panic("board: unmarshal board.yml: " + err.Error())
	}

	if c.Title == "" {
		panic("board: Title is required in board.yml")
	}

	if len(c.Waiting) == 0 {
		panic("board: Waiting lines are required in board.yml")
	}

	if len(c.Practice) == 0 {
		panic("board: Practice lines are required in board.yml")
	}

	return c
}
