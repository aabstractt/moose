package scenario

import "github.com/aabstractt/peex"

type Handler interface {
	Priority() peex.Priority // Returns the priority of the scenario handler
	Enabled() bool  // Returns whether the scenario is val or not
	Toggle()
}
