package main

import (
	"cmp"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type application struct {
	name string
	path string
}

func applications() []application {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	apps := []application{{"Finder", "/System/Library/CoreServices/Finder.app"}}
	var scan func(string, bool)
	scan = func(dir string, descend bool) {
		entries, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			path := filepath.Join(dir, name)
			if entry.Type()&fs.ModeSymlink != 0 {
				info, err := os.Stat(path)
				if err != nil || !info.IsDir() {
					continue
				}
			} else if !entry.IsDir() {
				continue
			}
			if title, ok := strings.CutSuffix(name, ".app"); ok {
				apps = append(apps, application{title, path})
			} else if descend && (filepath.Ext(name) == "" || filepath.Ext(name) == ".localized") {
				scan(path, false)
			}
		}
	}
	for _, root := range []string{"/Applications", "/System/Applications", filepath.Join(home, "Applications")} {
		scan(root, true)
	}
	slices.SortFunc(apps, func(a, b application) int {
		return cmp.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return apps
}

func search(apps []application, query string) []application {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return apps
	}
	var exact, prefix, contains, fuzzy []application
	for _, app := range apps {
		name := strings.ToLower(app.name)
		switch {
		case name == query:
			exact = append(exact, app)
		case strings.HasPrefix(name, query):
			prefix = append(prefix, app)
		case strings.Contains(name, query):
			contains = append(contains, app)
		case subsequence(name, query):
			fuzzy = append(fuzzy, app)
		}
	}
	return slices.Concat(exact, prefix, contains, fuzzy)
}

func subsequence(name, query string) bool {
	for _, r := range query {
		_, rest, found := strings.Cut(name, string(r))
		if !found {
			return false
		}
		name = rest
	}
	return true
}
