package main

import (
	"strings"
	"testing"
)

func TestValidURL(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"https://example.com", true},
		{"http://example.com/path?q=1", true},
		{"ftp://example.com", false},
		{"javascript:alert(1)", false},
		{"example.com", false},
		{"https://", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := validURL(tt.in); got != tt.want {
			t.Errorf("validURL(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestNewCode(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		c := newCode()
		if len(c) != 6 {
			t.Fatalf("code %q has length %d, want 6", c, len(c))
		}
		for _, r := range c {
			if !strings.ContainsRune(alphabet, r) {
				t.Fatalf("code %q has character %q outside the alphabet", c, r)
			}
		}
		seen[c] = true
	}
	if len(seen) < 990 {
		t.Errorf("only %d unique codes out of 1000; generator looks weak", len(seen))
	}
}
