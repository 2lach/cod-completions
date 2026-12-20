package shells

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const bashStubs = `
_sys_full() { COMPREPLY=(--sys); }
_sys_empty() { COMPREPLY=(); }
complete -F _sys_full full
complete -F _sys_empty empty
complete -W "a b" wordy
# Simulerar bash-completions lata laddning: completion för "lazy" finns först efter laddning.
__load_completion() { [[ "$1" == lazy ]] && complete -F _sys_full lazy; return 0; }
`

// K8.2, K8.7, K7.3: Registrering i bash per fall.
// Väntat: -F-completions (full, empty, lazy efter lat laddning) får fallback-omslaget,
// kommando utan completion (none) får cod direkt, och -W-completion (wordy) lämnas orörd.
func TestBashFallbackRegistration(t *testing.T) {
	out := runShellScript(t, "bash", bashStubs+`
for c in full empty none wordy lazy ; do __cod_add_completions "$c" fallback ; done
complete -p full empty none wordy lazy
`)
	require.Equal(t,
		"complete -o bashdefault -o filenames -F __cod_complete_fallback_bash full\n"+
			"complete -o bashdefault -o filenames -F __cod_complete_fallback_bash empty\n"+
			"complete -o bashdefault -o filenames -F __cod_complete_bash none\n"+
			"complete -W 'a b' wordy\n"+
			"complete -o bashdefault -o filenames -F __cod_complete_fallback_bash lazy\n",
		out)
}

// K8.2: fallback i bash använder systemets kandidater först och cods annars.
// Väntat: full ger "--sys"; empty ger cods "--alpha --beta".
func TestBashFallback(t *testing.T) {
	out := runShellScript(t, "bash", bashStubs+`
__cod_add_completions full fallback
__cod_add_completions empty fallback
COMP_WORDS=(full -); COMP_CWORD=1
__cod_complete_fallback_bash full - full
echo "full: ${COMPREPLY[*]}"
COMP_WORDS=(empty -); COMP_CWORD=1
__cod_complete_fallback_bash empty - empty 2> /dev/null
echo "empty: ${COMPREPLY[*]}"
`)
	require.Equal(t, "full: --sys\nempty: --alpha --beta\n", out)
}

// K8.3, K8.4: override ersätter systemets -F-completion och clear återställer den.
// Väntat: efter override pekar full på __cod_complete_bash; efter clear på _sys_full igen;
// none (utan system) tas bort helt.
func TestBashOverride(t *testing.T) {
	out := runShellScript(t, "bash", bashStubs+`
__cod_add_completions full override
complete -p full
__cod_clear_completions full
complete -p full
__cod_add_completions none override
__cod_clear_completions none
complete -p none 2> /dev/null || echo "none: removed"
`)
	require.Equal(t,
		"complete -o bashdefault -o filenames -F __cod_complete_bash full\n"+
			"complete -F _sys_full full\n"+
			"none: removed\n",
		out)
}
