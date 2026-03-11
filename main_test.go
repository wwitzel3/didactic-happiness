package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestIsHeavy(t *testing.T) {
	t.Parallel()

	var heavyTests = []struct {
		name     string
		mass     uint64
		expected bool
	}{
		{"1KG", 1, false},
		{"11KG", 11, false},
		{"120KG", 120, true},
		{"19KG", 19, false},
		{"20KG", 20, true},
		{"21KG", 21, true},
	}

	for _, tt := range heavyTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := isHeavy(tt.mass)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsBulky(t *testing.T) {
	t.Parallel()

	var bulkyTests = []struct {
		name     string
		width    uint64
		height   uint64
		length   uint64
		expected bool
	}{
		{"0W,0H,0L", 0, 0, 0, false},
		{"10W,10H,10L", 10, 10, 10, false},
		{"100W,100H,100L", 100, 100, 100, true},
		{"100W,90H,100L", 100, 90, 100, false},
		{"150W,1H,1L", 150, 1, 1, true},
		{"0W,0H,MAXL", 0, 0, math.MaxUint64, true},
		{"149W,149H,149L", 149, 149, 149, true},
	}

	for _, tt := range bulkyTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := isBulky(tt.width, tt.height, tt.length)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestScan(t *testing.T) {
	t.Parallel()

	var scanTests = []struct {
		name     string
		width    uint64
		height   uint64
		length   uint64
		mass     uint64
		expected PackageType
	}{
		{"10W,10H,10L,10M", 10, 10, 10, 10, Standard},
		{"99W,149H,10L,19M", 99, 149, 10, 19, Standard},
		{"10W,10H,10L,20M", 10, 10, 10, 20, Special},        // Mass
		{"10W,10H,150L,19M", 10, 10, 150, 19, Special},      // Dimension (L)
		{"10W,150H,10L,19M", 10, 150, 10, 19, Special},      // Dimension (H)
		{"150W,10H,10L,19M", 150, 10, 10, 19, Special},      // Dimension (W)
		{"100W,100H,100L,19M", 100, 100, 100, 19, Special},  // Volume
		{"10W,10H,150L,21M", 10, 10, 150, 21, Rejected},     // Dimension (L), Mass
		{"100W,100H,100L,21M", 100, 100, 100, 21, Rejected}, // Volume, Mass
		{"150W,1H,1L,20M", 150, 1, 1, 20, Rejected},         // Dimension (W), Mass
		{"0W,0H,0L,0M", 0, 0, 0, 0, Standard},
	}

	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := scan(tt.width, tt.height, tt.length, tt.mass)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"standard", "10 10 10 10\n", "STANDARD\n", false},
		{"rejected", "100 100 100 21\n", "REJECTED\n", false},
		{"empty input", "", "", true},
		{"not numbers", "abc def ghi jkl\n", "", true},
		{"too few values", "10 10\n", "", true},
		{"negative value", "-1 10 10 10\n", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			err := run(strings.NewReader(tt.input), &buf)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
