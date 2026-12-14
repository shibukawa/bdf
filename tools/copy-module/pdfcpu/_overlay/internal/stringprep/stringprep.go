// Copyright 2018 by David A. Golden. All rights reserved.
// Copyright 2026 The bdf Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License. You may obtain
// a copy of the License at http://www.apache.org/licenses/LICENSE-2.0

// Added for bdf (see internal/pdfcpu/README.md).

// Package stringprep is the part of github.com/xdg-go/stringprep v1.0.4
// (RFC 3454) that pdfcpu prepares passwords with (SASLprep, RFC 4013): the
// profiles, the mapping, prohibition and bidirectional checks, and the
// tables they use. Its code is that of github.com/xdg-go/stringprep; the
// tables (tables.go) are its tables, as ranges, but for the case folding
// tables B.2 and B.3, which SASLprep does not use and which were most of
// the 250 KB that the package added to a program.
package stringprep

import (
	"fmt"
	"sort"

	"golang.org/x/text/unicode/norm"
)

// Error describes problems encountered during stringprep, including what
// rune was problematic.
type Error struct {
	Msg  string
	Rune rune
}

func (e Error) Error() string {
	return fmt.Sprintf("%s (rune: '\\u%04x')", e.Msg, e.Rune)
}

// Mapping represents a stringprep mapping, from a single rune to zero or
// more runes.
type Mapping map[rune][]rune

// Map maps a rune to a (possibly empty) rune slice via a stringprep
// Mapping. The ok return value is false if the rune was not found.
func (m Mapping) Map(r rune) (replacement []rune, ok bool) {
	rs, ok := m[r]
	return rs, ok
}

// RuneRange represents a close-ended range of runes: [N,M]. For a range
// consisting of a single rune, N and M will be equal.
type RuneRange [2]rune

// Contains returns true if a rune is within the bounds of the RuneRange.
func (rr RuneRange) Contains(r rune) bool {
	return rr[0] <= r && r <= rr[1]
}

// Set represents a stringprep data table used to identify runes of a
// particular type: ascending ranges that do not overlap.
type Set []RuneRange

// Contains returns true if a rune is within any of the RuneRanges in the
// Set.
func (s Set) Contains(r rune) bool {
	i := sort.Search(len(s), func(i int) bool { return r <= s[i][1] })
	return i < len(s) && s[i][0] <= r
}

// Profile represents a stringprep profile.
type Profile struct {
	Mappings  []Mapping
	Normalize bool
	Prohibits []Set
	CheckBiDi bool
}

const errProhibited = "prohibited character"

// Prepare transforms an input string to an output string following the
// rules defined in the profile as defined by RFC-3454.
func (p Profile) Prepare(s string) (string, error) {
	temp := make([]rune, 0, len(s))
	for _, r := range s {
		if rs, ok := p.applyMaps(r); ok {
			temp = append(temp, rs...)
		} else {
			temp = append(temp, r)
		}
	}
	out := string(temp)
	if p.Normalize {
		out = norm.NFKC.String(out)
	}
	for _, r := range out {
		if p.runeIsProhibited(r) {
			return "", Error{Msg: errProhibited, Rune: r}
		}
	}
	if p.CheckBiDi {
		if err := passesBiDiRules(out); err != nil {
			return "", err
		}
	}
	return out, nil
}

func (p Profile) applyMaps(r rune) ([]rune, bool) {
	for _, m := range p.Mappings {
		if rs, ok := m.Map(r); ok {
			return rs, true
		}
	}
	return nil, false
}

func (p Profile) runeIsProhibited(r rune) bool {
	for _, s := range p.Prohibits {
		if s.Contains(r) {
			return true
		}
	}
	return false
}

const (
	errHasLCat   = "BiDi string can't have runes from category L"
	errFirstRune = "BiDi string first rune must have category R or AL"
	errLastRune  = "BiDi string last rune must have category R or AL"
)

// passesBiDiRules checks the bidirectional rules of RFC 3454 section 6.
func passesBiDiRules(s string) error {
	if len(s) == 0 {
		return nil
	}
	hasRandAL := false
	for _, r := range s {
		if TableC8.Contains(r) {
			return Error{Msg: errProhibited, Rune: r}
		}
		hasRandAL = hasRandAL || TableD1.Contains(r)
	}
	if !hasRandAL {
		return nil
	}
	for _, r := range s {
		if TableD2.Contains(r) {
			return Error{Msg: errHasLCat, Rune: r}
		}
	}
	rs := []rune(s)
	if !TableD1.Contains(rs[0]) {
		return Error{Msg: errFirstRune, Rune: rs[0]}
	}
	if n := len(rs) - 1; !TableD1.Contains(rs[n]) {
		return Error{Msg: errLastRune, Rune: rs[n]}
	}
	return nil
}

var mapNonASCIISpaceToASCIISpace = Mapping{
	0x00A0: {0x0020}, 0x1680: {0x0020}, 0x2000: {0x0020}, 0x2001: {0x0020},
	0x2002: {0x0020}, 0x2003: {0x0020}, 0x2004: {0x0020}, 0x2005: {0x0020},
	0x2006: {0x0020}, 0x2007: {0x0020}, 0x2008: {0x0020}, 0x2009: {0x0020},
	0x200A: {0x0020}, 0x200B: {0x0020}, 0x202F: {0x0020}, 0x205F: {0x0020},
	0x3000: {0x0020},
}

// SASLprep is a pre-defined stringprep profile for user names and
// passwords as described in RFC-4013.
var SASLprep = Profile{
	Mappings:  []Mapping{TableB1, mapNonASCIISpaceToASCIISpace},
	Normalize: true,
	Prohibits: []Set{
		TableA1, TableC1_2, TableC2_1, TableC2_2, TableC3, TableC4,
		TableC5, TableC6, TableC7, TableC8, TableC9,
	},
	CheckBiDi: true,
}
