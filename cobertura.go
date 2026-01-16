package main

import "encoding/xml"

// Coverage represents the root element of a Cobertura XML report.
type Coverage struct {
	XMLName        xml.Name `xml:"coverage"`
	LineRate       float64  `xml:"line-rate,attr"`
	BranchRate     float64  `xml:"branch-rate,attr"`
	LinesValid     int      `xml:"lines-valid,attr"`
	LinesCovered   int      `xml:"lines-covered,attr"`
	BranchesValid  int      `xml:"branches-valid,attr"`
	BranchesCovered int     `xml:"branches-covered,attr"`
	Complexity     int      `xml:"complexity,attr"`
	Version        string   `xml:"version,attr"`
	Timestamp      int64    `xml:"timestamp,attr"`
	Sources        Sources  `xml:"sources"`
	Packages       Packages `xml:"packages"`
}

// Sources contains the source directories.
type Sources struct {
	Source []string `xml:"source"`
}

// Packages contains all packages.
type Packages struct {
	Package []Package `xml:"package"`
}

// Package represents a single package in the coverage report.
type Package struct {
	Name       string  `xml:"name,attr"`
	LineRate   float64 `xml:"line-rate,attr"`
	BranchRate float64 `xml:"branch-rate,attr"`
	Complexity int     `xml:"complexity,attr"`
	Classes    Classes `xml:"classes"`
}

// Classes contains all classes in a package.
type Classes struct {
	Class []Class `xml:"class"`
}

// Class represents a single class/file in the coverage report.
type Class struct {
	Name       string  `xml:"name,attr"`
	Filename   string  `xml:"filename,attr"`
	LineRate   float64 `xml:"line-rate,attr"`
	BranchRate float64 `xml:"branch-rate,attr"`
	Complexity int     `xml:"complexity,attr"`
	Methods    Methods `xml:"methods"`
	Lines      Lines   `xml:"lines"`
}

// Methods contains all methods in a class.
type Methods struct {
	Method []Method `xml:"method"`
}

// Method represents a single method in a class.
type Method struct {
	Name       string  `xml:"name,attr"`
	Signature  string  `xml:"signature,attr"`
	LineRate   float64 `xml:"line-rate,attr"`
	BranchRate float64 `xml:"branch-rate,attr"`
	Complexity int     `xml:"complexity,attr"`
	Lines      Lines   `xml:"lines"`
}

// Lines contains all line coverage data.
type Lines struct {
	Line []Line `xml:"line"`
}

// Line represents coverage data for a single source line.
type Line struct {
	Number int  `xml:"number,attr"`
	Hits   int  `xml:"hits,attr"`
	Branch bool `xml:"branch,attr"`
}
