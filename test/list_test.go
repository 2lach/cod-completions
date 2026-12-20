// Copyright 2020 Dmitry Ermolov
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLearnList(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()

	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")

	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")
	wb.RunCodCmd("learn", "--", "binaries/naval-fate.py", "--help")

	out := wb.RunCodCmd("list", "--format", "plain")

	commands := wb.ParseCodListCommands(out)

	require.Equal(t,
		[]string{
			"binaries/cat.py --help",
			"binaries/naval-fate.py --help",
		},
		commands,
	)
}

func TestLearnListRemove(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()

	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")

	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")
	wb.RunCodCmd("learn", "--", "binaries/naval-fate.py", "--help")

	out := wb.RunCodCmd("list", "--format", "plain")

	commands := wb.ParseCodListCommands(out)

	require.Equal(t,
		[]string{
			"binaries/cat.py --help",
			"binaries/naval-fate.py --help",
		},
		commands,
	)

	wb.RunCodCmd("remove", "1")
	out = wb.RunCodCmd("list", "--format", "plain")
	commands = wb.ParseCodListCommands(out)

	require.Equal(t,
		[]string{
			"binaries/naval-fate.py --help",
		},
		commands,
	)

	wb.RunCodCmd("remove", "2")
	out = wb.RunCodCmd("list", "--format", "plain")
	require.Equal(t, "", out)
}

func TestLearnListBasenameSelector(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()

	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")

	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")
	wb.RunCodCmd("learn", "--", "binaries/naval-fate.py", "--help")

	out := wb.RunCodCmd("list", "--format", "plain", "cat.py")

	commands := wb.ParseCodListCommands(out)

	require.Equal(t,
		[]string{
			"binaries/cat.py --help",
		},
		commands,
	)
}

func TestLearnListPathSelector(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()

	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")

	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")
	wb.RunCodCmd("learn", "--", "binaries/naval-fate.py", "--help")

	abs, err := filepath.Abs("binaries/naval-fate.py")
	require.Nil(t, err)

	out := wb.RunCodCmd("list", "--format", "plain", abs)

	commands := wb.ParseCodListCommands(out)

	require.Equal(t,
		[]string{
			"binaries/naval-fate.py --help",
		},
		commands,
	)
}

func TestLearnListIdSelector(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()

	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")

	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")
	wb.RunCodCmd("learn", "--", "binaries/naval-fate.py", "--help")

	out := wb.RunCodCmd("list", "--format", "plain", "2")

	commands := wb.ParseCodListCommands(out)

	require.Equal(t,
		[]string{
			"binaries/naval-fate.py --help",
		},
		commands,
	)
}

// K1.1, K6.1: Default-listan visar kort kommandonamn och inventeringskolumner.
// Tidigare förväntade testet hela sökvägen ("binaries/cat.py --help"); K6.1 ändrar
// det medvetet till basnamnet. Fullständig sökväg finns kvar i `show` och `--format plain`.
// Väntat: "cat.py" med 19 completions, beskrivningen och summeringsraden.
func TestLearnListRichDefault(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()
	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")
	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")

	out := wb.RunCodCmdModifiedEnv(map[string]string{"COLUMNS": "500"}, "list")
	lines := wb.SplitLines(out)

	require.Len(t, lines, 3)
	require.Equal(t, []string{"ID", "Command", "Completions", "Described", "Description"}, strings.Fields(lines[0]))
	require.Equal(t, []string{"1", "cat.py", "19"}, strings.Fields(lines[1])[:3])
	require.NotContains(t, lines[1], "binaries/")
	require.NotContains(t, lines[1], "--help")
	require.Contains(t, lines[1], "Concatenate FILE(s) to standard output.")
	require.True(t, strings.HasPrefix(lines[2], "Total: 1 commands, 19 completions, "), lines[2])
}

// K1.4: Med tom databas skrivs ingenting ut, inte heller en summeringsrad.
// Väntat: tom utdata.
func TestListInventoryEmpty(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()
	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")

	require.Equal(t, "", wb.RunCodCmd("list"))
}

// K1.1, K1.2: Described räknar completions som har description, och summeringen
// summerar över alla kommandon.
// Väntat: summeringens tal är lika med summan av raderna.
func TestListInventoryColumns(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()
	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")
	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")
	wb.RunCodCmd("learn", "--", "binaries/naval-fate.py", "--help")

	lines := wb.SplitLines(wb.RunCodCmdModifiedEnv(map[string]string{"COLUMNS": "500"}, "list"))
	require.Len(t, lines, 4)

	completions, described := 0, 0
	for _, l := range lines[1:3] {
		f := strings.Fields(l)
		c, err := strconv.Atoi(f[2])
		require.NoError(t, err)
		d, err := strconv.Atoi(f[3])
		require.NoError(t, err)
		require.LessOrEqual(t, d, c)
		completions += c
		described += d
	}
	require.Greater(t, described, 0, "cat.py har descriptions på sina flaggor")
	expected := "Total: 2 commands, " + strconv.Itoa(completions) + " completions, " +
		strconv.Itoa(described) + " described ("
	require.True(t, strings.HasPrefix(lines[3], expected), lines[3])
}

// K6.3: Med smal terminal (COLUMNS) trunkeras description och ingen rad blir för bred.
// Väntat: raden för cat.py slutar med "…" och är högst 50 tecken.
func TestListTruncatesDescription(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()
	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")
	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")

	lines := wb.SplitLines(wb.RunCodCmdModifiedEnv(map[string]string{"COLUMNS": "50"}, "list"))
	require.True(t, strings.HasSuffix(lines[1], "…"), lines[1])
	require.LessOrEqual(t, len([]rune(lines[1])), 50)
}

func TestShowCommandDetails(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := wb.LaunchFakeShell()
	wb.RunCodCmd("init", strconv.Itoa(shellPid), "bash")
	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")

	out := wb.RunCodCmd("show", "cat.py")

	require.Contains(t, out, "ID: 1")
	require.Contains(t, out, "binaries/cat.py --help")
	require.Contains(t, out, "Description: Concatenate FILE(s) to standard output.")
	// K8.1, K8.6: inlärda kommandon får standardläget fallback, som visas av show.
	require.Contains(t, out, "Mode: fallback")
	require.Contains(t, out, "Completions: 19")
	require.Contains(t, out, "--number")
	require.Contains(t, out, "number all output lines")
}
