package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// K6.1: Kommandokolumnen visar basnamn plus argument, utan --help och -h.
// Väntat: "/opt/homebrew/bin/ag --help" blir "ag" och "/usr/bin/git commit --help" blir "git commit".
func TestShortCommandName(t *testing.T) {
	require.Equal(t, "ag", shortCommandName([]string{"/opt/homebrew/bin/ag", "--help"}))
	require.Equal(t, "git commit", shortCommandName([]string{"/usr/bin/git", "commit", "--help"}))
	require.Equal(t, "tool", shortCommandName([]string{"/bin/tool", "-h"}))
	require.Equal(t, "<broken>", shortCommandName(nil))
}

// K6.2: Description med radbrytningar, TAB och upprepade mellanslag blir en rad.
// Väntat: all intern whitespace ersätts med ett enda mellanslag.
func TestNormalizeDescription(t *testing.T) {
	in := "Environment variables: BASH_IDE_LOG_LEVEL\n\t   Set the log level"
	require.Equal(t, "Environment variables: BASH_IDE_LOG_LEVEL Set the log level", normalizeDescription(in))
}

// K6.3: Trunkering räknar tecken (runor), inte bytes, och avslutas med "…".
// Väntat: texten kortas till exakt max tecken inklusive "…"; kortare text är oförändrad.
func TestTruncate(t *testing.T) {
	require.Equal(t, "abc", truncate("abc", 3))
	require.Equal(t, "ab…", truncate("abcd", 3))
	require.Equal(t, "åä…", truncate("åäöü", 3))
	require.Equal(t, "…", truncate("abcd", 1))
}

// K1.1, K1.2, K6.3: Tabellen har kolumnerna ID, Command, Completions, Described, Description,
// en summeringsrad, och ingen rad blir bredare än angiven bredd.
// Väntat: summering "2 commands, 30 completions, 15 described (50%)" och alla rader <= 60 tecken.
func TestRenderListTable(t *testing.T) {
	rows := []listRow{
		{ID: 1, Command: "ag", Description: "The Silver Searcher, a code searching tool similar to ack", Completions: 20, Described: 10},
		{ID: 2, Command: "git commit", Description: "", Completions: 10, Described: 5},
	}
	out := renderListTable(rows, 60)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")

	require.Len(t, lines, 4)
	require.Equal(t, []string{"ID", "Command", "Completions", "Described", "Description"}, strings.Fields(lines[0]))
	require.Contains(t, lines[1], "…")
	require.True(t, strings.HasSuffix(lines[2], "-"), "tom description visas som '-'")
	require.Equal(t, "Total: 2 commands, 30 completions, 15 described (50%)", lines[3])
	for _, l := range lines[:3] {
		require.LessOrEqual(t, len([]rune(l)), 60, l)
	}
}

// K6.3: Bredd 0 betyder att ingenting trunkeras (t.ex. när stdout inte är en terminal).
// Väntat: hela descriptionen finns kvar.
func TestRenderListTableNoLimit(t *testing.T) {
	desc := strings.Repeat("x", 300)
	out := renderListTable([]listRow{{ID: 1, Command: "a", Description: desc}}, 0)
	require.Contains(t, out, desc)
	require.Contains(t, out, "Total: 1 commands, 0 completions, 0 described (0%)")
}
