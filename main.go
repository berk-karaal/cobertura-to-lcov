package main

import (
	"flag"
	"fmt"
	"os"
)

const defaultOutput = "coverage.lcov"

func main() {
	outputFile := flag.String("o", defaultOutput, "output file path")
	basePath := flag.String("base", "", "base path to strip from source paths (produces relative paths)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <cobertura.xml>\n\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Convert Cobertura XML coverage report to LCOV format.")
		fmt.Fprintln(os.Stderr, "\nOptions:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nExamples:")
		fmt.Fprintf(os.Stderr, "  %s coverage.xml\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -o output.lcov coverage.xml\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -base /path/to/project coverage.xml\n", os.Args[0])
	}
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Error: input file is required")
		flag.Usage()
		os.Exit(1)
	}

	inputFile := flag.Arg(0)

	if err := run(inputFile, *outputFile, *basePath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully converted %s to %s\n", inputFile, *outputFile)
}

func run(inputFile, outputFile, basePath string) error {
	// Open input file
	input, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer input.Close()

	// Convert
	files, err := Convert(input, basePath)
	if err != nil {
		return err
	}

	if len(files) == 0 {
		return fmt.Errorf("no coverage data found in input file")
	}

	// Create output file
	output, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer output.Close()

	// Write LCOV output
	if err := WriteLCOV(output, files); err != nil {
		return fmt.Errorf("failed to write LCOV output: %w", err)
	}

	return nil
}
