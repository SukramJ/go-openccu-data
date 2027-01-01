// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-openccu-data authors.

package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func zipped(t *testing.T, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestDropped(t *testing.T) {
	before := fstest.MapFS{
		"a.json.gz":     {Data: zipped(t, `{"icons":{"x":"1","y":"2"},"models":["m","n"],"rows":[{"k":1},{"k":2}]}`)},
		"b.json":        {Data: []byte(`{"bad\n- key":1}`)},
		"images/x.png":  {Data: []byte("x")},
		"images/y.png":  {Data: []byte("y")},
		"same/old.json": {Data: []byte(`{"a":1}`)},
	}
	after := fstest.MapFS{
		"a.json.gz":     {Data: zipped(t, `{"icons":{"x":"3","z":"2"},"models":["n"],"rows":[{}]}`)},
		"b.json":        {Data: []byte(`{}`)},
		"images/y.png":  {Data: []byte("z")},
		"same/old.json": {Data: []byte(`{"a":2,"b":1}`)},
	}
	got, err := dropped(before, after)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"a.json.gz: icons y", "a.json.gz: models [] m", "a.json.gz: rows [0] k", "a.json.gz: rows [1]",
		`b.json: "bad\n- key"`, "images/x.png: file",
	}
	if !slices.Equal(got, want) {
		t.Errorf("dropped\n%q\nwant\n%q", got, want)
	}
	if _, err := dropped(before, fstest.MapFS{"a.json.gz": {Data: []byte("no")}}); err == nil {
		t.Error("an unreadable file is no error")
	}
}

func TestWriteIsBounded(t *testing.T) {
	lines := make([]string, maxLines+3)
	for i := range lines {
		lines[i] = fmt.Sprint(i)
	}
	var b strings.Builder
	write(&b, lines)
	if got := b.String(); !strings.HasPrefix(got, "203 dropped\n- 0\n") || !strings.HasSuffix(got, "- 199\nand 3 more\n") {
		t.Errorf("%s", got)
	}
}
