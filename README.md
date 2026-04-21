# go-lm

Lightweight, optimized, thread-safe terminal logger for Go.

## Features

- Zero third-party dependencies (standard library only)
- Thread-safe logging (safe for concurrent goroutines)
- Status-based color output
- Green timestamp when color mode is enabled
- Emoji by status level with guaranteed spacing between emoji and text
- Structured JSON pretty print for map/struct payloads
- Auto pretty print for valid JSON strings
- Graceful fallback for non-JSON string payloads
- Optional minimum level filtering (`MinLevel`)
- Configurable timestamp layout (`TimeLayout`)
- Ready-made date-time presets (`DateFormat`)

## Folder Structure

- `logger/` core package
- `example/` runnable sample program
- `logger/logger_test.go` unit and benchmark tests

## Install And Run

1. Clone or open this repository.
2. Run tests:

```bash
go test ./...
```

3. Run example:

```bash
go run ./example
```

## Quick Start

```go
package main

import (
    "os"

    "go-lm/logger"
)

func main() {
    l := logger.New(logger.Options{
        Out:        os.Stdout,
        UseColor:   true,
        UseEmoji:   true,
        MinLevel:   logger.LevelOK,
        DateFormat: logger.DateFormatDDMonYYYY,
    })

    _ = l.Log(200, "request success", map[string]any{
        "path":   "/users/1",
        "method": "GET",
    })

    _ = l.Log(404, "resource not found", map[string]any{
        "path":  "/users/42",
        "error": "not found",
    })
}
```

## Logger Options

```go
type Options struct {
    Out        io.Writer
    UseColor   bool
    UseEmoji   bool
    TimeLayout string
    DateFormat DateFormat
    MinLevel   Level
}
```

- `Out`: destination writer (`os.Stdout`, file, buffer). If nil, output is discarded.
- `UseColor`: enables ANSI colors for timestamp and status.
- `UseEmoji`: enables emoji before message text.
- `TimeLayout`: custom Go time layout (used when `DateFormatDefault` is selected).
- `DateFormat`: preset date-time style.
- `MinLevel`: skip logs below this severity.

## Level Mapping

Levels:

- `logger.LevelOK`
- `logger.LevelInfo`
- `logger.LevelWarn`
- `logger.LevelError`

Status to level:

- `>= 500` -> `LevelError`
- `>= 400` -> `LevelWarn`
- `>= 300` -> `LevelInfo`
- `< 300` -> `LevelOK`

Status to color:

- `2xx` green
- `3xx` yellow
- `4xx` red
- `5xx` red
- `< 200` blue

## Date-Time Presets

- `logger.DateFormatDefault` -> uses `TimeLayout` (default `time.RFC3339`)
- `logger.DateFormatDDMMYYYY` -> `21-04-2026 07:30:00`
- `logger.DateFormatDDMonYYYY` -> `21-Apr-2026 07:30:00`
- `logger.DateFormatYYYYMonDD` -> `2026-Apr-21 07:30:00`
- `logger.DateFormatYYYYMMDD` -> `2026-04-21 07:30:00`

## Examples

Example 1: Basic log

```go
_ = l.Log(200, "ok", nil)
```

Example 2: Pretty JSON from struct/map

```go
_ = l.Log(201, "created", map[string]any{
    "id":   10,
    "name": "alpha",
})
```

Example 3: Pretty JSON from string

```go
_ = l.Log(200, "json string", `{"a":1,"b":2}`)
```

Example 4: Plain string payload fallback

```go
_ = l.Log(200, "plain text payload", "hello world")
```

Example 5: Filter noisy logs

```go
l := logger.New(logger.Options{
    Out:      os.Stdout,
    UseColor: true,
    UseEmoji: true,
    MinLevel: logger.LevelWarn,
})

_ = l.Log(200, "will be skipped", nil)
_ = l.Log(404, "will be printed", nil)
```

Example 6: Custom layout instead of preset

```go
l := logger.New(logger.Options{
    Out:        os.Stdout,
    UseColor:   true,
    UseEmoji:   true,
    DateFormat: logger.DateFormatDefault,
    TimeLayout: "2006/01/02 15:04:05",
})
```

## Benchmark

```bash
go test -bench=. ./logger
```
