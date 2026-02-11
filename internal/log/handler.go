package log

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
)

const (
	bgRed      = "\033[41m"
	bgYellow   = "\033[43m"
	bgGreen    = "\033[42m"
	bgBlue     = "\033[44m"
	fgWhite    = "\033[97m"
	fgBlack    = "\033[30m"
	bold       = "\033[1m"
	colorReset = "\033[0m"
)

type levelStyle struct {
	bg string
	fg string
}

var levelStyles = map[slog.Level]levelStyle{
	slog.LevelError: {bg: bgRed, fg: bold + fgWhite},
	slog.LevelWarn:  {bg: bgYellow, fg: bold + fgBlack},
	slog.LevelInfo:  {bg: bgBlue, fg: bold + fgWhite},
	slog.LevelDebug: {bg: bgGreen, fg: bold + fgWhite},
}

var levelNames = map[slog.Level]string{
	slog.LevelError: "ERROR",
	slog.LevelWarn:  "WARN",
	slog.LevelInfo:  "INFO",
	slog.LevelDebug: "DEBUG",
}

type ColoredHandler struct {
	opts slog.HandlerOptions
	mu   *sync.Mutex
	w    io.Writer
}

func NewColoredHandler(w io.Writer, opts *slog.HandlerOptions) *ColoredHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}

	return &ColoredHandler{
		opts: *opts,
		mu:   &sync.Mutex{},
		w:    w,
	}
}

func (h *ColoredHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

func (h *ColoredHandler) Handle(ctx context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	style := levelStyles[r.Level]
	levelName := levelNames[r.Level]

	var attrs []string
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, fmt.Sprintf("%s=%v", a.Key, a.Value.Any()))
		return true
	})

	var msg string
	if len(attrs) > 0 {
		msg = fmt.Sprintf("%s: %s", r.Message, strings.Join(attrs, ", "))
	} else {
		msg = r.Message
	}

	fmt.Fprintf(h.w, "%s%s %5s %s%s %s\n", style.bg, style.fg, levelName, colorReset, "", msg)
	return nil
}

func (h *ColoredHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *ColoredHandler) WithGroup(name string) slog.Handler {
	return h
}
