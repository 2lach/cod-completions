// Copyright 2020-2021 Dmitry Ermolov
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

package shells

import (
	"fmt"
	"path/filepath"

	"github.com/dim-an/cod/datastore"
)

type ShellScriptGenerator interface {
	GetPreamble() []string
	GenerateCompletions(executablePath string, mode datastore.Mode) []string
	ResetCommand(executablePath string) []string
}

func NewShellScriptGenerator(shell string, codBinary string) (ShellScriptGenerator, error) {
	switch shell {
	case "bash":
		return &Bash{
			codBinary,
		}, nil
	case "zsh":
		return &Zsh{
			codBinary,
		}, nil
	default:
		return nil, fmt.Errorf("unknown shell: %v", shell)
	}
}

//
// Zsh
//

type Zsh struct {
	codCommandPath string
}

func (z *Zsh) GetPreamble() (script []string) {
	codBinaryVar := "__COD_BINARY=" + quoteArg(z.codCommandPath)
	scriptText := `

if ! whence -w compdef &> /dev/null ; then
	echo 'cod: Completion system is not initialized.' >&2
	echo 'cod: You need to call "compinit" before initializing cod.' >&2
	echo 'cod: Check: https://zsh.sourceforge.io/Doc/Release/Completion-System.html' >&2
	return
fi

__cod_recent_command_zsh=

function __cod_preexec_zsh() {
    __cod_recent_command_zsh="$3"
}

function __cod_postexec_zsh() {
    if [[ "$?" == 0 ]] && [[ -n $__cod_recent_command_zsh ]] ; then
        command $__COD_BINARY api postexec -- $$ "$__cod_recent_command_zsh"
        source <(command $__COD_BINARY api poll-updates -- $$)
    fi

    return "$old_exit_code"
}

# Completion function the system had before cod registered itself, per command name.
typeset -gA __cod_orig_comps

# $1: command name, $2: mode (fallback|override)
function __cod_add_completions() {
	local name="$1" mode="$2" current="${_comps[$1]}"
	if [[ "$current" == __cod_* ]] ; then
		current="${__cod_orig_comps[$name]}"
	fi
	__cod_orig_comps[$name]="$current"
	if [[ -z "$current" || "$mode" == override ]] ; then
		compdef __cod_complete_zsh "$name"
	else
		compdef __cod_complete_fallback_zsh "$name"
	fi
}

# Removes cod completion and restores the system completion if there was one.
function __cod_clear_completions() {
	local name="$1"
	if [[ "${_comps[$name]}" == __cod_* ]] ; then
		if [[ -n "${__cod_orig_comps[$name]}" ]] ; then
			compdef "${__cod_orig_comps[$name]}" "$name"
		else
			compdef -d "$name"
		fi
	fi
	unset "__cod_orig_comps[$name]"
}

# System completion first; cod only when the system produced no matches.
function __cod_complete_fallback_zsh() {
	local orig="${__cod_orig_comps[${words[1]:t}]}"
	local -i before="${compstate[nmatches]}"
	if [[ -n "$orig" ]] ; then
		"$orig" "$@"
	fi
	if (( ${compstate[nmatches]} > before )) ; then
		return 0
	fi
	__cod_complete_zsh "$@"
}

function __cod_complete_zsh() {
	local line flag desc
	local -a cs flags descs
	cs=("${(@f)$(command $__COD_BINARY api complete-words --descriptions -- $$ "$(($CURRENT - 1))" "${words[@]}" 2> /dev/null)}")
	for line in "${cs[@]}" ; do
		[[ -z "$line" ]] && continue
		flag="${line%%$'\t'*}"
		desc="${line#*$'\t'}"
		flags+=("$flag")
		if [[ -n "$desc" && "$desc" != "$line" ]] ; then
			descs+=("$flag  -- $desc")
		else
			descs+=("$flag")
		fi
	done
	if (( ${#flags} )) ; then
		compadd -l -d descs -- "${flags[@]}"
	fi
	_path_files
}
precmd_functions+=("__cod_postexec_zsh")
preexec_functions+=("__cod_preexec_zsh")

command $__COD_BINARY api attach -- $$ zsh
`

	script = []string{
		codBinaryVar,
		scriptText,
	}
	return
}

func (z *Zsh) GenerateCompletions(executablePath string, mode datastore.Mode) (script []string) {
	return addCompletionsCommand(executablePath, mode)
}

func addCompletionsCommand(executablePath string, mode datastore.Mode) []string {
	if mode == "" {
		mode = datastore.ModeFallback
	}
	return []string{
		fmt.Sprintf(
			"__cod_add_completions %v %v",
			quoteArg(filepath.Base(executablePath)),
			quoteArg(string(mode)),
		),
	}
}

func (z *Zsh) ResetCommand(executablePath string) (script []string) {
	script = []string{
		fmt.Sprintf("__cod_clear_completions %v", quoteArg(filepath.Base(executablePath))),
	}
	return
}

//
// Bash
//

type Bash struct {
	codCommandPath string
}

func (b *Bash) GenerateCompletions(executablePath string, mode datastore.Mode) (lines []string) {
	return addCompletionsCommand(executablePath, mode)
}

func (b *Bash) ResetCommand(executablePath string) (lines []string) {
	lines = []string{
		fmt.Sprintf("__cod_clear_completions %v", quoteArg(filepath.Base(executablePath))),
	}
	return
}

func (b *Bash) GetPreamble() (lines []string) {
	codBinaryVar := fmt.Sprintf("__COD_BINARY=%v", quoteArg(b.codCommandPath))
	scriptText := `
cod_enable_trace=${cod_enable_trace-false}

__cod_ref_count=0
function __cod_ref_trace() {
	if [ "$((__cod_ref_count))" -eq 0 ] ; then
		echo "--> inside: ${FUNCNAME[@]}" >&2
		set -x
	fi
    : $((__cod_ref_count++))
}

function __cod_unref_trace() {
	: $((__cod_ref_count--))
	if [ "$__cod_ref_count" -eq 0 ] ; then
		set +x
	fi
}

# 'complete -p' line the system had before cod registered itself, per command name.
declare -gA __cod_orig_specs

# $1: command name, $2: mode (fallback|override)
function __cod_add_completions() {
	$cod_enable_trace && __cod_ref_trace

	local name="$1" mode="$2" spec
	# bash-completion loads completions lazily; load now so an existing one can be detected.
	if declare -F __load_completion > /dev/null ; then
		__load_completion "$name" > /dev/null 2>&1
	fi
	spec=$(complete -p "$name" 2> /dev/null)
	if [[ "$spec" == *" -F __cod_complete_"* ]] ; then
		spec="${__cod_orig_specs[$name]}"
	fi

	if [[ -n "$spec" && ! "$spec" =~ \ -F\  ]] ; then
		# Only function based ('-F') system completions can be combined with cod; keep the system one.
		$cod_enable_trace && __cod_unref_trace
		return 0
	fi

	__cod_orig_specs[$name]="$spec"
	if [[ -z "$spec" || "$mode" == override ]] ; then
		complete -o filenames -o bashdefault -F __cod_complete_bash "$name"
	else
		complete -o filenames -o bashdefault -F __cod_complete_fallback_bash "$name"
	fi

	$cod_enable_trace && __cod_unref_trace
	return 0
}

# Removes cod completion and restores the system completion if there was one.
function __cod_clear_completions() {
	$cod_enable_trace && __cod_ref_trace

	local name="$1"
	if [[ "$(complete -p "$name" 2> /dev/null)" == *" -F __cod_complete_"* ]] ; then
		if [[ -n "${__cod_orig_specs[$name]}" ]] ; then
			eval "${__cod_orig_specs[$name]}"
		else
			local TO_KEEP
			TO_KEEP=$(complete -p | command $__COD_BINARY api bash-clean-completions -- "$name")
			eval "$TO_KEEP"
		fi
	fi
	unset "__cod_orig_specs[$name]"

	$cod_enable_trace && __cod_unref_trace
	return 0
}

# System completion first; cod only when the system produced no candidates.
function __cod_complete_fallback_bash() {
	local spec="${__cod_orig_specs[${1##*/}]}"
	COMPREPLY=()
	if [[ "$spec" =~ \ -F\ ([^ ]+) ]] ; then
		"${BASH_REMATCH[1]}" "$@"
	fi
	if [ "${#COMPREPLY[@]}" -gt 0 ] ; then
		return 0
	fi
	__cod_complete_bash "$@"
}

function __cod_complete_bash() {
	$cod_enable_trace && __cod_ref_trace

	# First we want to get file completions.

	local FILTEROPT
	if [ -z "$2" ] ; then
		# If user trying to complete empty string we want to filter out dot files.
		FILTEROPT='.*'
	fi

	local FILE_COMPLETIONS
	local COD_COMPLETIONS
	# Generate file completions
	readarray -t FILE_COMPLETIONS < <(compgen -f -X "$FILTEROPT" -- "$2")

	# Generate cod completions.
	readarray -t COD_COMPLETIONS < <(command $__COD_BINARY api complete-words -- $$ "$COMP_CWORD" "${COMP_WORDS[@]}" 2> /dev/null)

	COMPREPLY=("${FILE_COMPLETIONS[@]}" "${COD_COMPLETIONS[@]}")

	local NAME
	local ONLY_EQ=true
	# Now we don't want bash to add trailing space for options that end with '='
	for NAME in "${COD_COMPLETIONS[@]}" ; do
		if [ "${NAME: -1}" != "=" ] ; then
			ONLY_EQ=false
			break
		fi
	done

	if $ONLY_EQ ; then
		compopt -o nospace
	fi

	$cod_enable_trace && __cod_unref_trace
	return 0
}

__cod_postexec_bash_prev_index=
__cod_postexec_bash_first_invocation=1

function __cod_postexec_bash() {
	local old_exit_code="$?"

	$cod_enable_trace && __cod_ref_trace

	while true ; do
		local fc_out command index
		read -ra fc_out <<< $(fc -l -0)

		if [ ${#fc_out[@]} = 0 ] ; then
			break
		fi

		index=${fc_out[0]}

		if [ "$old_exit_code" != 0 ] ; then
			break
		fi

		if [ "$index" = "$__cod_postexec_bash_prev_index" ]; then
			break
		fi
		__cod_postexec_bash_prev_index=$index

		if [ "$__cod_postexec_bash_first_invocation" ] ; then
			__cod_postexec_bash_first_invocation=
			break
		fi

		if [ $? -ne "0" ] ; then
			break
		fi

		command="${fc_out[@]:1}"
		command $__COD_BINARY api postexec -- $$ "$command"
		source <(command $__COD_BINARY api poll-updates -- $$)
		break
	done

	$cod_enable_trace && __cod_unref_trace
	return $old_exit_code
}

PROMPT_COMMAND="__cod_postexec_bash;$PROMPT_COMMAND"
`
	lines = []string{
		codBinaryVar,
		scriptText,
	}
	return
}
