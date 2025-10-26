package main

import (
	"fmt"
	"os"
)

const (
	keyOffset    = 0x400
	keyBaseSize  = 16
	keyFullSize  = 128
	processStart = 0x800
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input-file> <output-file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nRT-950 Firmware Encryption/Decryption Tool\n")
		fmt.Fprintf(os.Stderr, "Processes firmware files by XORing with derived key.\n")
		fmt.Fprintf(os.Stderr, "Works for both encryption and decryption (XOR is reversible).\n")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	if err := processFile(inputFile, outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully processed: %s -> %s\n", inputFile, outputFile)
}

func processFile(inputPath, outputPath string) error {
	// Read input file
	fw, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// Check minimum size
	if len(fw) < processStart {
		return fmt.Errorf("file is too small (minimum size: 0x%X bytes)", processStart)
	}

	// Extract and expand key
	key := make([]byte, keyFullSize)
	copy(key[:keyBaseSize], fw[keyOffset:keyOffset+keyBaseSize])

	// Expand the 16-byte base key to 128 bytes
	for j := keyBaseSize; j < keyFullSize; j += keyBaseSize {
		// First 8 bytes: rotate left by 1 bit
		for i := j; i < j+8; i++ {
			key[i] = (key[i-keyBaseSize] << 1) | (key[i-keyBaseSize] >> 7)
		}
		// Last 8 bytes: rotate right by 1 bit
		for i := j + 8; i < j+keyBaseSize; i++ {
			key[i] = (key[i-keyBaseSize] >> 1) | (key[i-keyBaseSize] << 7)
		}
	}

	// Process firmware data from 0x800 onwards
	for i := processStart; i < len(fw); i++ {
		cr := fw[i]

		// Skip 0x00 and 0xFF bytes
		if cr == 0x00 || cr == 0xFF {
			continue
		}

		// XOR with key
		cr ^= key[i%keyFullSize]

		// Skip if result is 0x00 or 0xFF
		if cr == 0x00 || cr == 0xFF {
			continue
		}

		fw[i] = cr
	}

	// Write output file
	if err := os.WriteFile(outputPath, fw, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}
