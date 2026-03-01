package log

import (
	stdlog "log"
)

// Helper provides a small subset compatible with the original legacy log.Helper API.
type Helper struct{}

func NewHelper(_ any) *Helper {
	return &Helper{}
}

func (h *Helper) Debugf(format string, args ...any) { Debugf(format, args...) }
func (h *Helper) Infof(format string, args ...any)  { Infof(format, args...) }
func (h *Helper) Warnf(format string, args ...any)  { Warnf(format, args...) }
func (h *Helper) Errorf(format string, args ...any) { Errorf(format, args...) }

func Debugf(format string, args ...any) {
	stdlog.Printf("[DEBUG] "+format, args...)
}

func Infof(format string, args ...any) {
	stdlog.Printf("[INFO] "+format, args...)
}

func Warnf(format string, args ...any) {
	stdlog.Printf("[WARN] "+format, args...)
}

func Errorf(format string, args ...any) {
	stdlog.Printf("[ERROR] "+format, args...)
}

func Warn(args ...any) {
	out := append([]any{"[WARN]"}, args...)
	stdlog.Println(out...)
}
