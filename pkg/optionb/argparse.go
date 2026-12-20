package optionb

import "fmt"

// Parses a slice of arguments as options.
// Returns the remaining arguments after all options have been consumed.
// Errors if
func (g *Group) ParseArguments(args []string) ([]string, error) {
	// not necessarily an error if empty
	if len(args) == 0 {
		return args, nil
	}
	moreOpts := true
	for moreOpts {
		newArgs, err := g.parseFlag(args)
		if err != nil {
			return newArgs, err
		}
		// if no option was consumed, remains are positional
		if len(args) == len(newArgs) {
			moreOpts = false
		} else { // update args after checking change
			args = newArgs
		}
	}
	return args, nil
}

// Safely removes the first argument, returning an empty list if it's the last one.
func NextArg(args []string) []string {
	if len(args) <= 1 {
		return []string{}
	}
	return args[1:]
}

// Parses an argument as a flag.
// Returns the sliced argument list and an error, if any.
func (g *Group) parseFlag(args []string) ([]string, error) {
	if len(args) == 0 {
		return args, nil
	}
	switch kind(args[0]) {
	case shortFlag:
		args, err := g.parseShort(args[0][1:], NextArg(args))
		return args, err
	case longFlag:
		args, err := g.matchLong(args[0][2:], NextArg(args))
		return args, err
	case terminalFlag:
		return NextArg(args), nil
	}
	// NotFlag is not an error, means done parsing args
	return args, nil
}

// Loops through a set of short flags, such as -abc or -a, and adds them to the mask.
// If the last flag is a string flag, attempts to set the string value
// Returns the sliced argument list and an error, if any
func (g *Group) parseShort(chars string, args []string) ([]string, error) {
	var err error // predefined so args doesn't have to be re-scoped
	for i, char := range chars {
		// only maybe string on last char
		args, err = g.matchShort(char, args, i == len(chars)-1)
		if err != nil {
			return args, fmt.Errorf("unknown option: '%s'", string(char))
		}
	}

	return args, nil
}

// Matches the first flag by long string representation and adds it to the mask.
// Returns the value of the flag if added, or 0 if it was not a valid flag.
func (g *Group) matchLong(new string, args []string) ([]string, error) {
	var err error // predefined so args doesn't have to be re-scoped
	for _, flag := range g.Bools {
		if new == flag.Long {
			g.add(flag)
			return args, nil
		}
	}
	for _, flag := range g.Strings {
		if new == flag.Long {
			args, err = g.set(flag, args)
			if err != nil {
				return args, err
			}
			return args, nil
		}
	}
	return args, fmt.Errorf("unknown option: '%s'", new)
}

// Matches the first flag by short rune representation and adds it to the mask.
// Returns true if matched, otherwise false.
func (g *Group) matchShort(char rune, args []string, maybeString bool) ([]string, error) {
	var err error // predefined so args doesn't have to be re-scoped
	// check bool flags
	for _, flag := range g.Bools {
		if char == flag.Short {
			g.add(flag)
			return args, nil
		}
	}
	// check string flags
	for _, flag := range g.Strings {
		if char == flag.Short {
			// only read string if specified
			if maybeString {
				args, err = g.set(flag, args)
				if err != nil {
					return args, err
				}
			}
			// succeed regardless of string read
			return args, nil
		}
	}
	return args, fmt.Errorf("unknown option: %s", string(char))
}
