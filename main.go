package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

const (
	InputLength    = 4
	BulkyVolume    = 1000000
	BulkyDimension = 150
	HeavyKg        = 20
)

type PackageType string

const (
	Standard PackageType = "STANDARD"
	Special  PackageType = "SPECIAL"
	Rejected PackageType = "REJECTED"
)

// isBulky checks if any single input is greater or equal to BulkyDimension
// or the product of the inputs is greater or equal to BulkyVolume.
func isBulky(width, height, length uint64) bool {
	return max(width, height, length) >= BulkyDimension || (width*height*length) >= BulkyVolume
}

// isHeavy checks if the mass is greater or equal to HeavyKg
func isHeavy(mass uint64) bool {
	return mass >= HeavyKg
}

// scan returns the PackageType of a paickage with the given dimensions.
func scan(width, height, length, mass uint64) PackageType {
	bulky, heavy := isBulky(width, height, length), isHeavy(mass)

	if bulky && heavy {
		return Rejected
	} else if bulky || heavy {
		return Special
	} else {
		return Standard
	}
}

func run(r io.Reader, w io.Writer) error {
	var width, height, length, mass uint64
	_, err := fmt.Fscanln(r, &width, &height, &length, &mass)
	if err != nil {
		return fmt.Errorf("failed parsing input expected: Number Number Number Number: %w", err)
	}
	fmt.Fprintln(w, scan(width, height, length, mass))
	return nil
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
