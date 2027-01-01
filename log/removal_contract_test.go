package log_test

import (
	"bytes"
	"log"
	"testing"

	mux "github.com/taigrr/log-mux/v2/log"
)

func TestRemoveSubLoggerDuplicateRegistrations(t *testing.T) {
	var output bytes.Buffer
	first := mux.EnrichLogger(log.New(&output, "first:", 0))
	middle := mux.EnrichLogger(log.New(&output, "middle:", 0))
	last := mux.EnrichLogger(log.New(&output, "last:", 0))
	logger := mux.Default()
	for _, backend := range []mux.LevelLogger{first, middle, first, last} {
		logger.AddSubLogger(backend)
	}
	for _, step := range []struct {
		wantRemoved bool
		wantLen     int
		wantOutput  string
	}{
		{true, 3, "middle:message\nfirst:message\nlast:message\n"},
		{true, 2, "middle:message\nlast:message\n"},
		{false, 2, "middle:message\nlast:message\n"},
	} {
		if removed := logger.RemoveSubLogger(first); removed != step.wantRemoved {
			t.Fatalf("RemoveSubLogger = %v, want %v", removed, step.wantRemoved)
		}
		if count := logger.Len(); count != step.wantLen {
			t.Fatalf("Len = %d, want %d", count, step.wantLen)
		}
		output.Reset()
		logger.Info("message")
		if got := output.String(); got != step.wantOutput {
			t.Fatalf("output = %q, want %q", got, step.wantOutput)
		}
	}
}

func TestRemoveSubLoggerPreservesDistinctBackendIdentity(t *testing.T) {
	var output bytes.Buffer
	// Identically configured loggers still represent distinct registrations.
	first := mux.EnrichLogger(log.New(&output, "", 0))
	second := mux.EnrichLogger(log.New(&output, "", 0))
	logger := mux.Default()
	logger.AddSubLogger(first)
	if logger.RemoveSubLogger(second) {
		t.Fatal("removed a different backend with identical configuration")
	}
	logger.Info("retained")
	if got := output.String(); got != "retained\n" {
		t.Fatalf("output after missing removal = %q", got)
	}
	if !logger.RemoveSubLogger(first) || logger.Len() != 0 {
		t.Fatal("could not remove the registered backend")
	}
	output.Reset()
	logger.Info("discarded")
	if got := output.String(); got != "" {
		t.Fatalf("removed backend received output: %q", got)
	}
	// The emptied logger remains usable.
	logger.AddSubLogger(second)
	logger.Info("replacement")
	if got := output.String(); got != "replacement\n" {
		t.Fatalf("output after adding replacement = %q", got)
	}
}

func TestRemoveSubLoggerDistinguishesNilAndTypedNil(t *testing.T) {
	var logger mux.Logger
	var typedNil *mux.Logger
	logger.AddSubLogger(nil)
	logger.AddSubLogger(typedNil)
	logger.AddSubLogger(nil)
	for index, target := range []mux.LevelLogger{nil, nil, nil, typedNil, typedNil} {
		wantRemoved := index == 0 || index == 1 || index == 3
		if got := logger.RemoveSubLogger(target); got != wantRemoved {
			t.Fatalf("removal %d = %v, want %v", index, got, wantRemoved)
		}
		wantLen := []int{2, 1, 1, 0, 0}[index]
		if got := logger.Len(); got != wantLen {
			t.Fatalf("length after removal %d = %d, want %d", index, got, wantLen)
		}
	}
}
