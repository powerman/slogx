/*
Package slogtest checks in tests what the code logs:
the level, the message and the attrs of records,
not the text which a configured handler prints.

So tests don't depend on the configuration of logging
(the handler, its format, ReplaceAttr, middlewares):
test it once, by another test.
The only exception is [github.com/powerman/slogx.ErrorAttrs], which is always applied,
because attrs attached by [github.com/powerman/slogx.NewError] are part of what the code logs.

# Usage

[NewLog] returns a [Log] with no records yet.
Pass its [Log.Handler] to the code under test, e.g. in a context, then check the records:

	log := slogtest.NewLog(t)
	ctx, _ := slogx.NewContextHandler(t.Context(), log.Handler())
	… // The code under test logs to ctx.

	log = log.WantWarn("retry", "attempt", 2)
	log.WantInfo("event A") // Records of goroutines in any order:
	log.WantInfo("event B") // both are checked from the same position (after "retry").
	log.WantError("failed", "err", ErrNotFound, "req.id", 7).
	    NoRecords() // No records after "failed".

A Log is a position in the records.
A check looks at records after it and, if it passes, returns the position after the found record.
So a chain of checks verifies the order of records,
and a position kept in a variable lets you check several records in any order.

Records may be logged and checked by several goroutines at the same time.
A check looks only at records logged so far and doesn't wait for others,
so wait for goroutines of the code under test before checking their records.

# Choosing checks

Check only what the test is about, so it doesn't break on unrelated changes of logging:
  - Want* finds a matching record, skipping others. Use it by default.
  - Next* requires the next record to match.
    Use it when the order of records or the absence of other records between them matters.
  - No* checks that there are no more records, e.g. after the last expected one.
    They take no message or attrs: a check for the absence of a particular record
    would keep passing after the code changes the message or attrs of the record.
  - Has* and IsNext* report whether Want* or Next* would pass,
    e.g. to branch on which of possible outcomes happened.
  - [Log.SkippedRecords] and [Log.Filter] limit which records checks see:
    records between anchor records, or records with the same attr
    (e.g. one of concurrent requests).

A message and a string want of an attr value are regexps
which match a part of the text surrounded by whitespace,
so a check may name only its significant words.
Other wants check the type of the value too, e.g. an error is matched by [errors.Is].
See [Log] for details.

# Integration with github.com/powerman/check

If t given to [NewLog] has method True like [github.com/powerman/check.TB],
checks are reported by it, so Must, TODO and statistics of check work.
*/
package slogtest
