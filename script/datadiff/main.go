// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-openccu-data authors.

// Command datadiff lists what a regenerated data/ no longer holds: files, and
// in JSON files (also .json.gz) object keys and members of scalar lists. The
// regeneration workflow puts the list into its pull request, because a dropped
// label, icon or profile shows nowhere else before it is missing for a user.
//
// Usage: datadiff <old data directory> <new data directory>
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

// maxLines bounds the list: it goes into the text of a pull request.
const maxLines = 200

func main() {
	if len(os.Args) != 3 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: datadiff <old data directory> <new data directory>")
		os.Exit(2)
	}
	lines, err := dropped(os.DirFS(os.Args[1]), os.DirFS(os.Args[2]))
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "datadiff:", err)
		os.Exit(1)
	}
	write(os.Stdout, lines)
}

// write prints lines, at most maxLines of them, and how many there are.
func write(w io.Writer, lines []string) {
	_, _ = fmt.Fprintf(w, "%d dropped\n", len(lines))
	for _, l := range lines[:min(len(lines), maxLines)] {
		_, _ = fmt.Fprintln(w, "- "+l)
	}
	if more := len(lines) - maxLines; more > 0 {
		_, _ = fmt.Fprintf(w, "and %d more\n", more)
	}
}

// dropped lists the facts of oldFS that newFS lacks, sorted by file.
func dropped(oldFS, newFS fs.FS) ([]string, error) {
	var lines []string
	err := fs.WalkDir(oldFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if _, err := fs.Stat(newFS, path); errors.Is(err, fs.ErrNotExist) {
			lines = append(lines, quoted(path)+": file")
			return nil
		}
		if !strings.HasSuffix(strings.TrimSuffix(path, ".gz"), ".json") {
			return nil
		}
		before, err := read(oldFS, path)
		if err != nil {
			return err
		}
		after, err := read(newFS, path)
		if err != nil {
			return err
		}
		walk(quoted(path)+":", before, after, func(l string) { lines = append(lines, l) })
		return nil
	})
	return lines, err
}

func read(fsys fs.FS, path string) (any, error) {
	raw, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, err
	}
	var r io.Reader = bytes.NewReader(raw)
	if strings.HasSuffix(path, ".gz") {
		if r, err = gzip.NewReader(r); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	var v any
	if err := json.NewDecoder(r).Decode(&v); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return v, nil
}

// walk reports each fact of a that b lacks. A dropped key is reported once, not
// with everything under it, and a changed value not at all.
func walk(path string, a, b any, report func(string)) {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			report(path + " object")
			return
		}
		for _, k := range slices.Sorted(maps.Keys(av)) {
			if child, ok := bv[k]; ok {
				walk(path+" "+quoted(k), av[k], child, report)
			} else {
				report(path + " " + quoted(k))
			}
		}
	case []any:
		bv, ok := b.([]any)
		if !ok {
			report(path + " list")
			return
		}
		for i, e := range av {
			switch e.(type) {
			case map[string]any, []any:
				if i >= len(bv) {
					report(fmt.Sprintf("%s [%d]", path, i))
				} else {
					walk(fmt.Sprintf("%s [%d]", path, i), e, bv[i], report)
				}
			default:
				if !slices.Contains(bv, e) {
					report(fmt.Sprintf("%s [] %s", path, quoted(fmt.Sprint(e))))
				}
			}
		}
	}
}

// quoted is s as it is when it is plain, else quoted: upstream's texts go into
// a pull request, where a line break or a fence of their own would show as ours.
func quoted(s string) string {
	plain := !strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r > '~' || r == '`' })
	if plain && s != "" {
		return s
	}
	return strings.ReplaceAll(strconv.QuoteToASCII(s), "`", "'")
}
