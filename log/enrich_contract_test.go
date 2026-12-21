package log

import (
	"reflect"
	"testing"
)

type adapterCall struct {
	method string
	format string
	args   []any
}

// Record terminal methods instead of exiting or panicking so delegation can be
// verified without conflating adapter behavior with standard logger behavior.
type adapterRecorder struct{ calls []adapterCall }

func (recorder *adapterRecorder) Print(args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Print", "", append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Printf(format string, args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Printf", format, append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Println(args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Println", "", append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Panic(args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Panic", "", append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Panicf(format string, args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Panicf", format, append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Panicln(args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Panicln", "", append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Fatal(args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Fatal", "", append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Fatalf(format string, args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Fatalf", format, append([]any(nil), args...)})
}

func (recorder *adapterRecorder) Fatalln(args ...any) {
	recorder.calls = append(recorder.calls, adapterCall{"Fatalln", "", append([]any(nil), args...)})
}

func TestEnrichLoggerDelegationContract(t *testing.T) {
	marker := &struct{ value int }{42}
	argumentSets := []struct {
		name string
		args []any
	}{
		{"empty", nil},
		{"mixed", []any{"literal %s", marker, nil, 17}},
	}
	const format = "literal=%% value=%v"
	methods := []struct {
		name       string
		wantMethod string
		wantFormat string
		call       func(LevelLogger, []any)
	}{
		{"Trace", "Print", "", func(logger LevelLogger, args []any) { logger.Trace(args...) }},
		{"Tracef", "Printf", format, func(logger LevelLogger, args []any) { logger.Tracef(format, args...) }},
		{"Traceln", "Println", "", func(logger LevelLogger, args []any) { logger.Traceln(args...) }},
		{"Debug", "Print", "", func(logger LevelLogger, args []any) { logger.Debug(args...) }},
		{"Debugf", "Printf", format, func(logger LevelLogger, args []any) { logger.Debugf(format, args...) }},
		{"Debugln", "Println", "", func(logger LevelLogger, args []any) { logger.Debugln(args...) }},
		{"Info", "Print", "", func(logger LevelLogger, args []any) { logger.Info(args...) }},
		{"Infof", "Printf", format, func(logger LevelLogger, args []any) { logger.Infof(format, args...) }},
		{"Infoln", "Println", "", func(logger LevelLogger, args []any) { logger.Infoln(args...) }},
		{"Notice", "Print", "", func(logger LevelLogger, args []any) { logger.Notice(args...) }},
		{"Noticef", "Printf", format, func(logger LevelLogger, args []any) { logger.Noticef(format, args...) }},
		{"Noticeln", "Println", "", func(logger LevelLogger, args []any) { logger.Noticeln(args...) }},
		{"Warn", "Print", "", func(logger LevelLogger, args []any) { logger.Warn(args...) }},
		{"Warnf", "Printf", format, func(logger LevelLogger, args []any) { logger.Warnf(format, args...) }},
		{"Warnln", "Println", "", func(logger LevelLogger, args []any) { logger.Warnln(args...) }},
		{"Error", "Print", "", func(logger LevelLogger, args []any) { logger.Error(args...) }},
		{"Errorf", "Printf", format, func(logger LevelLogger, args []any) { logger.Errorf(format, args...) }},
		{"Errorln", "Println", "", func(logger LevelLogger, args []any) { logger.Errorln(args...) }},
		{"Print", "Print", "", func(logger LevelLogger, args []any) { logger.Print(args...) }},
		{"Printf", "Printf", format, func(logger LevelLogger, args []any) { logger.Printf(format, args...) }},
		{"Println", "Println", "", func(logger LevelLogger, args []any) { logger.Println(args...) }},
		{"Panic", "Panic", "", func(logger LevelLogger, args []any) { logger.Panic(args...) }},
		{"Panicf", "Panicf", format, func(logger LevelLogger, args []any) { logger.Panicf(format, args...) }},
		{"Panicln", "Panicln", "", func(logger LevelLogger, args []any) { logger.Panicln(args...) }},
		{"Fatal", "Fatal", "", func(logger LevelLogger, args []any) { logger.Fatal(args...) }},
		{"Fatalf", "Fatalf", format, func(logger LevelLogger, args []any) { logger.Fatalf(format, args...) }},
		{"Fatalln", "Fatalln", "", func(logger LevelLogger, args []any) { logger.Fatalln(args...) }},
	}
	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			for _, arguments := range argumentSets {
				t.Run(arguments.name, func(t *testing.T) {
					recorder := &adapterRecorder{}
					enriched := EnrichLogger(recorder)
					method.call(enriched, arguments.args)
					want := []adapterCall{{method.wantMethod, method.wantFormat, arguments.args}}
					if !reflect.DeepEqual(recorder.calls, want) {
						t.Fatalf("calls = %#v, want %#v", recorder.calls, want)
					}
					// DeepEqual checks values; this additionally checks pointer identity.
					if len(arguments.args) > 0 && recorder.calls[0].args[1] != marker {
						t.Fatal("adapter did not preserve argument identity")
					}
				})
			}
		})
	}
}
