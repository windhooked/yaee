package enigma

import (
	"fmt"
	"io"
)

// Trace receives one line for every step of the signal path. It is off (nil) by
// default. Set it before using a machine, for example to os.Stdout.
var Trace io.Writer

func tracef(format string, a ...interface{}) {
	if Trace != nil {
		fmt.Fprintf(Trace, format, a...)
	}
}
