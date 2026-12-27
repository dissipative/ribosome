package sequence

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// The tables in this file hold one entry for each byte value. They are not
// exported, and no code changes them after the package initialization.

const (
	dnaSymbols     = "ACGTRYSWKMBDHVN-"
	dnaComplements = "TGCAYRSWMKVHDBN-"
	rnaSymbols     = "ACGURYSWKMBDHVN-"
	rnaComplements = "UGCAYRSWMKVHDBN-"
)

var (
	// complementTable maps a DNA byte to the DNA symbol of the opposite strand.
	complementTable = byteTable(dnaSymbols, dnaComplements)

	// These tables map a source byte to the RNA symbol that a frame reads.
	dnaForward = byteTable(dnaSymbols, rnaSymbols)
	dnaReverse = byteTable(dnaSymbols, rnaComplements)
	rnaReverse = byteTable(rnaSymbols, rnaComplements)

	// uppercaseTable maps each symbol of both alphabets to its uppercase form.
	uppercaseTable = byteTable(dnaSymbols+"U", dnaSymbols+"U")

	dnaDefects = defectTable(dnaSymbols)
	rnaDefects = defectTable(rnaSymbols)
)

// byteTable maps each byte of from, in both cases, to the byte of to at the
// same index. It maps all other bytes to a gap.
func byteTable(from, to string) [256]byte {
	var table [256]byte
	for i := range table {
		table[i] = '-'
	}
	for i := 0; i < len(from); i++ {
		table[from[i]] = to[i]
		table[lowercase(from[i])] = to[i]
	}
	return table
}

// Defects of a source byte in a constructor. An uppercase symbol has no defect.
const (
	lowercaseDefect = 1 << iota
	invalidDefect
)

func defectTable(symbols string) [256]uint8 {
	var table [256]uint8
	for i := range table {
		table[i] = invalidDefect
	}
	for i := 0; i < len(symbols); i++ {
		table[lowercase(symbols[i])] = lowercaseDefect
		table[symbols[i]] = 0
	}
	return table
}

// lowercase returns the lowercase form of an ASCII letter.
// It does not change a gap, because the gap contains the case bit.
func lowercase(symbol byte) byte {
	return symbol | 0x20
}

// normalize returns input in uppercase and -1, or the position of the first
// invalid byte. Uppercase input returns without a copy.
func normalize(input string, defects *[256]uint8) (string, int) {
	var found uint8
	rest := input
	for len(rest) >= 4 { // takes 25 percent less time than single lookups
		found |= defects[rest[0]] | defects[rest[1]] | defects[rest[2]] | defects[rest[3]]
		rest = rest[4:]
	}
	for i := 0; i < len(rest); i++ {
		found |= defects[rest[i]]
	}
	if found&invalidDefect != 0 {
		for i := 0; i < len(input); i++ {
			if defects[input[i]] == invalidDefect {
				return "", i
			}
		}
	}
	if found == 0 {
		return input, -1
	}
	return mapBytes(input, &uppercaseTable), -1
}

// invalidSymbolError describes the source symbol at byte i. All bytes before i
// are ASCII, so i is the first byte of a character.
func invalidSymbolError(molecule, input string, i int) error {
	symbol, _ := utf8.DecodeRuneInString(input[i:])
	return fmt.Errorf("invalid %s symbol at byte %d: %+q", molecule, i, symbol)
}

// mapBytes returns the table entry of each byte of s in a new string.
// The fixed buffer limits the work to one allocation, the result.
func mapBytes(s string, table *[256]byte) string {
	var result strings.Builder
	result.Grow(len(s))

	var buffer [512]byte
	for len(s) > 0 {
		n := copy(buffer[:], s)
		for i, b := range buffer[:n] {
			buffer[i] = table[b]
		}
		result.Write(buffer[:n])
		s = s[n:]
	}
	return result.String()
}

// mapBytesReversed is mapBytes from the last byte of s to the first byte.
func mapBytesReversed(s string, table *[256]byte) string {
	var result strings.Builder
	result.Grow(len(s))

	var buffer [512]byte
	for len(s) > 0 {
		n := len(s)
		if n > len(buffer) {
			n = len(buffer)
		}
		chunk := s[len(s)-n:]
		for i := range buffer[:n] {
			buffer[i] = table[chunk[n-1-i]]
		}
		result.Write(buffer[:n])
		s = s[:len(s)-n]
	}
	return result.String()
}
