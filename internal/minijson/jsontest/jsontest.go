// Package jsontest changes JSON at random, for the tests that compare what
// package minijson reads with what encoding/json reads.
package jsontest

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"strings"
)

// Mutate returns b, JSON, with values replaced by others (of other kinds,
// null), names in capitals, unknown and repeated members: what readers meet
// in files that other writers wrote, or that are wrong.
func Mutate(rng *rand.Rand, b []byte) []byte {
	n := parseNode(json.NewDecoder(bytes.NewReader(b)))
	mutate(rng, n)
	var sb strings.Builder
	n.write(&sb)
	return []byte(sb.String())
}

// A node is JSON in the order it was written, to be changed and written
// again.
type node struct {
	kind byte // '{', '[' or 0 for a scalar
	keys []string
	vals []*node
	raw  string
}

func parseNode(dec *json.Decoder) *node {
	tok, _ := dec.Token()
	switch tok {
	case json.Delim('{'):
		n := &node{kind: '{'}
		for dec.More() {
			k, _ := dec.Token()
			n.keys = append(n.keys, k.(string))
			n.vals = append(n.vals, parseNode(dec))
		}
		dec.Token()
		return n
	case json.Delim('['):
		n := &node{kind: '['}
		for dec.More() {
			n.vals = append(n.vals, parseNode(dec))
		}
		dec.Token()
		return n
	}
	b, _ := json.Marshal(tok)
	return &node{raw: string(b)}
}

func (n *node) write(b *strings.Builder) {
	switch n.kind {
	case '{':
		b.WriteByte('{')
		for i, k := range n.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			b.Write(kb)
			b.WriteByte(':')
			n.vals[i].write(b)
		}
		b.WriteByte('}')
	case '[':
		b.WriteByte('[')
		for i, v := range n.vals {
			if i > 0 {
				b.WriteByte(',')
			}
			v.write(b)
		}
		b.WriteByte(']')
	default:
		b.WriteString(n.raw)
	}
}

// mutate changes a node at random: what readers meet in files that other
// writers wrote, or that are wrong.
func mutate(rng *rand.Rand, n *node) {
	others := []string{`null`, `"x"`, `"0123456789abcdef0123456789abcdef"`, `1`, `1.5`, `-2`, `1e3`, `1e40`, `true`, `[]`, `{}`, `[null]`, `["a",2]`, `{"a":"b"}`, `[1,2,3]`, `"AAEC"`, `"!!"`}
	for i := range n.vals {
		if rng.IntN(8) == 0 {
			n.vals[i] = &node{raw: others[rng.IntN(len(others))]}
			continue
		}
		mutate(rng, n.vals[i])
	}
	if n.kind == '{' {
		for i := range n.keys {
			if rng.IntN(6) == 0 {
				n.keys[i] = strings.ToUpper(n.keys[i])
			}
		}
		if rng.IntN(4) == 0 {
			n.keys = append(n.keys, "unknown")
			n.vals = append(n.vals, &node{raw: `{"a":[1,{"b":null}],"c":"é"}`})
		}
		if len(n.keys) > 0 && rng.IntN(5) == 0 {
			i := rng.IntN(len(n.keys))
			n.keys = append(n.keys, n.keys[i])
			n.vals = append(n.vals, n.vals[rng.IntN(len(n.vals))])
		}
	}
}
