package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// Convert reads Cobertura XML from r and returns LCOV file data.
// If basePath is provided, it will be stripped from source paths to produce relative paths.
// Classes with the same filename are merged into a single LCOV entry.
func Convert(r io.Reader, basePath string) ([]LCOVFile, error) {
	var cov Coverage
	decoder := xml.NewDecoder(r)
	if err := decoder.Decode(&cov); err != nil {
		return nil, fmt.Errorf("failed to parse cobertura XML: %w", err)
	}

	// Normalize basePath (ensure it ends without trailing slash for consistent stripping)
	basePath = strings.TrimSuffix(filepath.Clean(basePath), string(filepath.Separator))

	// Map to merge classes with same filename
	fileMap := make(map[string]*lcovFileBuilder)

	for _, pkg := range cov.Packages.Package {
		for _, class := range pkg.Classes.Class {
			sourcePath := findMatchingSource(cov.Sources.Source, class.Filename, basePath)

			builder, exists := fileMap[sourcePath]
			if !exists {
				builder = newLCOVFileBuilder(sourcePath)
				fileMap[sourcePath] = builder
			}

			// Add class data to builder (merges with existing)
			builder.addClass(class)
		}
	}

	// Convert builders to final LCOVFile slice
	var files []LCOVFile
	for _, builder := range fileMap {
		if file := builder.build(); file != nil {
			files = append(files, *file)
		}
	}

	return files, nil
}

// lcovFileBuilder accumulates coverage data for a single source file.
type lcovFileBuilder struct {
	sourcePath string
	lineMap    map[int]int           // lineNumber -> max hits
	funcMap    map[string]*LCOVFunction // funcKey -> function data
}

func newLCOVFileBuilder(sourcePath string) *lcovFileBuilder {
	return &lcovFileBuilder{
		sourcePath: sourcePath,
		lineMap:    make(map[int]int),
		funcMap:    make(map[string]*LCOVFunction),
	}
}

// addClass merges a Cobertura class's coverage data into this builder.
func (b *lcovFileBuilder) addClass(class Class) {
	// Merge line coverage from class-level lines
	for _, line := range class.Lines.Line {
		b.addLine(line.Number, line.Hits)
	}

	// Also collect lines from methods (some formats only have method-level lines)
	for _, method := range class.Methods.Method {
		for _, line := range method.Lines.Line {
			b.addLine(line.Number, line.Hits)
		}

		// Add function
		if fn := convertMethod(method); fn != nil {
			b.addFunction(fn)
		}
	}
}

// addLine adds or updates line coverage, keeping the maximum hit count.
func (b *lcovFileBuilder) addLine(lineNum, hits int) {
	if existing, ok := b.lineMap[lineNum]; ok {
		if hits > existing {
			b.lineMap[lineNum] = hits
		}
	} else {
		b.lineMap[lineNum] = hits
	}
}

// addFunction adds or updates function coverage, keeping the maximum hit count.
func (b *lcovFileBuilder) addFunction(fn *LCOVFunction) {
	// Use startLine + name as unique key (same function from different classes)
	key := fmt.Sprintf("%d:%s", fn.StartLine, fn.Name)

	if existing, ok := b.funcMap[key]; ok {
		if fn.HitCount > existing.HitCount {
			existing.HitCount = fn.HitCount
		}
	} else {
		b.funcMap[key] = fn
	}
}

// build creates the final LCOVFile from accumulated data.
func (b *lcovFileBuilder) build() *LCOVFile {
	if len(b.lineMap) == 0 {
		return nil
	}

	// Convert line map to slice
	var lines []LCOVLine
	for lineNum, hits := range b.lineMap {
		lines = append(lines, LCOVLine{
			LineNumber: lineNum,
			HitCount:   hits,
		})
	}

	// Convert function map to slice
	var functions []LCOVFunction
	for _, fn := range b.funcMap {
		functions = append(functions, *fn)
	}

	return &LCOVFile{
		SourceFile: b.sourcePath,
		Functions:  functions,
		Lines:      lines,
	}
}

// findMatchingSource finds the source directory that matches the class filename.
func findMatchingSource(sources []string, filename string, basePath string) string {
	for _, src := range sources {
		// Skip placeholder values
		if src == "--source" || src == "" {
			continue
		}

		// Build full path and check if it makes sense
		fullPath := filepath.Join(src, filename)

		// If basePath is provided, make the path relative
		if basePath != "" {
			if rel, err := filepath.Rel(basePath, fullPath); err == nil {
				// Successfully made relative - use this source
				return rel
			}
		}

		// No basePath, return the full absolute path
		return fullPath
	}

	// Fallback: just return the filename as-is
	return filename
}

// convertMethod converts a Cobertura method to LCOV function data.
func convertMethod(method Method) *LCOVFunction {
	if len(method.Lines.Line) == 0 {
		return nil
	}

	// Find the starting line (minimum line number)
	startLine := method.Lines.Line[0].Number
	for _, line := range method.Lines.Line {
		if line.Number < startLine {
			startLine = line.Number
		}
	}

	// Calculate hit count: use max hits of any line in the method
	// This represents whether the function was executed
	maxHits := 0
	for _, line := range method.Lines.Line {
		if line.Hits > maxHits {
			maxHits = line.Hits
		}
	}

	// Clean up method name (remove class prefix, decode HTML entities)
	name := cleanMethodName(method.Name)

	return &LCOVFunction{
		Name:      name,
		StartLine: startLine,
		HitCount:  maxHits,
	}
}

// cleanMethodName extracts a clean function name from Cobertura method name.
func cleanMethodName(name string) string {
	// Cobertura names look like: "com.useinsider/Config/<none>" or "com.useinsider/Config/methodName"
	// We want just the method part
	parts := strings.Split(name, "/")
	if len(parts) > 0 {
		name = parts[len(parts)-1]
	}

	// Decode common HTML entities
	name = strings.ReplaceAll(name, "&lt;", "<")
	name = strings.ReplaceAll(name, "&gt;", ">")
	name = strings.ReplaceAll(name, "&amp;", "&")

	return name
}
