package main

import (
	"os"
	"strings"
	"testing"

	"github.com/lumiocraft/glowterm/internal/scenes"
)

func TestFrameShape(t *testing.T) {
	var sb strings.Builder
	s, _ := scenes.Find("rings")
	frame(&sb, s, scenes.Palettes[1], 10, 6, 1)
	out := sb.String()
	if !strings.HasPrefix(out, "\x1b[H") {
		t.Fatal("frame must start by homing the cursor")
	}
	if got := strings.Count(out, "\u2580"); got != 10*3 {
		t.Fatalf("want 30 half-blocks, got %d", got)
	}
	if strings.Count(out, "\r\n") != 2 {
		t.Fatalf("want 2 line breaks for 3 text rows, got %d", strings.Count(out, "\r\n"))
	}
}

func TestOddHeightDoesNotPanic(t *testing.T) {
	var sb strings.Builder
	for _, s := range scenes.All {
		frame(&sb, s, scenes.Palettes[0], 7, 5, 2)
	}
}

func TestIsTerminalFalseForFiles(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if isTerminal(f) {
		t.Fatal("a regular file is not a terminal")
	}
}
