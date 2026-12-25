// Package sshconfig lists the concrete host names in an OpenSSH client config.
// It only reads; wakelab never writes the user's SSH config.
package sshconfig

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// maxIncludeDepth matches OpenSSH's READCONF_MAX_DEPTH.
const maxIncludeDepth = 16

// Hosts returns every concrete name on a Host line of the config at path and
// the files it Includes, in file order and without duplicates. Patterns
// (*, ?, !name) and Match blocks name no single host and are skipped. A
// missing file gives nil.
func Hosts(path string) []string {
	r := reader{baseDir: filepath.Dir(path), seen: map[string]bool{}, read: map[string]bool{}}
	r.readFile(path, 0)
	return r.names
}

type reader struct {
	baseDir string
	seen    map[string]bool // host names already listed
	read    map[string]bool // files already read
	names   []string
}

func (r *reader) readFile(path string, depth int) {
	// Each file is read once: names are deduped anyway, and a config that
	// includes itself several times would otherwise grow exponentially.
	key := canonical(path)
	if depth > maxIncludeDepth || r.read[key] {
		return
	}
	r.read[key] = true
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		keyword, args := splitLine(line)
		switch keyword {
		case "host":
			r.addHosts(args)
		case "include":
			for _, arg := range args {
				r.include(arg, depth)
			}
		}
	}
}

func (r *reader) addHosts(names []string) {
	for _, name := range names {
		if strings.ContainsAny(name, "*?!") || r.seen[name] {
			continue
		}
		r.seen[name] = true
		r.names = append(r.names, name)
	}
}

// include reads every file an Include argument names: "~" is the home dir,
// relative paths are under the main config's dir, globs expand sorted.
func (r *reader) include(arg string, depth int) {
	if rest, ok := strings.CutPrefix(arg, "~/"); ok {
		home, _ := os.UserHomeDir()
		arg = filepath.Join(home, rest)
	} else if !filepath.IsAbs(arg) {
		arg = filepath.Join(r.baseDir, arg)
	}
	matches, _ := filepath.Glob(arg)
	sort.Strings(matches)
	for _, m := range matches {
		r.readFile(m, depth+1)
	}
}

// splitLine returns a config line's lower-cased keyword and its arguments.
// The keyword may be followed by spaces, tabs or "="; "#" starts a comment.
func splitLine(line string) (string, []string) {
	if i := strings.Index(line, "#"); i >= 0 {
		line = line[:i]
	}
	line = strings.TrimSpace(line)
	end := strings.IndexAny(line, " \t=")
	if end < 0 {
		return strings.ToLower(line), nil
	}
	keyword := strings.ToLower(line[:end])
	rest := strings.TrimLeft(line[end:], " \t")
	rest = strings.TrimPrefix(rest, "=")
	return keyword, strings.Fields(rest)
}

func canonical(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	abs, _ := filepath.Abs(path)
	return abs
}
