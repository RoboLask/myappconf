package tui

import "strings"

// listWindow returns the visible [start, end) slice of a list that keeps
// cursor in view.
func listWindow(cursor, total, visible int) (start, end int) {
	if total <= 0 {
		return 0, 0
	}
	if visible < 1 {
		visible = 1
	}
	if total <= visible {
		return 0, total
	}
	start = cursor - visible/2
	if start < 0 {
		start = 0
	}
	if start+visible > total {
		start = total - visible
	}
	return start, start + visible
}

// tailWindow returns up to visible lines ending at len(lines)-offset, where
// offset counts wrapped lines scrolled up from the tail.
func tailWindow(lines []string, visible, offset int) []string {
	if visible < 1 {
		visible = 1
	}
	if len(lines) == 0 {
		return nil
	}
	maxOffset := len(lines) - visible
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	end := len(lines) - offset
	start := end - visible
	if start < 0 {
		start = 0
	}
	return lines[start:end]
}

// wrapLine wraps text to width runes. Continuation lines keep the leading
// indentation of the original line.
func wrapLine(s string, width int) []string {
	if width < 1 {
		width = 1
	}
	s = strings.ReplaceAll(s, "\t", "    ")
	runes := []rune(s)
	if len(runes) == 0 {
		return []string{""}
	}
	indent := 0
	for indent < len(runes) && runes[indent] == ' ' {
		indent++
	}
	pad := strings.Repeat(" ", indent)
	if indent >= width/2 {
		pad = ""
		indent = 0
	}
	var out []string
	first := true
	for len(runes) > 0 {
		n := width
		if !first {
			n = width - indent
			if n < 1 {
				n = 1
			}
		}
		if n > len(runes) {
			n = len(runes)
		}
		chunk := string(runes[:n])
		if !first {
			chunk = pad + chunk
		}
		out = append(out, chunk)
		runes = runes[n:]
		first = false
	}
	return out
}

func padRight(s string, width int) string {
	n := len([]rune(s))
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}
