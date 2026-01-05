package simplebar

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

func TestNew_Defaults(t *testing.T) {
	bar := New(100)

	if bar.width != 50 {
		t.Errorf("Expected default width 50, got %d", bar.width)
	}
	if bar.fillChar != "=" {
		t.Errorf("Expected default fillChar '=', got %q", bar.fillChar)
	}
}

func TestNew_Options(t *testing.T) {
	bar := New(100,
		WithWidth(20),
		WithPrefix("Loading: "),
		WithGraphChars("#", ">", "."),
	)

	if bar.width != 20 {
		t.Errorf("Expected width 20, got %d", bar.width)
	}

	if bar.prefix != "Loading: " {
		t.Errorf("Expected prefix 'Loading: ', got %q", bar.prefix)
	}
	if bar.fillChar != "#" {
		t.Errorf("Expected fillChar '#'. got %q", bar.fillChar)
	}

	if bar.emptyChar != "." {
		t.Errorf("Expected emptyChar '.'.  got %q", bar.emptyChar)
	}
}

func TestRender_Output(t *testing.T) {
	buf := &bytes.Buffer{}

	bar := New(100,
		WithOutput(buf),
		WithWidth(10),
		WithGraphChars("=", ">", "-"),
	)

	bar.Add(50)

	got := buf.String()

	if !strings.HasPrefix(got, "\r") {
		t.Error("Expected output to start with Carriage Return (\\r)")
	}

	expectedBar := "[====>-----]"
	if !strings.Contains(got, expectedBar) {
		t.Errorf("Visual mismatch.\nExpected to contain: %s\nGot: %s", expectedBar, got)
	}

	if !strings.Contains(got, "50%") {
		t.Errorf("Expected output to contain '50%%, got: %s", got)
	}
}

func TestAdd_Overflow(t *testing.T) {
	buf := &bytes.Buffer{}

	bar := New(100, WithOutput(buf))

	bar.Add(150)

	if bar.current != 100 {
		t.Errorf("Expected current to be clamped at 100, got %d", bar.current)
	}
}

func TestConcurrency(t *testing.T) {
	buf := &bytes.Buffer{}
	bar := New(100, WithOutput(buf))

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bar.Add(1)
		}()

	}

	wg.Wait()

	if bar.current != 100 {
		t.Errorf("Race condition suspected.  Expected 100, got %d", bar.current)
	}
}
