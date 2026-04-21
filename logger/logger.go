package logger

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	colorReset  = "\x1b[0m"
	colorRed    = "\x1b[31m"
	colorYellow = "\x1b[33m"
	colorGreen  = "\x1b[32m"
	colorBlue   = "\x1b[34m"
)

// Logger is a compact, thread-safe terminal logger.
type Logger struct {
	out        io.Writer
	useColor   bool
	useEmoji   bool
	timeLayout string
	dateFormat DateFormat
	minLevel   Level
	mu         sync.Mutex
}

// Level controls log filtering priority.
type Level uint8

const (
	LevelOK Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// DateFormat provides compact preset date/timestamp formats.
type DateFormat uint8

const (
	DateFormatDefault DateFormat = iota
	DateFormatDDMMYYYY
	DateFormatDDMonYYYY
	DateFormatYYYYMonDD
	DateFormatYYYYMMDD
)

// Options controls logger behavior.
type Options struct {
	Out        io.Writer
	UseColor   bool
	UseEmoji   bool
	TimeLayout string
	DateFormat DateFormat
	MinLevel   Level
}

// New creates a Logger with sane defaults and no external dependencies.
func New(opts Options) *Logger {
	out := opts.Out
	if out == nil {
		out = io.Discard
	}

	layout := opts.TimeLayout
	if layout == "" {
		layout = time.RFC3339
	}

	return &Logger{
		out:        out,
		useColor:   opts.UseColor,
		useEmoji:   opts.UseEmoji,
		timeLayout: layout,
		dateFormat: opts.DateFormat,
		minLevel:   opts.MinLevel,
	}
}

// Log writes a single structured line and pretty-prints payloads when possible.
func (l *Logger) Log(status int, message string, data any) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	ts := l.formatTimestamp(time.Now())
	level := statusLevel(status)
	if level < l.minLevel {
		return nil
	}
	if l.useColor {
		ts = colorGreen + ts + colorReset
	}

	statusText := strconv.Itoa(status)

	if l.useColor {
		statusText = colorForStatus(status) + statusText + colorReset
	}

	emoji := ""
	if l.useEmoji {
		emoji = emojiForLevel(level)
	}
	messageText := joinEmojiMessage(emoji, message)

	if data == nil {
		return writeLineNoPayload(l.out, ts, statusText, messageText)
	}

	payload, err := formatPayload(data)
	if err != nil {
		return err
	}

	line := ts + " [" + statusText + "] " + messageText
	if payload != "" {
		line += "\n" + payload
	}
	line += "\n"

	_, wErr := io.WriteString(l.out, line)
	return wErr
}

func writeLineNoPayload(out io.Writer, ts, statusText, messageText string) error {
	line := ts + " [" + statusText + "] " + messageText + "\n"
	_, err := io.WriteString(out, line)
	return err
}

func joinEmojiMessage(emoji, message string) string {
	if emoji == "" {
		return message
	}
	return emoji + " " + message
}

func (l *Logger) formatTimestamp(now time.Time) string {
	switch l.dateFormat {
	case DateFormatDDMMYYYY:
		return now.Format("02-01-2006 15:04:05")
	case DateFormatDDMonYYYY:
		return now.Format("02-Jan-2006 15:04:05")
	case DateFormatYYYYMonDD:
		return now.Format("2006-Jan-02 15:04:05")
	case DateFormatYYYYMMDD:
		return now.Format("2006-01-02 15:04:05")
	default:
		return now.Format(l.timeLayout)
	}
}

func statusLevel(status int) Level {
	switch {
	case status >= 500:
		return LevelError
	case status >= 400:
		return LevelWarn
	case status >= 300:
		return LevelInfo
	default:
		return LevelOK
	}
}

func colorForStatus(status int) string {
	switch {
	case status >= 500:
		return colorRed
	case status >= 400:
		return colorRed
	case status >= 300:
		return colorYellow
	case status >= 200:
		return colorGreen
	default:
		return colorBlue
	}
}

func emojiForLevel(level Level) string {
	switch level {
	case LevelError:
		return "💥"
	case LevelWarn:
		return "⚠️"
	case LevelInfo:
		return "ℹ️"
	default:
		return "✅"
	}
}

func formatPayload(data any) (string, error) {
	if data == nil {
		return "", nil
	}

	switch v := data.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return "", nil
		}

		var parsed any
		if err := json.Unmarshal([]byte(v), &parsed); err == nil {
			b, mErr := json.MarshalIndent(parsed, "", "  ")
			if mErr != nil {
				return "", mErr
			}
			return string(b), nil
		}
		return v, nil
	default:
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
}
