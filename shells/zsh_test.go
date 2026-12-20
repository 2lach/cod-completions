package shells

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// zshStubs ersätter compadd (som bara fungerar i en riktig completion-widget) med en
// funktion som skriver ut träffarna och räknar upp compstate[nmatches] som zsh gör.
const zshStubs = `
typeset -A compstate
compstate[nmatches]=0
compadd() {
	local -a a; a=("$@")
	local -i i=${a[(i)--]}
	local d=${a[(i)-d]}
	(( compstate[nmatches] += ${#a} - i ))
	print -r -- "MATCH: ${a[i+1,-1]}"
	if (( d < i )) ; then print -rl -- "${(@P)a[d+1]}" ; fi
}
_sys_full() { compadd -- --sys }
_sys_empty() { return 1 }
compdef _sys_full full
compdef _sys_empty empty
`

// K2.3: cods zsh-completion visar descriptions i menyn via `compadd -d`.
// Väntat: flaggorna --alpha och --beta läggs till; menytexten blir
// "--alpha  -- Alpha flag" och "--beta" (ingen description, inget suffix).
func TestZshMenuShowsDescriptions(t *testing.T) {
	out := runShellScript(t, "zsh", zshStubs+`
words=(tool -); CURRENT=2
__cod_complete_zsh
`)
	require.Equal(t, "MATCH: --alpha --beta\n--alpha  -- Alpha flag\n--beta\n", out)
}

// K8.2: I fallback-läge registreras cod som omslag när systemet har en completion,
// och direkt när det saknas.
// Väntat: full/empty får __cod_complete_fallback_zsh, none får __cod_complete_zsh.
func TestZshFallbackRegistration(t *testing.T) {
	out := runShellScript(t, "zsh", zshStubs+`
__cod_add_completions full fallback
__cod_add_completions empty fallback
__cod_add_completions none fallback
print -r -- "${_comps[full]} ${_comps[empty]} ${_comps[none]}"
`)
	require.Equal(t, "__cod_complete_fallback_zsh __cod_complete_fallback_zsh __cod_complete_zsh\n", out)
}

// K8.2: fallback använder systemets completion först.
// Väntat: bara systemets "--sys" läggs till; cods flaggor används inte.
func TestZshFallbackUsesSystemFirst(t *testing.T) {
	out := runShellScript(t, "zsh", zshStubs+`
__cod_add_completions full fallback
words=(full -); CURRENT=2
${_comps[full]}
`)
	require.Equal(t, "MATCH: --sys\n", out)
}

// K8.2: fallback använder cod när systemets completion inte gav några träffar.
// Väntat: cods "--alpha --beta" läggs till.
func TestZshFallbackUsesCodWhenSystemEmpty(t *testing.T) {
	out := runShellScript(t, "zsh", zshStubs+`
__cod_add_completions empty fallback
words=(empty -); CURRENT=2
${_comps[empty]}
`)
	require.True(t, strings.HasPrefix(out, "MATCH: --alpha --beta\n"), out)
}

// K8.3: override ersätter systemets completion med cods.
// Väntat: _comps[full] blir __cod_complete_zsh och ger cods flaggor, inte "--sys".
func TestZshOverride(t *testing.T) {
	out := runShellScript(t, "zsh", zshStubs+`
__cod_add_completions full override
print -r -- "${_comps[full]}"
words=(full -); CURRENT=2
${_comps[full]}
`)
	require.True(t, strings.HasPrefix(out, "__cod_complete_zsh\nMATCH: --alpha --beta\n"), out)
}

// K8.4: När cod avregistreras återställs systemets completion; utan system tas den bort.
// Upprepad clear+add (som poll-updates gör) ska inte tappa bort originalet.
// Väntat: full återfår _sys_full efter override + clear + add + clear; none saknar completion.
func TestZshClearRestoresSystem(t *testing.T) {
	out := runShellScript(t, "zsh", zshStubs+`
__cod_add_completions full override
__cod_add_completions full override
__cod_clear_completions full
__cod_add_completions full fallback
__cod_clear_completions full
__cod_add_completions none fallback
__cod_clear_completions none
print -r -- "full=${_comps[full]} none=${_comps[none]}"
`)
	require.Equal(t, "full=_sys_full none=\n", out)
}
