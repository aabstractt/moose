package scenario

type Handler interface {
	Enabled() bool // Returns whether the scenario is val or not
	Toggle()
}
