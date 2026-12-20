package main

import (
	"fmt"
	"strings"

	"github.com/dim-an/cod/datastore"
	"github.com/dim-an/cod/shells"
)

type choice struct {
	key  rune
	text string
}

// renderPrompt builds the one-line prompt and the help text shown on '?' from the same choices.
func renderPrompt(question string, choices []choice) (short, help string) {
	keys := ""
	var b strings.Builder
	b.WriteString("\n")
	for _, c := range choices {
		keys += string(c.key)
		fmt.Fprintf(&b, " %c => %s\n", c.key, c.text)
	}
	b.WriteString(" ? => show this help\n")
	b.WriteString(" \n")
	b.WriteString(" You can setup rules in cod config file. Check:\n")
	b.WriteString("   $ cod example-config\n")
	b.WriteString(" \n")
	b.WriteString(" > ")
	short = fmt.Sprintf("%s [%s?] > ", question, keys)
	return short, b.String()
}

func askChoice(ui UI, question string, choices []choice) (rune, error) {
	short, help := renderPrompt(question, choices)
	keys := "?"
	for _, c := range choices {
		keys += string(c.key)
	}
	fmt.Print(ui.Styled("green", short))
	for {
		r, err := ui.GetKeystroke(keys)
		if err != nil {
			return 0, err
		}
		if r != '?' {
			return r, nil
		}
		fmt.Print(ui.Styled("green", help))
	}
}

func learnChoices(hasSystemCompletion bool, executable string) []choice {
	if !hasSystemCompletion {
		return []choice{
			{'y', "Yes, learn completions and enable autoupdates for this command"},
			{'n', "Not now"},
		}
	}
	return []choice{
		{'1', fmt.Sprintf("Don't learn and never ask again (ignore rule in config; undo: cod ignore remove %s)", executable)},
		{'2', "Learn as fallback (used only when the system completion gives nothing)"},
		{'3', "Learn and use instead of the system completion"},
		{'n', "Not now"},
	}
}

func flagsOf(completions []datastore.Completion) []string {
	seen := map[string]bool{}
	var flags []string
	for _, c := range completions {
		if strings.HasPrefix(c.Flag, "-") && !seen[c.Flag] {
			seen[c.Flag] = true
			flags = append(flags, c.Flag)
		}
	}
	return flags
}

// coverageLine compares the flags of the system completion with the flags cod parsed.
func coverageLine(name string, probe shells.ProbeResult, codFlags []string) string {
	if !probe.FlagsKnown {
		return fmt.Sprintf("%s already has completions (system: %s); cod found %d flags.",
			name, probe.Function, len(codFlags))
	}
	system := map[string]bool{}
	for _, f := range probe.Flags {
		system[f] = true
	}
	overlap := 0
	for _, f := range codFlags {
		if system[f] {
			overlap++
		}
	}
	return fmt.Sprintf("%s already has completions (system: %s): %d flags, cod found %d, %d overlap.",
		name, probe.Function, len(probe.Flags), len(codFlags), overlap)
}
