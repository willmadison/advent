package advent2026

import (
	"bufio"
	"io"
	"strings"
)

const illegibleColor = '?'

func TotalBarcodePrinterInstructions(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)

	var total int

	for scanner.Scan() {
		barcode := strings.TrimSpace(scanner.Text())
		if barcode == "" {
			continue
		}

		total += minPrinterInstructions(barcode)
	}

	return total, scanner.Err()
}

// minPrinterInstructions finds the shortest repeating instruction sequence that
// can reproduce every legible color in the barcode. A sequence of length n works
// when all legible positions sharing an index mod n agree on their color.
func minPrinterInstructions(barcode string) int {
	for n := 1; n < len(barcode); n++ {
		if repeatsEveryN(barcode, n) {
			return n
		}
	}

	return max(len(barcode), 1)
}

func repeatsEveryN(barcode string, n int) bool {
	instructions := make([]byte, n)

	for i := 0; i < len(barcode); i++ {
		color := barcode[i]
		if color == illegibleColor {
			continue
		}

		slot := i % n

		if instructions[slot] == 0 {
			instructions[slot] = color
		} else if instructions[slot] != color {
			return false
		}
	}

	return true
}

// MinInstructionsForGiantBarcode joins every line of the document into one
// barcode and returns the fewest instructions needed to reprint it.
func MinInstructionsForGiantBarcode(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)

	var barcode strings.Builder

	for scanner.Scan() {
		barcode.WriteString(strings.TrimSpace(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return minPrinterInstructions(barcode.String()), nil
}
