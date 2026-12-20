package shells

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// K0.2: fish-stödet är borttaget.
// Väntat: NewShellScriptGenerator("fish") ger felet "unknown shell: fish",
// medan bash och zsh fortfarande stöds.
func TestNewShellScriptGeneratorRejectsFish(t *testing.T) {
	_, err := NewShellScriptGenerator("fish", "cod")
	require.EqualError(t, err, "unknown shell: fish")

	for _, shell := range []string{"bash", "zsh"} {
		_, err = NewShellScriptGenerator(shell, "cod")
		require.NoError(t, err, shell)
	}
}
