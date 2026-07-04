// gotree prints a directory as an indented tree.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

var showHidden bool

func walk(dir, prefix string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	filtered := entries[:0]
	for _, e := range entries {
		if !showHidden && len(e.Name()) > 0 && e.Name()[0] == '.' {
			continue
		}
		filtered = append(filtered, e)
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].Name() < filtered[j].Name() })

	for i, e := range filtered {
		last := i == len(filtered)-1
		branch, next := "├── ", "│   "
		if last {
			branch, next = "└── ", "    "
		}
		fmt.Println(prefix + branch + e.Name())
		if e.IsDir() {
			if err := walk(filepath.Join(dir, e.Name()), prefix+next); err != nil {
				return err
			}
		}
	}
	return nil
}

func main() {
	flag.BoolVar(&showHidden, "a", false, "include hidden entries")
	flag.Parse()

	root := "."
	if args := flag.Args(); len(args) > 0 {
		root = args[0]
	}

	fmt.Println(root)
	if err := walk(root, ""); err != nil {
		fmt.Fprintln(os.Stderr, "gotree:", err)
		os.Exit(1)
	}
}
