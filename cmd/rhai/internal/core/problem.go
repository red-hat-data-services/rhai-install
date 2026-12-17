package core

// Problem describes a blocker that both the CLI and the TUI can act on.
type Problem struct {
	Reason     string   `json:"reason"`
	Message    string   `json:"message"`
	NextAction string   `json:"nextAction"`
	Choices    []string `json:"choices,omitempty"`
	Dependency string   `json:"dependency,omitempty"`
	Bundles    []string `json:"affectedBundles,omitempty"`
}

func (p *Problem) Error() string { return p.Message }

func Block(reason, message, next string) *Problem {
	return &Problem{Reason: reason, Message: message, NextAction: next}
}
