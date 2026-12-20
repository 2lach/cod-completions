package shells

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ProbeEnv is set to 1 in shells started by Probe; `cod init` prints nothing when it is set.
const ProbeEnv = "COD_PROBE"

var bashFunctionRe = regexp.MustCompile(`^complete .*-F (\S+)`)

// ProbeResult describes a completion the system (not cod) has registered for a command.
type ProbeResult struct {
	// Exists is true if a system completion is registered.
	Exists bool
	// Function is the completion function (zsh) or the `complete -p` line (bash).
	Function string
	// Flags are the candidates starting with "-" for `<name> -<TAB>`.
	Flags []string
	// FlagsKnown is false if the candidates could not be collected (e.g. timeout).
	FlagsKnown bool
}

// Probe runs an interactive shell that loads the user's init files and checks
// whether the command name already has a completion and which flags it offers.
// On timeout the result contains whatever was found so far and an error.
func Probe(shell, name string, timeout time.Duration) (res ProbeResult, err error) {
	dir, err := os.MkdirTemp("", "cod-probe-")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()

	ctx, cancel := context.WithTimeout(context.Background(), timeout+time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch shell {
	case "zsh":
		setup := filepath.Join(dir, "setup.zsh")
		err = os.WriteFile(setup, []byte(zshProbeSetup), 0600)
		if err != nil {
			return
		}
		deadline := fmt.Sprintf("%.2f", timeout.Seconds())
		cmd = exec.CommandContext(ctx, "zsh", "-f", "-c", zshProbeDriver, "zsh", name, dir, deadline)
	case "bash":
		cmd = exec.CommandContext(ctx, "bash", "-i", "-c", bashProbeScript, "bash", name, dir)
	default:
		return res, fmt.Errorf("unknown shell: %v", shell)
	}
	cmd.Env = append(os.Environ(), ProbeEnv+"=1", "COD_PROBE_DIR="+dir, "COD_PROBE_NAME="+name)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	runErr := cmd.Run()

	function, functionErr := os.ReadFile(filepath.Join(dir, "function"))
	if functionErr != nil {
		return res, fmt.Errorf("probe did not finish (%v): %w", runErr, functionErr)
	}
	res.Function = strings.TrimSpace(string(function))
	res.Exists = res.Function != "" && !strings.Contains(res.Function, "__cod_")
	if !res.Exists {
		res.Function = ""
		return res, nil
	}
	if m := bashFunctionRe.FindStringSubmatch(res.Function); m != nil {
		res.Function = m[1]
	}

	if _, doneErr := os.Stat(filepath.Join(dir, "done")); doneErr != nil {
		return res, errors.New("could not collect flags of the system completion")
	}
	res.FlagsKnown = true
	res.Flags, err = readFlags(filepath.Join(dir, "hits"))
	return
}

func readFlags(path string) (flags []string, err error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	seen := map[string]bool{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		hit := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(hit, "-") && !seen[hit] {
			seen[hit] = true
			flags = append(flags, hit)
		}
	}
	sort.Strings(flags)
	return flags, scanner.Err()
}

// zshProbeDriver: $1 name, $2 probe dir, $3 timeout in seconds.
// Starts an interactive zsh in a pseudo terminal, sources the setup and presses TAB.
const zshProbeDriver = `
zmodload zsh/zpty zsh/datetime || exit 3
local name=$1 dir=$2 deadline=$(( EPOCHREALTIME + $3 ))
local junk
zpty cod_probe zsh -i
zpty -w cod_probe "source ${(q)dir}/setup.zsh"
zpty -w -n cod_probe "${name} -"$'\t'
while [[ ! -e $dir/done ]] && (( EPOCHREALTIME < deadline )) ; do
	# Drain output so the interactive shell never blocks on a full terminal buffer.
	zpty -r -t cod_probe junk 2> /dev/null || sleep 0.02
done
zpty -d cod_probe
`

// zshProbeSetup runs inside the interactive zsh after the user's .zshrc.
const zshProbeSetup = `
print -r -- "${_comps[$COD_PROBE_NAME]-}" > $COD_PROBE_DIR/function
bindkey '^I' complete-word
compadd() {
	local arg
	for arg in "$@" ; do
		[[ $arg == -- ]] && break
		if [[ $arg == -[OAD]* ]] ; then builtin compadd "$@" ; return ; fi
	done
	local -a __cod_hits
	builtin compadd -A __cod_hits "$@"
	(( ${#__cod_hits} )) && print -rl -- "${__cod_hits[@]}" >> $COD_PROBE_DIR/hits
	builtin compadd "$@"
}
__cod_probe_done() { : > $COD_PROBE_DIR/done }
comppostfuncs+=(__cod_probe_done)
`

// bashProbeScript: $1 name, $2 probe dir. Runs after the user's .bashrc (bash -i).
const bashProbeScript = `
name=$1 dir=$2
if declare -F __load_completion > /dev/null ; then
	__load_completion "$name" > /dev/null 2>&1
elif declare -F _completion_loader > /dev/null ; then
	_completion_loader "$name" > /dev/null 2>&1
fi
spec=$(complete -p "$name" 2> /dev/null)
printf '%s\n' "$spec" > "$dir/function"
if [[ "$spec" =~ \ -F\ ([^ ]+) && "$spec" != *" -F __cod_"* ]] ; then
	COMP_WORDS=("$name" -) COMP_CWORD=1 COMP_LINE="$name -" COMP_POINT=$(( ${#name} + 2 ))
	COMPREPLY=()
	"${BASH_REMATCH[1]}" "$name" - "$name" > /dev/null 2>&1
	printf '%s\n' "${COMPREPLY[@]}" > "$dir/hits"
	: > "$dir/done"
fi
`
