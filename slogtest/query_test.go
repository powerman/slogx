package slogtest_test

import (
	"testing"

	"github.com/powerman/check"
)

// The message is a regexp which matches a part of the message.
func TestLog_Want_msg(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("some message")
	log.Want("") // Any message.
	log.Want("some")
	log.Want("message")
	log.Want("^some message$")
	log.Want(`m\w+`)
	t.Len(f.Take(), 0)
	log.Want("me m")
	log.Want("mess")
	log.Want("^message")
	t.Len(f.Take(), 3)
}

// Want skips a record with the matching message but other attrs and finds a later one.
func TestLog_Want_skipMismatch(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("msg", "id", 1)
	logger.Warn("msg", "id", 2)
	logger.Info("msg", "id", 2)
	log.WantInfo("msg", "id", 2).NoRecords()
	t.Len(f.Take(), 0)
}
