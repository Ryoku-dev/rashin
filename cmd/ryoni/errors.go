package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"ryoku/oni/wire"
)

// disabledSentence is recognized by the desktop service's plain-error classifier.
const disabledSentence = "Oni is disabled in Ryoni"

// exitCode ends the process with a status and no message: the program the
// verb ran, or the HTTP answer it relayed, already said what happened.
type exitCode int

func (e exitCode) Error() string { return "exit status " + strconv.Itoa(int(e)) }

// usageError is a command line ryoni cannot read.
type usageError struct {
	problem string
	usage   string
}

func (e *usageError) Error() string {
	if e.usage == "help" {
		return e.problem + " Run ryoni help to see every verb."
	}
	return e.problem + " Usage: ryoni " + e.usage
}

func usagef(usage, format string, args ...any) error {
	return &usageError{problem: fmt.Sprintf(format, args...), usage: usage}
}

// sentence is what a person reads after "ryoni:".
func sentence(err error) string {
	switch {
	case wire.CodeOf(err) == wire.CodeDisabled:
		return disabledSentence
	case errors.Is(err, context.Canceled):
		return "The request was cancelled."
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "Oni closed the connection before it answered."
	}
	if wire.CodeOf(err) == wire.CodeUnavailable {
		if s, ok := startFailure(err.Error()); ok {
			return s
		}
	}
	return err.Error()
}

// startFailure keeps transport details out of the command-line error.
func startFailure(msg string) (string, bool) {
	if !strings.HasPrefix(msg, "could not start Oni through its desktop service") {
		return "", false
	}
	if strings.Contains(msg, "no such file or directory") || strings.Contains(msg, "connection refused") {
		return "Oni could not be started: its desktop service is not running.", true
	}
	return "Oni could not be started: its desktop service did not answer.", true
}
