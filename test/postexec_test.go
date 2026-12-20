package test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// zshrcWithCatCompletion simulerar att systemet redan har en zsh-completion för cat.py
// med två flaggor, varav en (--number) även finns i cat.py:s --help.
const zshrcWithCatCompletion = `autoload -U compinit && compinit -u
_catpy() { compadd -- --number --system-only }
compdef _catpy cat.py
`

// K9.2, K9.3, K9.4, K10.2: Finns en systemcompletion visas täckningsraden och tre val.
// Val 1 lägger till en ignore-regel med kommandots absoluta sökväg, och därefter
// frågar cod inte igen.
// Väntat: täckning "2 flags, cod found 19, 1 overlap", regeln finns i config,
// ny postexec (utan terminal) lyckas tyst och inget lärs in.
func TestPostexecIgnoreChoiceWritesRule(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()
	wb.WriteZshrc(zshrcWithCatCompletion)

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "zsh")

	out := wb.RunCodCmdInPty("1", "api", "postexec", "--", shellPid, "binaries/cat.py --help")
	require.Contains(t, out, "cat.py already has completions (system: _catpy): 2 flags, cod found 19, 1 overlap.")
	require.Contains(t, out, "[123n?] > ")
	require.Contains(t, out, "will not ask again for cat.py")

	abs, err := filepath.Abs("binaries/cat.py")
	require.NoError(t, err)
	require.Equal(t, abs+"\n", wb.RunCodCmd("ignore", "list"))

	require.Equal(t, "", wb.RunCodCmd("api", "postexec", "--", shellPid, "binaries/cat.py --help"))
	require.Equal(t, "", wb.RunCodCmd("list", "--format", "plain"))
}

// K9.3, K8.3: Val 3 lär in kommandot i override-läge.
// Väntat: `show` visar "Mode: override" och uppdateringsskriptet registrerar med override.
func TestPostexecOverrideChoice(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()
	wb.WriteZshrc(zshrcWithCatCompletion)

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "zsh")

	out := wb.RunCodCmdInPty("3", "api", "postexec", "--", shellPid, "binaries/cat.py --help")
	require.Contains(t, out, "cod: learned 19 completions for cat.py")

	require.Contains(t, wb.RunCodCmd("show", "cat.py"), "Mode: override")
	require.Contains(t, wb.RunCodCmd("api", "poll-updates", shellPid), "__cod_add_completions cat.py override")
}

// K9.3, K8.2: Val 2 lär in kommandot i fallback-läge.
// Väntat: `show` visar "Mode: fallback".
func TestPostexecFallbackChoice(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()
	wb.WriteZshrc(zshrcWithCatCompletion)

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "zsh")

	wb.RunCodCmdInPty("2", "api", "postexec", "--", shellPid, "binaries/cat.py --help")
	require.Contains(t, wb.RunCodCmd("show", "cat.py"), "Mode: fallback")
}

// K9.1: Utan systemcompletion visas den vanliga y/n-prompten och 'y' lär in kommandot.
// Väntat: prompten "[yn?] > " (ingen täckningsrad) och kommandot lärs in i fallback-läge.
func TestPostexecWithoutSystemCompletion(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "zsh")

	out := wb.RunCodCmdInPty("y", "api", "postexec", "--", shellPid, "binaries/cat.py --help")
	require.Contains(t, out, "learn completions for it? [yn?] > ")
	require.NotContains(t, out, "already has completions")
	require.Contains(t, out, "cod: learned 19 completions for cat.py")
	require.Contains(t, wb.RunCodCmd("show", "cat.py"), "Mode: fallback")
}

// K9.5: Med policy trust lärs kommandot in utan fråga. Finns en systemcompletion
// meddelas att cod används som fallback.
// Väntat: utan terminal lyckas postexec, skriver "learned" och fallback-meddelandet.
func TestPostexecTrustWithSystemCompletion(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()
	wb.WriteZshrc(zshrcWithCatCompletion)

	abs, err := filepath.Abs("binaries/cat.py")
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(wb.ConfigFile()), 0755))
	require.NoError(t, os.WriteFile(wb.ConfigFile(),
		[]byte("[[rule]]\nexecutable = \""+abs+"\"\npolicy = \"trust\"\n"), 0644))

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "zsh")

	out := wb.RunCodCmd("api", "postexec", "--", shellPid, "binaries/cat.py --help")
	require.Contains(t, out, "cod: learned 19 completions for cat.py")
	require.Contains(t, out, "cod: cat.py already has completions; cod will be used as fallback")
}

// K7.5: Med COD_PROBE=1 skriver `cod init` inget skript och attachar inte,
// så provkörningens shell påverkar inte daemonen.
// Väntat: tom utdata och ingen daemon-socket skapas.
func TestInitWithCodProbeIsSilent(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	out := wb.RunCodCmdModifiedEnv(map[string]string{"COD_PROBE": "1"}, "init", shellPid, "zsh")
	require.Equal(t, "", out)

	_, err := os.Stat(filepath.Join(wb.getDataHome(), "cod", "var", "cod.sock"))
	require.True(t, os.IsNotExist(err), "ingen daemon ska ha startats")
}
