package optionb

// the type of flag: "--flag", "-f", "--"
type flagKind uint8

const (
	longFlag flagKind = iota
	shortFlag
	terminalFlag
	notFlag
)

// a single bitmask flag, with short and long representation
type BoolFlag struct {
	Short rune
	Long  string
	Value uint
}

// a flag that's followed by a string value
type StringFlag struct {
	Short rune
	Long  string
	Value string
}

func kind(flag string) flagKind {
	// guarantee flag starts with "-" and is 2+ runes
	if len(flag) < 2 || flag[0] != '-' {
		return notFlag
	}
	// only one "-", must be short
	if flag[1] != '-' {
		return shortFlag
	}
	// starts with "--" and has nothing else
	if len(flag) == 2 {
		return terminalFlag
	}
	// starts with "--", plus more
	return longFlag
}
