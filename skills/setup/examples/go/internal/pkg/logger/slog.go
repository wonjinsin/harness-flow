package logger

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const modulePath = "example.com/architecture-handbook/" // go.mod's module path; a stack keeps only its frames

// keyOrder is every record's key order; other details follow in call order.
var keyOrder = []string{"time", "level", "transaction_id", "method", "route", "status", "response_code",
	"duration_ms", "message", "caller", "error", "stack"}

var (
	receiverMarks = strings.NewReplacer("(*", "", ")", "")
	funcLiteral   = regexp.MustCompile(`\.func\d`) // Go names function literals F.func1, F.func1.2
	discard       = slog.New(slog.NewTextHandler(io.Discard, nil))
	errRejected   = errors.New("log record has a repeated, overriding, nested or non-scalar detail")
)

type loggerKey struct{}

// Handler writes each record as one JSON line of top-level scalars in keyOrder, at debug or above.
type Handler struct {
	mu      *sync.Mutex
	out     io.Writer
	attrs   []slog.Attr
	grouped bool
}

func NewHandler(out io.Writer) *Handler {
	return &Handler{mu: new(sync.Mutex), out: out}
}

func (h *Handler) Enabled(_ context.Context, level slog.Level) bool { return level >= slog.LevelDebug }

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append(slices.Clip(h.attrs), attrs...)
	return &clone
}

// WithGroup returns a handler that rejects every record, since details are never nested.
func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.grouped = true
	return &clone
}

// Handle writes r as one line or, for a detail that is repeated, overrides a key, is nested or is
// not a scalar, writes nothing and returns an error, which slog.Logger drops.
func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	frame, _ := runtime.CallersFrames([]uintptr{r.PC}).Next() // the real logging call
	fields := map[string]any{
		"time":    r.Time.In(location).Format("2006-01-02T15:04:05.000Z07:00"),
		"level":   strings.ToLower(r.Level.String()),
		"message": r.Message,
		"caller":  frameName(frame.Function, frame.File, frame.Line),
	}
	keys := slices.Clip(keyOrder)
	valid := !h.grouped
	add := func(a slog.Attr) bool {
		value, ok := scalar(a.Value.Resolve())
		if _, seen := fields[a.Key]; seen || !ok {
			valid = false
			return false
		}
		fields[a.Key] = value
		if !slices.Contains(keyOrder, a.Key) {
			keys = append(keys, a.Key)
		}
		return true
	}
	for _, a := range h.attrs {
		add(a)
	}
	r.Attrs(add)
	if !valid {
		return errRejected
	}
	line := []byte{'{'}
	for _, key := range keys {
		value, ok := fields[key]
		if !ok {
			continue
		}
		data, err := json.Marshal(value)
		if err != nil { // NaN or an infinity
			return err
		}
		name, _ := json.Marshal(key)
		if len(line) > 1 {
			line = append(line, ',')
		}
		line = append(append(append(line, name...), ':'), data...)
	}
	line = append(line, '}', '\n')
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := h.out.Write(line)
	return err
}

// scalar returns v as a JSON scalar; an error becomes its Error() text.
func scalar(v slog.Value) (any, bool) {
	switch v.Kind() {
	case slog.KindString, slog.KindInt64, slog.KindUint64, slog.KindFloat64, slog.KindBool:
		return v.Any(), true
	case slog.KindAny:
		if err, ok := v.Any().(error); ok {
			return err.Error(), true
		}
	}
	return nil, false
}

// frameName gives "user.go:40 UserService.CreateUser", with no directory or package. A function
// literal takes the name of the function declaring it, even when that function is inlined.
func frameName(function, file string, line int) string {
	name := strings.ReplaceAll(function[strings.LastIndexByte(function, '/')+1:], "[...]", "")
	name = name[strings.IndexByte(name, '.')+1:]
	if loc := funcLiteral.FindStringIndex(name); loc != nil {
		parts := strings.Split(name[:loc[0]], ".")
		name = parts[len(parts)-1]
		if len(parts) > 1 && strings.HasPrefix(parts[len(parts)-2], "(") {
			name = parts[len(parts)-2] + "." + name
		}
	}
	return filepath.Base(file) + ":" + strconv.Itoa(line) + " " + receiverMarks.Replace(name)
}

// Stack returns this module's frames, one per line, from where err was made, or "" if it has none.
func Stack(err error) string {
	var traced interface{ Stack() []uintptr }
	if !errors.As(err, &traced) {
		return ""
	}
	frames := runtime.CallersFrames(traced.Stack())
	var lines []string
	for {
		frame, more := frames.Next()
		if strings.HasPrefix(frame.Function, modulePath) {
			lines = append(lines, frameName(frame.Function, frame.File, frame.Line))
		}
		if !more {
			break
		}
	}
	return strings.Join(lines, "\n")
}

func WithLogger(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, log)
}

// FromContext returns the logger WithLogger stored in ctx, or one that writes nothing.
func FromContext(ctx context.Context) *slog.Logger {
	if log, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return log
	}
	return discard
}
