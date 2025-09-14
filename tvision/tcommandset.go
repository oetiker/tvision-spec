package tvision

// TCommandSet represents a set of commands that a view can handle
type TCommandSet struct {
	commands map[uint16]bool
}

// NewTCommandSet creates a new empty command set
func NewTCommandSet() *TCommandSet {
	return &TCommandSet{
		commands: make(map[uint16]bool),
	}
}

// Has checks if a command is in the set
func (cs *TCommandSet) Has(cmd uint16) bool {
	return cs.commands[cmd]
}

// Include adds commands to the set
func (cs *TCommandSet) Include(cmds ...uint16) {
	for _, cmd := range cmds {
		cs.commands[cmd] = true
	}
}

// Exclude removes commands from the set
func (cs *TCommandSet) Exclude(cmds ...uint16) {
	for _, cmd := range cmds {
		delete(cs.commands, cmd)
	}
}

// Clear removes all commands from the set
func (cs *TCommandSet) Clear() {
	cs.commands = make(map[uint16]bool)
}

// Empty returns true if the set has no commands
func (cs *TCommandSet) Empty() bool {
	return len(cs.commands) == 0
}

// Union returns a new command set that is the union of this and other
func (cs *TCommandSet) Union(other *TCommandSet) *TCommandSet {
	result := NewTCommandSet()
	
	for cmd := range cs.commands {
		result.commands[cmd] = true
	}
	
	if other != nil {
		for cmd := range other.commands {
			result.commands[cmd] = true
		}
	}
	
	return result
}

// Intersect returns a new command set that is the intersection of this and other
func (cs *TCommandSet) Intersect(other *TCommandSet) *TCommandSet {
	result := NewTCommandSet()
	
	if other != nil {
		for cmd := range cs.commands {
			if other.commands[cmd] {
				result.commands[cmd] = true
			}
		}
	}
	
	return result
}

// Copy creates a copy of this command set
func (cs *TCommandSet) Copy() *TCommandSet {
	result := NewTCommandSet()
	
	for cmd := range cs.commands {
		result.commands[cmd] = true
	}
	
	return result
}

// Note: For enabling/disabling commands globally, use the
// EnableCommand and DisableCommand functions in tmenubar.go
// Those functions manage a global disabled commands map that
// is checked when determining command availability.

// Command set related commands
