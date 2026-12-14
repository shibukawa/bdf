// Copyright 2026 The bdf Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License. You may obtain
// a copy of the License at http://www.apache.org/licenses/LICENSE-2.0

// Added for bdf (see internal/pdfcpu/README.md).

package stringprep

import (
	"errors"
	"reflect"
	"testing"
	"unicode"

	upstream "github.com/xdg-go/stringprep"
)

// TestTables compares the tables with those of github.com/xdg-go/stringprep.
func TestTables(t *testing.T) {
	for _, x := range []struct {
		name string
		s    Set
		u    upstream.Set
	}{
		{"A1", TableA1, upstream.TableA1}, {"C1_2", TableC1_2, upstream.TableC1_2},
		{"C2_1", TableC2_1, upstream.TableC2_1}, {"C2_2", TableC2_2, upstream.TableC2_2},
		{"C3", TableC3, upstream.TableC3}, {"C4", TableC4, upstream.TableC4},
		{"C5", TableC5, upstream.TableC5}, {"C6", TableC6, upstream.TableC6},
		{"C7", TableC7, upstream.TableC7}, {"C8", TableC8, upstream.TableC8},
		{"C9", TableC9, upstream.TableC9}, {"D1", TableD1, upstream.TableD1},
		{"D2", TableD2, upstream.TableD2},
	} {
		for r := rune(0); r <= unicode.MaxRune; r++ {
			if x.s.Contains(r) != x.u.Contains(r) {
				t.Fatalf("table %s, %U: %v here, %v upstream", x.name, r, x.s.Contains(r), x.u.Contains(r))
			}
		}
	}
	for r, v := range upstream.TableB1 {
		if got, ok := TableB1[r]; !ok || !reflect.DeepEqual(got, v) && (len(got) != 0 || len(v) != 0) {
			t.Errorf("table B1, %U: %v here, %v upstream", r, got, v)
		}
	}
	if len(TableB1) != len(upstream.TableB1) {
		t.Errorf("table B1: %d entries here, %d upstream", len(TableB1), len(upstream.TableB1))
	}
}

// TestSASLprep compares SASLprep with that of github.com/xdg-go/stringprep.
func TestSASLprep(t *testing.T) {
	for _, s := range []string{
		"", "I­X", "user", "USER", "ª", "Ⅸ", "\u0007", "ا1",
		"ا1ب", "a b", "​", "ﬁ", "パスワード", "Ａｂｃ", "\U000e0001",
		"ȡ", "à", "אaא",
	} {
		got, err := SASLprep.Prepare(s)
		want, uerr := upstream.SASLprep.Prepare(s)
		var e Error
		var ue upstream.Error
		if got != want || (err == nil) != (uerr == nil) || errors.As(err, &e) && errors.As(uerr, &ue) && (e.Msg != ue.Msg || e.Rune != ue.Rune) {
			t.Errorf("%+q: %+q, %v here; %+q, %v upstream", s, got, err, want, uerr)
		}
	}
}
