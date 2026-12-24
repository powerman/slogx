package slogtest

import (
	"fmt"
	"log/slog"
)

// entry is a record as checks see it.
// Everything is computed when the record is logged, even Line, which is needed only by messages:
// the code under test may change a logged value later, maybe in another goroutine.
type entry struct {
	Num   int // Number of the record in the order of logging, from 1.
	Level slog.Level
	Msg   string
	Attrs attrValues
	Line  string // As [Log.String] prints it, without the trailing "\n".
}

// Ref returns the number and the message of e, as messages of checks refer to it.
func (e entry) Ref() string {
	return fmt.Sprintf("record %d %q", e.Num, e.Msg)
}
