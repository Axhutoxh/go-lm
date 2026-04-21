package logger

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

type badJSON struct{}

func (badJSON) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal failed")
}

func TestLogWithStructDataPrettyPrintsJSON(t *testing.T) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: false, UseEmoji: false, TimeLayout: "2006"})

	err := l.Log(200, "created", map[string]any{"id": 10, "name": "alpha"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "[200] created") {
		t.Fatalf("expected status and message, got: %q", out)
	}
	if !strings.Contains(out, "\n{") || !strings.Contains(out, "\n  \"id\": 10,") {
		t.Fatalf("expected pretty json payload, got: %q", out)
	}
}

func TestLogWithJSONStringPrettyPrints(t *testing.T) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: false, UseEmoji: false, TimeLayout: "2006"})

	err := l.Log(201, "accepted", `{"a":1,"b":2}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "\n{") || !strings.Contains(out, "\n  \"a\": 1,") {
		t.Fatalf("expected pretty json from string, got: %q", out)
	}
}

func TestLogWithEmojiAndColorFor404(t *testing.T) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: true, UseEmoji: true, TimeLayout: "2006"})

	err := l.Log(404, "not found", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "\x1b[31m404\x1b[0m") {
		t.Fatalf("expected red status for 404, got: %q", out)
	}
	if !strings.Contains(out, "⚠️") {
		t.Fatalf("expected warning emoji for 404, got: %q", out)
	}
	if !strings.Contains(out, "⚠️ not found") {
		t.Fatalf("expected a space between emoji and message, got: %q", out)
	}
	if !strings.HasPrefix(out, "\x1b[32m") {
		t.Fatalf("expected green color for timestamp, got: %q", out)
	}
}

func TestLogWithMarshalErrorReturnsError(t *testing.T) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: false, UseEmoji: false, TimeLayout: "2006"})

	err := l.Log(500, "failed", badJSON{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestStatusColorMapping(t *testing.T) {
	cases := []struct {
		status int
		want   string
	}{
		{status: 200, want: "\x1b[32m"},
		{status: 302, want: "\x1b[33m"},
		{status: 404, want: "\x1b[31m"},
		{status: 503, want: "\x1b[31m"},
		{status: 102, want: "\x1b[34m"},
	}

	for _, tc := range cases {
		got := colorForStatus(tc.status)
		if got != tc.want {
			t.Fatalf("status %d: want %q got %q", tc.status, tc.want, got)
		}
	}
}

func TestMinLevelFilteringSkipsBelowThreshold(t *testing.T) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: false, UseEmoji: false, TimeLayout: "2006", MinLevel: LevelWarn})

	err := l.Log(200, "ok", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := buf.String(); got != "" {
		t.Fatalf("expected no output for filtered log, got: %q", got)
	}
}

func TestMinLevelFilteringAllowsWarnAndAbove(t *testing.T) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: false, UseEmoji: false, TimeLayout: "2006", MinLevel: LevelWarn})

	err := l.Log(404, "not found", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "[404] not found") {
		t.Fatalf("expected warn log output, got: %q", out)
	}
}

func BenchmarkLogNoPayloadFastPath(b *testing.B) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: false, UseEmoji: false, TimeLayout: time.RFC3339})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		if err := l.Log(200, "fast", nil); err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

func BenchmarkLogWithJSONPayload(b *testing.B) {
	var buf bytes.Buffer
	l := New(Options{Out: &buf, UseColor: false, UseEmoji: false, TimeLayout: time.RFC3339})
	payload := map[string]any{"id": 10, "name": "alpha", "ok": true}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		if err := l.Log(200, "payload", payload); err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

func TestDateFormats(t *testing.T) {
	fixed := time.Date(2026, time.April, 21, 7, 30, 0, 0, time.UTC)

	tests := []struct {
		name   string
		format DateFormat
		want   string
	}{
		{name: "dd-mm-yyyy", format: DateFormatDDMMYYYY, want: "21-04-2026 07:30:00"},
		{name: "dd-mon-yyyy", format: DateFormatDDMonYYYY, want: "21-Apr-2026 07:30:00"},
		{name: "yyyy-mon-dd", format: DateFormatYYYYMonDD, want: "2026-Apr-21 07:30:00"},
		{name: "yyyy-mm-dd", format: DateFormatYYYYMMDD, want: "2026-04-21 07:30:00"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := New(Options{DateFormat: tc.format})
			got := l.formatTimestamp(fixed)
			if got != tc.want {
				t.Fatalf("want %q got %q", tc.want, got)
			}
		})
	}
}
