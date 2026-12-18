package optionb

import (
	"fmt"
)

// A bitmask and the valid flags.
type Group struct {
	Bools   []*BoolFlag
	Strings []*StringFlag
	bits    uint
}

func (g *Group) Has(value uint) bool {
	return value&g.bits == value
}

// Adds a bool flag to the mask.
func (g *Group) add(flag *BoolFlag) {
	g.bits |= flag.Value
}

// Sets the value of a string flag.
// Returns true on success, or false if there is no following argument for the string value
func (g *Group) set(flag *StringFlag, args []string) ([]string, error) {
	if len(args) == 0 {
		return args, fmt.Errorf("a value is required for '%s'", flag.Long)
	}
	flag.Value = args[0]
	return NextArg(args), nil
}
