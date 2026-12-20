package test

import (
	"sort"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// K2.1, K2.2: `api complete-words --descriptions` ger "flagga<TAB>description",
// medan utdata utan flaggan är oförändrad (bara flaggor, används av bash).
// Väntat för prefixet "--num" i cat.py: två rader med respektive description,
// och utan flaggan samma två flaggor utan TAB.
func TestCompleteWordsDescriptions(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "zsh")
	wb.RunCodCmd("learn", "--", "binaries/cat.py", "--help")

	withDesc := wb.SplitLines(wb.RunCodCmd(
		"api", "complete-words", "--descriptions", "--", shellPid, "1", "binaries/cat.py", "--num"))
	sort.Strings(withDesc)
	require.Equal(t, []string{
		"--number\tnumber all output lines",
		"--number-nonblank\tnumber nonempty output lines, overrides -n",
	}, withDesc)

	plain := wb.SplitLines(wb.RunCodCmd(
		"api", "complete-words", "--", shellPid, "1", "binaries/cat.py", "--num"))
	sort.Strings(plain)
	require.Equal(t, []string{"--number", "--number-nonblank"}, plain)
}
