package log

import (
	"fmt"
	stdlog "log"
	"os"
	"sync"
)

// Level defines log verbosity.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

// Valuer is kept for compatibility with the previous logging facade.
type Valuer func() any

// Logger is a minimal structured logger interface.
type Logger interface {
	Log(level Level, keyvals ...any) error
}

type simpleLogger struct {
	base []any
	mu   *sync.Mutex
}

// Log implements the Log method.
func (l *simpleLogger) Log(level Level, keyvals ...any) error {
	all := append([]any{}, l.base...)
	all = append(all, keyvals...)

	msg := ""
	fields := make([]any, 0, len(all))
	for i := 0; i < len(all); i += 2 {
		k := fmt.Sprint(all[i])
		v := ""
		if i+1 < len(all) {
			v = fmt.Sprint(resolveValuer(all[i+1]))
		}
		if k == "msg" {
			msg = v
			continue
		}
		fields = append(fields, fmt.Sprintf("%s=%s", k, v))
	}

	line := fmt.Sprintf("[%s] %s", level.String(), msg)
	if len(fields) > 0 {
		line = fmt.Sprintf("%s %s", line, fmt.Sprint(fields...))
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	stdlog.Print(line)
	if level == LevelFatal {
		os.Exit(1)
	}
	return nil
}

func resolveValuer(v any) any {
	if fn, ok := v.(Valuer); ok && fn != nil {
		return fn()
	}
	return v
}

// String implements the String method.
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Helper provides convenient leveled logging helpers.
type Helper struct {
	logger Logger
}

var (
	DefaultLogger Logger = &simpleLogger{mu: &sync.Mutex{}}
)

// NewHelper creates a new instance.
func NewHelper(logger Logger) *Helper {
	if logger == nil {
		logger = DefaultLogger
	}
	return &Helper{logger: logger}
}

// With provides functionality for With.
func With(logger Logger, keyvals ...any) Logger {
	if logger == nil {
		logger = DefaultLogger
	}
	sl, ok := logger.(*simpleLogger)
	if !ok {
		// Fallback wrapper for non-native logger implementations.
		// Log implements the Log method.

		// String implements the String method.

		// NewHelper creates a new instance.

		// With provides functionality for With.

		return &withLogger{Logger: logger, base: append([]any{}, keyvals...)}
	}
	base := append([]any{}, sl.base...)
	base = append(base, keyvals...)
	return &simpleLogger{base: base, mu: sl.mu}
}

type withLogger struct {
	Logger
	base []any
}

// Log implements the Log method.
func (l *withLogger) Log(level Level, keyvals ...any) error {
	all := append([]any{}, l.base...)
	all = append(all, keyvals...)
	return l.Logger.Log(level, all...)
}

func (h *Helper) log(level Level, msg string) {
	_ = h.logger.Log(level, "msg", msg)
}

func (h *Helper) logf(level Level, format string, a ...any) {
	_ = h.logger.Log(level, "msg", fmt.Sprintf(format, a...))
}

// Debug implements the Debug method.
func (h *Helper) Debug(a ...any) { h.log(LevelDebug, fmt.Sprint(a...)) } // Debugf implements the Debugf method.
// Debugf implements the Debugf method.
func (h *Helper) Debugf(format string, a ...any) {
	h.logf(LevelDebug, format, a...)
} // Info implements the Info method.
// Info implements the Info method.
func (h *Helper) Info(a ...any) { h.log(LevelInfo, fmt.Sprint(a...)) } // Infof implements the Infof method.
// Infof implements the Infof method.
func (h *Helper) Infof(format string, a ...any) {
	h.logf(LevelInfo, format, a...)
} // Warn implements the Warn method.
// Warn implements the Warn method.
func (h *Helper) Warn(a ...any) { h.log(LevelWarn, fmt.Sprint(a...)) } // Warnf implements the Warnf method.
// Warnf implements the Warnf method.
func (h *Helper) Warnf(format string, a ...any) {
	h.logf(LevelWarn, format, a...)
} // Error implements the Error method.
// Error implements the Error method.
func (h *Helper) Error(a ...any) { h.log(LevelError, fmt.Sprint(a...)) } // Errorf implements the Errorf method.
// Errorf implements the Errorf method.
func (h *Helper) Errorf(format string, a ...any) {
	h.logf(LevelError, format, a...)
} // Fatal implements the Fatal method.
// Fatal implements the Fatal method.
func (h *Helper) Fatal(a ...any) { h.log(LevelFatal, fmt.Sprint(a...)) } // Fatalf implements the Fatalf method.
// Fatalf implements the Fatalf method.
func (h *Helper) Fatalf(format string, a ...any) {
	h.logf(LevelFatal, format, a...)
}

// Debug provides functionality for Debug.
func Debug(a ...any) { NewHelper(DefaultLogger).Debug(a...) } // Debugf provides functionality for Debugf.
// Debugf provides functionality for Debugf.
func Debugf(format string, a ...any) {
	NewHelper(DefaultLogger).Debugf(format, a...)
} // Info provides functionality for Info.
// Info provides functionality for Info.
func Info(a ...any) { NewHelper(DefaultLogger).Info(a...) } // Infof provides functionality for Infof.
// Infof provides functionality for Infof.
func Infof(format string, a ...any) {
	NewHelper(DefaultLogger).Infof(format, a...)
} // Warn provides functionality for Warn.
// Warn provides functionality for Warn.
func Warn(a ...any) { NewHelper(DefaultLogger).Warn(a...) } // Warnf provides functionality for Warnf.
// Warnf provides functionality for Warnf.
func Warnf(format string, a ...any) {
	NewHelper(DefaultLogger).Warnf(format, a...)
} // Error provides functionality for Error.
// Error provides functionality for Error.
func Error(a ...any) { NewHelper(DefaultLogger).Error(a...) } // Errorf provides functionality for Errorf.
// Errorf provides functionality for Errorf.
func Errorf(format string, a ...any) {
	NewHelper(DefaultLogger).Errorf(format, a...)
} // Fatal provides functionality for Fatal.
// Fatal provides functionality for Fatal.
func Fatal(a ...any) { NewHelper(DefaultLogger).Fatal(a...) } // Fatalf provides functionality for Fatalf.
// Fatalf provides functionality for Fatalf.
func Fatalf(format string, a ...any) {
	NewHelper(DefaultLogger).Fatalf(format, a...)
}
