package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/ssh/terminal"
)

type listRow struct {
	ID          int64
	Command     string
	Description string
	Completions int
	Described   int
}

// shortCommandName returns the executable basename plus arguments, without help flags.
func shortCommandName(args []string) string {
	if len(args) == 0 {
		return "<broken>"
	}
	parts := []string{filepath.Base(args[0])}
	for _, a := range args[1:] {
		if a == "--help" || a == "-h" {
			continue
		}
		parts = append(parts, a)
	}
	return strings.Join(parts, " ")
}

func normalizeDescription(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	runes := []rune(s)
	return string(runes[:max-1]) + "…"
}

// listWidth returns the table width limit, or 0 for no limit.
func listWidth() int {
	if c, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && c > 0 {
		return c
	}
	if terminal.IsTerminal(1) {
		if w, _, err := terminal.GetSize(1); err == nil && w > 0 {
			return w
		}
	}
	return 0
}

func renderListTable(rows []listRow, width int) string {
	headers := []string{"ID", "Command", "Completions", "Described"}
	cells := make([][]string, len(rows))
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for r, row := range rows {
		cells[r] = []string{
			strconv.FormatInt(row.ID, 10),
			row.Command,
			strconv.Itoa(row.Completions),
			strconv.Itoa(row.Described),
		}
		for i, c := range cells[r] {
			if n := utf8.RuneCountInString(c); n > widths[i] {
				widths[i] = n
			}
		}
	}

	const sep = "  "
	descWidth := 0
	if width > 0 {
		descWidth = width
		for _, w := range widths {
			descWidth -= w + len(sep)
		}
		if descWidth < 1 {
			descWidth = 1
		}
	}

	var b strings.Builder
	writeRow := func(cols []string, desc string) {
		for i, c := range cols {
			fmt.Fprintf(&b, "%-*s%s", widths[i], c, sep)
		}
		if descWidth > 0 {
			desc = truncate(desc, descWidth)
		}
		b.WriteString(desc)
		b.WriteString("\n")
	}

	writeRow(headers, "Description")
	totalCompletions, totalDescribed := 0, 0
	for r, row := range rows {
		desc := normalizeDescription(row.Description)
		if desc == "" {
			desc = "-"
		}
		writeRow(cells[r], desc)
		totalCompletions += row.Completions
		totalDescribed += row.Described
	}

	percent := 0
	if totalCompletions > 0 {
		percent = totalDescribed * 100 / totalCompletions
	}
	fmt.Fprintf(&b, "Total: %d commands, %d completions, %d described (%d%%)\n",
		len(rows), totalCompletions, totalDescribed, percent)
	return b.String()
}
