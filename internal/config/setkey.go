package config

import (
	"fmt"
	"strings"
)

// SetKey sets one key in the block named name: it replaces the key's first
// line, or adds a line after the block's last key line, or appends a new
// block when none exists. All other lines stay byte-for-byte.
func SetKey(text, name, key, value string) string {
	lines := strings.Split(text, "\n")
	start, end := blockRange(lines, name)
	line := fmt.Sprintf("    %-11s%s", key, value)
	if start < 0 {
		return appendBlock(text, name, line)
	}
	if i := keyLine(lines, start, end, key); i >= 0 {
		lines[i] = line
		return strings.Join(lines, "\n")
	}
	at := lastKeyLine(lines, start, end) + 1
	lines = append(lines[:at], append([]string{line}, lines[at:]...)...)
	return strings.Join(lines, "\n")
}

// UnsetKey removes every line of key from the block named name. A block left
// with no keys at all is removed too.
func UnsetKey(text, name, key string) string {
	lines := strings.Split(text, "\n")
	start, end := blockRange(lines, name)
	if start < 0 {
		return text
	}
	kept := append([]string{}, lines[:start+1]...)
	for _, l := range lines[start+1 : end] {
		if !isKey(l, key) {
			kept = append(kept, l)
		}
	}
	keptEnd := len(kept)
	kept = append(kept, lines[end:]...)
	out := strings.Join(kept, "\n")
	if lastKeyLine(kept, start, keptEnd) == start {
		return RemoveHost(out, name)
	}
	return out
}

// blockRange returns the index of name's Host line and the index just past
// its block, or -1 when there is no such block.
func blockRange(lines []string, name string) (int, int) {
	start := -1
	for i, l := range lines {
		fields := strings.Fields(l)
		if len(fields) == 0 || !strings.EqualFold(fields[0], "host") {
			continue
		}
		if start >= 0 {
			return start, i
		}
		if len(fields) >= 2 && fields[1] == name {
			start = i
		}
	}
	return start, len(lines)
}

func keyLine(lines []string, start, end int, key string) int {
	for i := start + 1; i < end; i++ {
		if isKey(lines[i], key) {
			return i
		}
	}
	return -1
}

// lastKeyLine is the block's last line that is neither blank nor a comment
// (the Host line itself when the block has no keys).
func lastKeyLine(lines []string, start, end int) int {
	last := start
	for i := start + 1; i < end; i++ {
		fields := strings.Fields(lines[i])
		if len(fields) > 0 && !strings.HasPrefix(fields[0], "#") {
			last = i
		}
	}
	return last
}

func isKey(line, key string) bool {
	fields := strings.Fields(line)
	return len(fields) > 0 && strings.EqualFold(fields[0], key)
}

func appendBlock(text, name, line string) string {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + "Host " + name + "\n" + line + "\n\n"
}
