// Copyright 2026 The bdf Authors.
// Licensed under the MIT License, as the rest of this copy (LICENSE).

// Added for bdf (see internal/readability/README.md).

// Package slog stands in for log/slog in bdf's copy of go-readability:
// the part of its API that go-readability logs with, which logs nothing.
// bdf never sets Parser.Logger, whose default discards every record, and
// log/slog was 45 KB of the programs of the HTML converter.
package slog

import "io"

// Value is the value of an attribute.
type Value struct{}

// StringValue returns a Value for a string.
func StringValue(string) Value { return Value{} }

// LogValuer is a value that resolves itself when it is logged.
type LogValuer interface{ LogValue() Value }

// Attr is a key and a value.
type Attr struct{}

// Any returns an Attr for any value.
func Any(string, any) Attr { return Attr{} }

// Int returns an Attr for an int.
func Int(string, int) Attr { return Attr{} }

// Float64 returns an Attr for a float64.
func Float64(string, float64) Attr { return Attr{} }

// String returns an Attr for a string.
func String(string, string) Attr { return Attr{} }

// Handler handles the records of a Logger.
type Handler interface{}

// HandlerOptions are the options of a Handler.
type HandlerOptions struct{}

// NewTextHandler returns a Handler; it writes nothing.
func NewTextHandler(io.Writer, *HandlerOptions) Handler { return nil }

// Logger logs nothing.
type Logger struct{}

// New returns a Logger.
func New(Handler) *Logger { return &Logger{} }

// With returns the Logger.
func (l *Logger) With(...any) *Logger { return l }

// Debug logs nothing.
func (*Logger) Debug(string, ...any) {}

// Info logs nothing.
func (*Logger) Info(string, ...any) {}

// Warn logs nothing.
func (*Logger) Warn(string, ...any) {}

// Error logs nothing.
func (*Logger) Error(string, ...any) {}
