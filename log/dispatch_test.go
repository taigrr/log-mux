package log

import (
	"reflect"
	"testing"
)

type dispatchCall struct {
	backend string
	method  string
	format  string
	args    []any
}

// Fatal and Panic deliberately record rather than terminate, allowing every
// LevelLogger method to be checked independently of standard logger behavior.
type dispatchRecorder struct {
	backend string
	calls   *[]dispatchCall
}

func (recorder *dispatchRecorder) record(method, format string, args []any) {
	*recorder.calls = append(*recorder.calls, dispatchCall{recorder.backend, method, format, args})
}

func (recorder *dispatchRecorder) Trace(args ...any) {
	recorder.record("Trace", "", args)
}

func (recorder *dispatchRecorder) Tracef(format string, args ...any) {
	recorder.record("Tracef", format, args)
}

func (recorder *dispatchRecorder) Traceln(args ...any) {
	recorder.record("Traceln", "", args)
}

func (recorder *dispatchRecorder) Debug(args ...any) {
	recorder.record("Debug", "", args)
}

func (recorder *dispatchRecorder) Debugf(format string, args ...any) {
	recorder.record("Debugf", format, args)
}

func (recorder *dispatchRecorder) Debugln(args ...any) {
	recorder.record("Debugln", "", args)
}

func (recorder *dispatchRecorder) Info(args ...any) {
	recorder.record("Info", "", args)
}

func (recorder *dispatchRecorder) Infof(format string, args ...any) {
	recorder.record("Infof", format, args)
}

func (recorder *dispatchRecorder) Infoln(args ...any) {
	recorder.record("Infoln", "", args)
}

func (recorder *dispatchRecorder) Notice(args ...any) {
	recorder.record("Notice", "", args)
}

func (recorder *dispatchRecorder) Noticef(format string, args ...any) {
	recorder.record("Noticef", format, args)
}

func (recorder *dispatchRecorder) Noticeln(args ...any) {
	recorder.record("Noticeln", "", args)
}

func (recorder *dispatchRecorder) Warn(args ...any) {
	recorder.record("Warn", "", args)
}

func (recorder *dispatchRecorder) Warnf(format string, args ...any) {
	recorder.record("Warnf", format, args)
}

func (recorder *dispatchRecorder) Warnln(args ...any) {
	recorder.record("Warnln", "", args)
}

func (recorder *dispatchRecorder) Error(args ...any) {
	recorder.record("Error", "", args)
}

func (recorder *dispatchRecorder) Errorf(format string, args ...any) {
	recorder.record("Errorf", format, args)
}

func (recorder *dispatchRecorder) Errorln(args ...any) {
	recorder.record("Errorln", "", args)
}

func (recorder *dispatchRecorder) Panic(args ...any) {
	recorder.record("Panic", "", args)
}

func (recorder *dispatchRecorder) Panicf(format string, args ...any) {
	recorder.record("Panicf", format, args)
}

func (recorder *dispatchRecorder) Panicln(args ...any) {
	recorder.record("Panicln", "", args)
}

func (recorder *dispatchRecorder) Fatal(args ...any) {
	recorder.record("Fatal", "", args)
}

func (recorder *dispatchRecorder) Fatalf(format string, args ...any) {
	recorder.record("Fatalf", format, args)
}

func (recorder *dispatchRecorder) Fatalln(args ...any) {
	recorder.record("Fatalln", "", args)
}

func (recorder *dispatchRecorder) Print(args ...any) {
	recorder.record("Print", "", args)
}

func (recorder *dispatchRecorder) Printf(format string, args ...any) {
	recorder.record("Printf", format, args)
}

func (recorder *dispatchRecorder) Println(args ...any) {
	recorder.record("Println", "", args)
}

func TestLevelDispatchPreservesMethodAndArguments(t *testing.T) {
	marker := &struct{ value int }{42}
	args := []any{"literal %s", marker, nil, 17}
	const format = "payload=%s marker=%p nil=%v number=%d"
	methods := []struct {
		name   string
		format string
		call   func(*Logger)
	}{
		{"Trace", "", func(logger *Logger) { logger.Trace(args...) }},
		{"Tracef", format, func(logger *Logger) { logger.Tracef(format, args...) }},
		{"Traceln", "", func(logger *Logger) { logger.Traceln(args...) }},
		{"Debug", "", func(logger *Logger) { logger.Debug(args...) }},
		{"Debugf", format, func(logger *Logger) { logger.Debugf(format, args...) }},
		{"Debugln", "", func(logger *Logger) { logger.Debugln(args...) }},
		{"Info", "", func(logger *Logger) { logger.Info(args...) }},
		{"Infof", format, func(logger *Logger) { logger.Infof(format, args...) }},
		{"Infoln", "", func(logger *Logger) { logger.Infoln(args...) }},
		{"Notice", "", func(logger *Logger) { logger.Notice(args...) }},
		{"Noticef", format, func(logger *Logger) { logger.Noticef(format, args...) }},
		{"Noticeln", "", func(logger *Logger) { logger.Noticeln(args...) }},
		{"Warn", "", func(logger *Logger) { logger.Warn(args...) }},
		{"Warnf", format, func(logger *Logger) { logger.Warnf(format, args...) }},
		{"Warnln", "", func(logger *Logger) { logger.Warnln(args...) }},
		{"Error", "", func(logger *Logger) { logger.Error(args...) }},
		{"Errorf", format, func(logger *Logger) { logger.Errorf(format, args...) }},
		{"Errorln", "", func(logger *Logger) { logger.Errorln(args...) }},
		{"Panic", "", func(logger *Logger) { logger.Panic(args...) }},
		{"Panicf", format, func(logger *Logger) { logger.Panicf(format, args...) }},
		{"Panicln", "", func(logger *Logger) { logger.Panicln(args...) }},
		{"Fatal", "", func(logger *Logger) { logger.Fatal(args...) }},
		{"Fatalf", format, func(logger *Logger) { logger.Fatalf(format, args...) }},
		{"Fatalln", "", func(logger *Logger) { logger.Fatalln(args...) }},
		{"Print", "", func(logger *Logger) { logger.Print(args...) }},
		{"Printf", format, func(logger *Logger) { logger.Printf(format, args...) }},
		{"Println", "", func(logger *Logger) { logger.Println(args...) }},
	}
	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			var calls []dispatchCall
			first := &dispatchRecorder{backend: "first", calls: &calls}
			second := &dispatchRecorder{backend: "second", calls: &calls}
			logger := Default()
			logger.AddSubLogger(first)
			logger.AddSubLogger(second)
			logger.AddSubLogger(first)
			method.call(logger)
			expected := []dispatchCall{
				{"first", method.name, method.format, args},
				{"second", method.name, method.format, args},
				{"first", method.name, method.format, args},
			}
			if !reflect.DeepEqual(calls, expected) {
				t.Fatalf("dispatch = %#v, want %#v", calls, expected)
			}
			// Removing one duplicate must leave the other in its original order.
			if !logger.RemoveSubLogger(first) {
				t.Fatal("registered backend not removed")
			}
			calls = nil
			method.call(logger)
			if !reflect.DeepEqual(calls, expected[1:]) {
				t.Fatalf("dispatch after removal = %#v, want %#v", calls, expected[1:])
			}
		})
	}
}
