package slogr

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		opts    *Options
		wantErr bool
	}{
		{
			name:    "nil options should use defaults",
			opts:    nil,
			wantErr: false,
		},
		{
			name: "custom options",
			opts: &Options{
				Level:          slog.LevelDebug,
				AddLevelPrefix: true,
				HandlerType:    HandlerTypeJSON,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			logger := New(buf, test.opts)
			if logger == nil {
				t.Errorf("expected logger to be non-nil")
			}
		})
	}
}

func TestLogger_Levels(t *testing.T) {
	tests := []struct {
		name     string
		level    slog.Level
		message  string
		contains string
	}{
		{
			name:     "debug level",
			level:    slog.LevelDebug,
			message:  "debug message",
			contains: "DEBUG",
		},
		{
			name:     "info level",
			level:    slog.LevelInfo,
			message:  "info message",
			contains: "INFO",
		},
		{
			name:     "warn level",
			level:    slog.LevelWarn,
			message:  "warn message",
			contains: "WARN",
		},
		{
			name:     "error level",
			level:    slog.LevelError,
			message:  "error message",
			contains: "ERROR",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			logger := New(buf, &Options{
				Level:          test.level,
				AddLevelPrefix: true,
				HandlerType:    HandlerTypeText,
			})
			logger.Log(context.Background(), test.level, test.message)
			output := buf.String()
			if !strings.Contains(output, test.contains) {
				t.Errorf("expected output to contain %s, got %s", test.contains, output)
			}
		})
	}
}

func TestLogger_HandlerType(t *testing.T) {
	tests := []struct {
		name        string
		handlerType HandlerType
		checkJSON   bool
	}{
		{
			name:        "text handler",
			handlerType: HandlerTypeText,
			checkJSON:   false,
		},
		{
			name:        "json handler",
			handlerType: HandlerTypeJSON,
			checkJSON:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			logger := New(buf, &Options{
				HandlerType: test.handlerType,
			})
			logger.Log(context.Background(), slog.LevelInfo, "test message")
			output := buf.String()
			if test.checkJSON {
				var jsonMap map[string]interface{}
				if err := json.Unmarshal([]byte(output), &jsonMap); err != nil {
					t.Errorf("expected output to be valid JSON, got %s", output)
				}
			} else {
				if !strings.Contains(output, "INFO") {
					t.Errorf("expected output to contain INFO, got %s", output)
				}
			}
		})
	}
}

func TestLogger_CustomHandler(t *testing.T) {
	buf := new(bytes.Buffer)
	customHandler := slog.NewTextHandler(buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := New(buf, nil)
	logger.SetCustomHandler(customHandler)

	logger.Info(context.Background(), "test message")

	if buf.Len() == 0 {
		t.Errorf("expected output to be non-empty")
	}
}

func TestLogger_SetLevel(t *testing.T) {
	buf := new(bytes.Buffer)
	logger := New(buf, nil)

	// set level to error and try to log Info
	logger.SetLevel(slog.LevelError)
	logger.Infof(context.Background(), "this should not be logged")

	if buf.Len() > 0 {
		t.Error("expected no output for Info level message when level is set to Error")
	}

	logger.Errorf(context.Background(), "this should be logged")
	if buf.Len() == 0 {
		t.Error("expected output for Error level message")
	}
}

func TestLogger_SetThreshold(t *testing.T) {
	ctx := context.Background()
	buf := new(bytes.Buffer)
	logger := New(buf, nil)
	logger.SetLevel(slog.LevelError)
	logger.Debug(ctx, "this is debug")
	logger.Debugf(ctx, "this is debug %d", 1)
	logger.Info(ctx, "this is info")
	logger.Infof(ctx, "this is info %d", 1)
	logger.Warn(ctx, "this is warn")
	logger.Warnf(ctx, "this is warn %d", 1)
	logger.Errorf(ctx, "this is error %d", 1)
	output := buf.String()
	if numberOfNewLines := strings.Count(output, "\n"); numberOfNewLines != 1 {
		t.Error("expected 1 newline, got", numberOfNewLines)
	}
}

func TestLogger_SetOutput(t *testing.T) {
	buf1 := &bytes.Buffer{}
	buf2 := &bytes.Buffer{}

	logger := New(buf1, nil)
	logger.Info(context.Background(), "first buffer")

	if buf1.Len() == 0 {
		t.Error("expected output in first buffer")
	}

	logger.SetOutput(buf2)
	logger.Info(context.Background(), "second buffer")

	initialBuf1Size := buf1.Len()
	if buf2.Len() == 0 {
		t.Error("expected output in second buffer")
	}
	if buf1.Len() != initialBuf1Size {
		t.Error("expected first buffer to remain unchanged")
	}
}

func TestSetDefaultLogger(t *testing.T) {
	buf := new(bytes.Buffer)
	newLogger := New(buf, nil)

	SetDefaultLogger(newLogger)
	oldLogger := GetDefaultLogger()

	if oldLogger != newLogger {
		t.Error("expected default logger to be updated")
	}

	Info(context.Background(), "test message")
	if buf.Len() == 0 {
		t.Error("expected output from new default logger")
	}
}

func TestSetDefaultHandlerType(t *testing.T) {
	tests := []struct {
		name        string
		handlerType HandlerType
		checkJSON   bool
	}{
		{"JSON handler", HandlerTypeJSON, true},
		{"Text handler", HandlerTypeText, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			logger := New(buf, nil)
			SetDefaultLogger(logger)
			SetDefaultHandlerType(test.handlerType)

			Info(context.Background(), "test message")
			output := buf.String()

			if test.checkJSON {
				var jsonMap map[string]interface{}
				if err := json.Unmarshal([]byte(output), &jsonMap); err != nil {
					t.Errorf("expected output to be valid JSON, got %s", output)
				}
			} else {
				if !strings.Contains(output, "INFO") {
					t.Errorf("expected output to contain INFO, got %s", output)
				}
			}
		})
	}
}

func TestFatalLevel(t *testing.T) {
	buf := new(bytes.Buffer)
	logger := New(buf, &Options{
		Level:          LevelFatal,
		AddLevelPrefix: true,
		HandlerType:    HandlerTypeText,
	})

	logger.Debug(context.Background(), "debug message")
	logger.Error(context.Background(), "error message")
	output := buf.String()

	if buf.Len() > 0 {
		t.Errorf("expected no output when level is set to FATAL, got %s", output)
	}

	buf.Reset()
	logger.Fatal(context.Background(), "fatal message")
	if buf.Len() == 0 {
		t.Error("expected output for fatal message")
	}
}

func TestContextFreeLogging(t *testing.T) {
	buf := new(bytes.Buffer)
	logger := New(buf, &Options{
		Level: slog.LevelDebug,
	})
	SetDefaultLogger(logger)
	
	DebugSimple("debug")
	InfoSimple("info")
	WarnSimple("warn")
	ErrorSimple("error")
	
	output := buf.String()
	if !strings.Contains(output, "debug") {
		t.Errorf("expected debug message in output, got: %s", output)
	}
	if !strings.Contains(output, "info") {
		t.Errorf("expected info message in output, got: %s", output)
	}
	if !strings.Contains(output, "warn") {
		t.Errorf("expected warn message in output, got: %s", output)
	}
	if !strings.Contains(output, "error") {
		t.Errorf("expected error message in output, got: %s", output)
	}
}

func TestContextFreeLoggingWithFormat(t *testing.T) {
	buf := new(bytes.Buffer)
	logger := New(buf, &Options{
		Level: slog.LevelDebug,
	})
	SetDefaultLogger(logger)
	
	DebugfSimple("debug %s", "message")
	InfofSimple("info %d", 42)
	WarnfSimple("warn %v", true)
	ErrorfSimple("error %q", "string")
	
	output := buf.String()
	if !strings.Contains(output, "debug message") {
		t.Errorf("expected formatted debug message in output, got: %s", output)
	}
	if !strings.Contains(output, "info 42") {
		t.Errorf("expected formatted info message in output, got: %s", output)
	}
	if !strings.Contains(output, "warn true") {
		t.Errorf("expected formatted warn message in output, got: %s", output)
	}
	if !strings.Contains(output, "error") && !strings.Contains(output, "string") {
		t.Errorf("expected formatted error message in output, got: %s", output)
	}
}

func TestWithAttrs(t *testing.T) {
	ctx := context.Background()
	attrs := []slog.Attr{
		slog.String("key1", "value1"),
		slog.String("key2", "value2"),
	}

	ctxWithAttrs := WithAttrs(ctx, attrs...)

	retrieved := getAttrs(ctxWithAttrs)
	if len(retrieved) != len(attrs) {
		t.Errorf("expected %d attributes, got %d", len(attrs), len(retrieved))
	}

	// Test chaining
	ctxWithMoreAttrs := WithAttrs(ctxWithAttrs, slog.String("key3", "value3"))
	retrieved = getAttrs(ctxWithMoreAttrs)
	if len(retrieved) != 3 {
		t.Errorf("expected 3 attributes after chaining, got %d", len(retrieved))
	}
}
