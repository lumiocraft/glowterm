//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func enableVT() {}

// termSize asks the terminal through stty (no dependencies); falls back to 80x24.
func termSize() (int, int) {
	c := exec.Command("stty", "size")
	c.Stdin, _ = os.Open("/dev/tty")
	b, err := c.Output()
	var h, w int
	if err == nil {
		if n, _ := fmt.Sscanf(string(b), "%d %d", &h, &w); n == 2 && w > 0 && h > 1 {
			return w, h - 1
		}
	}
	return 80, 24
}
