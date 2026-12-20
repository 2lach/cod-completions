package shells

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeCod ersätter cod-binären i shelltesterna:
//   - `api complete-words` svarar med två flaggor (med TAB-separerade descriptions
//     när --descriptions anges),
//   - `api bash-clean-completions <namn>` svarar med `complete -r <namn>`,
//   - allt annat (t.ex. `api attach`) gör ingenting.
const fakeCod = `#!/bin/sh
case " $* " in
  *" complete-words "*)
    case " $* " in
      *" --descriptions "*) printf -- '--alpha\tAlpha flag\n--beta\t\n' ;;
      *) printf -- '--alpha\n--beta\n' ;;
    esac ;;
  *" bash-clean-completions "*)
    for last; do :; done
    echo "complete -r $last" ;;
esac
`

// runShellScript kör cods init-preamble för shell i en riktig zsh/bash följt av body,
// och returnerar stdout. Shellen måste finnas i testmiljön (testet hoppas inte över).
func runShellScript(t *testing.T, shell string, body string) string {
	dir := t.TempDir()
	fake := filepath.Join(dir, "fake-cod")
	require.NoError(t, os.WriteFile(fake, []byte(fakeCod), 0755))

	gen, err := NewShellScriptGenerator(shell, fake)
	require.NoError(t, err)
	preamble := strings.Join(gen.GetPreamble(), "\n")

	var cmd *exec.Cmd
	switch shell {
	case "zsh":
		script := "autoload -U compinit && compinit -u -D\n" + preamble + "\n_path_files() { : }\n" + body
		cmd = exec.Command("zsh", "-f", "-c", script)
	case "bash":
		cmd = exec.Command("bash", "--norc", "--noprofile", "-c", preamble+"\n"+body)
	default:
		t.Fatalf("unknown shell %q", shell)
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+dir)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	require.NoError(t, err, "stdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	return stdout.String()
}
