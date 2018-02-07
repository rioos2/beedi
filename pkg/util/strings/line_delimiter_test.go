// Copyright (c) 2018 Rio Advancement Inc.

package strings

import (
	"fmt"
	"os"
)

func Example_trailingNewline() {
	ld := NewLineDelimiter(os.Stdout, "|")
	defer ld.Flush()
	fmt.Fprint(ld, "  Hello  \n  World  \n")
	// Output:
	// |  Hello  |
	// |  World  |
	// ||
}
func Example_noTrailingNewline() {
	ld := NewLineDelimiter(os.Stdout, "|")
	defer ld.Flush()
	fmt.Fprint(ld, "  Hello  \n  World  ")
	// Output:
	// |  Hello  |
	// |  World  |
}
