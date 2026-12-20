package test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// K10.4, K10.5: `cod ignore add/list/remove` fungerar mot config-filen tur och retur.
// Väntat: add lägger till regeln (andra add säger "already exists"), list visar den,
// remove tar bort den, och ny remove ger felet "no ignore rule for ...".
func TestIgnoreCommandsRoundTrip(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	require.Contains(t, wb.RunCodCmd("ignore", "add", "/opt/bin/ag"), "added ignore rule for /opt/bin/ag")
	require.Contains(t, wb.RunCodCmd("ignore", "add", "/opt/bin/ag"), "already exists")
	require.Equal(t, "/opt/bin/ag\n", wb.RunCodCmd("ignore", "list"))

	require.Contains(t, wb.RunCodCmd("ignore", "remove", "/opt/bin/ag"), "removed ignore rule")
	require.Equal(t, "", wb.RunCodCmd("ignore", "list"))

	out, err := wb.UncheckedRunCodCmd("ignore", "remove", "/opt/bin/ag")
	require.Error(t, err)
	require.Contains(t, out, "no ignore rule for /opt/bin/ag")
}

// K10.6, K9.4: Daemonen läser om config när filen ändras, utan omstart.
// Utan regel vill cod fråga (och misslyckas eftersom stdin inte är en terminal).
// Efter `cod ignore add` ignoreras kommandot direkt av den redan körande daemonen.
// Väntat: första postexec ger felet om användarinteraktion, andra lyckas tyst och inget lärs in.
func TestDaemonReloadsConfig(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "bash")

	out, err := wb.UncheckedRunCodCmd("api", "postexec", "--", shellPid, "binaries/cat.py --help")
	require.Error(t, err)
	require.Contains(t, out, "require user interaction")

	abs, err := filepath.Abs("binaries/cat.py")
	require.NoError(t, err)
	wb.RunCodCmd("ignore", "add", abs)

	require.Equal(t, "", wb.RunCodCmd("api", "postexec", "--", shellPid, "binaries/cat.py --help"))
	require.Equal(t, "", wb.RunCodCmd("list", "--format", "plain"))
}

// K10.6: A config that cannot be parsed is logged and the last valid one stays in use.
// Expected: after the config is broken, postexec is still ignored silently and nothing is learned.
func TestDaemonKeepsLastValidConfig(t *testing.T) {
	wb := SetupWorkbench(t)
	defer wb.Close()

	shellPid := strconv.Itoa(wb.LaunchFakeShell())
	wb.RunCodCmd("init", shellPid, "bash")

	abs, err := filepath.Abs("binaries/cat.py")
	require.NoError(t, err)
	wb.RunCodCmd("ignore", "add", abs)
	require.Equal(t, "", wb.RunCodCmd("api", "postexec", "--", shellPid, "binaries/cat.py --help"))

	require.NoError(t, os.WriteFile(wb.ConfigFile(), []byte("[[rule]\nthis is not toml\n"), 0644))

	require.Equal(t, "", wb.RunCodCmd("api", "postexec", "--", shellPid, "binaries/cat.py --help"))
	require.Equal(t, "", wb.RunCodCmd("list", "--format", "plain"))
}