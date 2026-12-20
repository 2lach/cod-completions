package shells

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// setupZshHome skapar en ZDOTDIR med .zshrc och pekar ZDOTDIR/HOME dit för testet.
func setupZshHome(t *testing.T, zshrc string) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".zshrc"), []byte(zshrc), 0644))
	t.Setenv("ZDOTDIR", dir)
	t.Setenv("HOME", dir)
}

func setupBashHome(t *testing.T, bashrc string) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".bashrc"), []byte(bashrc), 0644))
	t.Setenv("HOME", dir)
}

const zshrcWithFoo = `
autoload -U compinit && compinit -u -D
_footool() { compadd -- --alpha --beta plain-word }
compdef _footool footool
compdef __cod_complete_zsh codtool
`

// K7.1, K7.2: Provkörningen hittar en befintlig zsh-completion från användarens .zshrc
// och samlar in de kandidater som börjar med "-" för `footool -<TAB>`.
// Väntat: Exists, funktionen "_footool", flaggorna [--alpha --beta] (inte "plain-word").
func TestProbeZshExisting(t *testing.T) {
	setupZshHome(t, zshrcWithFoo)

	res, err := Probe("zsh", "footool", 5*time.Second)
	require.NoError(t, err)
	require.Equal(t, ProbeResult{Exists: true, Function: "_footool", Flags: []string{"--alpha", "--beta"}, FlagsKnown: true}, res)
}

// K7.1: Kommando utan completion ger "finns inte".
// Väntat: Exists=false utan fel.
func TestProbeZshMissing(t *testing.T) {
	setupZshHome(t, zshrcWithFoo)

	res, err := Probe("zsh", "no-such-tool-xyz", 5*time.Second)
	require.NoError(t, err)
	require.False(t, res.Exists)
}

// K7.1: cods egna completion-funktioner räknas inte som systemets.
// Väntat: Exists=false för ett kommando registrerat med __cod_complete_zsh.
func TestProbeZshIgnoresCod(t *testing.T) {
	setupZshHome(t, zshrcWithFoo)

	res, err := Probe("zsh", "codtool", 5*time.Second)
	require.NoError(t, err)
	require.False(t, res.Exists)
}

// K7.4: En långsam .zshrc får inte blockera; provet avbryts efter tidsgränsen.
// Väntat: retur inom ca tidsgräns + marginal, med fel och Exists=false.
func TestProbeTimeout(t *testing.T) {
	setupZshHome(t, "sleep 10\n"+zshrcWithFoo)

	start := time.Now()
	res, err := Probe("zsh", "footool", 500*time.Millisecond)
	require.Error(t, err)
	require.False(t, res.Exists)
	require.Less(t, time.Since(start), 3*time.Second)
}

// K7.3: Provkörningen i bash läser .bashrc, hittar -F-completion och anropar funktionen.
// Väntat: Exists, funktionen "_footool", flaggorna [--alpha --beta].
func TestProbeBashExisting(t *testing.T) {
	setupBashHome(t, `
_footool() { COMPREPLY=(--alpha --beta plain-word); }
complete -F _footool footool
`)

	res, err := Probe("bash", "footool", 5*time.Second)
	require.NoError(t, err)
	require.Equal(t, ProbeResult{Exists: true, Function: "_footool", Flags: []string{"--alpha", "--beta"}, FlagsKnown: true}, res)
}

// K7.3: Kommando utan completion i bash ger "finns inte".
// Väntat: Exists=false utan fel.
func TestProbeBashMissing(t *testing.T) {
	setupBashHome(t, "")

	res, err := Probe("bash", "no-such-tool-xyz", 5*time.Second)
	require.NoError(t, err)
	require.False(t, res.Exists)
}
