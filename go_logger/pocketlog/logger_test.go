package pocketlog

import (
	"bytes"
	"testing"
)

func TestLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := New(LevelInfo, &buf)
	logger.Debugf("Hello %s", "World")

	got := buf.String()
	want := ""
	if got != want {
		t.Errorf("Infof() = %v, want %v", got, want)
	}
}

func TestLoggerInfo(t *testing.T) {
	var buf bytes.Buffer
	logger := New(LevelInfo, &buf)
	logger.Infof("Hello %s", "World")

	got := buf.String()
	want := "Hello World\n"
	if got != want {
		t.Errorf("Infof() = %v, want %v", got, want)
	}
}

func TestLoggerError(t *testing.T) {
	var buf bytes.Buffer
	logger := New(LevelInfo, &buf)
	logger.Errorf("Hello %s", "World")

	want := "Hello World\n"
	if got := buf.String(); got != want {
		t.Errorf("Errorf() = %v, want %v", got, want)
	}
}
