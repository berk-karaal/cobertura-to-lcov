package main

import (
	"fmt"
	"io"
	"sort"
)

// LCOVFile represents coverage data for a single source file.
type LCOVFile struct {
	SourceFile string
	Functions  []LCOVFunction
	Lines      []LCOVLine
}

// LCOVFunction represents function coverage data.
type LCOVFunction struct {
	Name      string
	StartLine int
	HitCount  int
}

// LCOVLine represents line coverage data.
type LCOVLine struct {
	LineNumber int
	HitCount   int
}

// WriteLCOV writes LCOV format output for a slice of LCOVFile.
func WriteLCOV(w io.Writer, files []LCOVFile) error {
	for _, file := range files {
		if err := writeLCOVFile(w, file); err != nil {
			return err
		}
	}
	return nil
}

func writeLCOVFile(w io.Writer, file LCOVFile) error {
	// SF: Source file
	if _, err := fmt.Fprintf(w, "SF:%s\n", file.SourceFile); err != nil {
		return err
	}

	// Function coverage
	if len(file.Functions) > 0 {
		// Sort functions by start line
		sortedFuncs := make([]LCOVFunction, len(file.Functions))
		copy(sortedFuncs, file.Functions)
		sort.Slice(sortedFuncs, func(i, j int) bool {
			return sortedFuncs[i].StartLine < sortedFuncs[j].StartLine
		})

		// FN: Function definitions
		for _, fn := range sortedFuncs {
			if _, err := fmt.Fprintf(w, "FN:%d,%s\n", fn.StartLine, fn.Name); err != nil {
				return err
			}
		}

		// FNDA: Function hit counts
		for _, fn := range sortedFuncs {
			if _, err := fmt.Fprintf(w, "FNDA:%d,%s\n", fn.HitCount, fn.Name); err != nil {
				return err
			}
		}

		// FNF: Functions found
		fnf := len(file.Functions)
		if _, err := fmt.Fprintf(w, "FNF:%d\n", fnf); err != nil {
			return err
		}

		// FNH: Functions hit
		fnh := 0
		for _, fn := range file.Functions {
			if fn.HitCount > 0 {
				fnh++
			}
		}
		if _, err := fmt.Fprintf(w, "FNH:%d\n", fnh); err != nil {
			return err
		}
	}

	// Line coverage
	if len(file.Lines) > 0 {
		// Sort lines by line number
		sortedLines := make([]LCOVLine, len(file.Lines))
		copy(sortedLines, file.Lines)
		sort.Slice(sortedLines, func(i, j int) bool {
			return sortedLines[i].LineNumber < sortedLines[j].LineNumber
		})

		// DA: Line data
		for _, line := range sortedLines {
			if _, err := fmt.Fprintf(w, "DA:%d,%d\n", line.LineNumber, line.HitCount); err != nil {
				return err
			}
		}

		// LF: Lines found
		lf := len(file.Lines)
		if _, err := fmt.Fprintf(w, "LF:%d\n", lf); err != nil {
			return err
		}

		// LH: Lines hit
		lh := 0
		for _, line := range file.Lines {
			if line.HitCount > 0 {
				lh++
			}
		}
		if _, err := fmt.Fprintf(w, "LH:%d\n", lh); err != nil {
			return err
		}
	}

	// end_of_record
	if _, err := fmt.Fprintln(w, "end_of_record"); err != nil {
		return err
	}

	return nil
}
