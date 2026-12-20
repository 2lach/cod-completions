package main

import (
	"testing"

	"github.com/dim-an/cod/shells"
	"github.com/stretchr/testify/require"
)

// K4.1: Prompten och hjälptexten byggs från samma lista med val.
// Väntat: tangenterna listas i prompten ("[ab?]") och varje val finns som rad i hjälpen.
func TestRenderPromptFromChoices(t *testing.T) {
	short, help := renderPrompt("question?", []choice{{'a', "Alpha"}, {'b', "Beta"}})
	require.Equal(t, "question? [ab?] > ", short)
	require.Contains(t, help, " a => Alpha\n")
	require.Contains(t, help, " b => Beta\n")
	require.Contains(t, help, " ? => show this help\n")
	require.Contains(t, help, "$ cod example-config\n")
}

// K9.1: Utan systemcompletion är valen som tidigare: y och n.
// Väntat: tangenterna "yn".
func TestLearnChoicesWithoutSystem(t *testing.T) {
	require.Equal(t, "yn", choiceKeysForTest(learnChoices(false, "/bin/ag")))
}

// K9.3: Med systemcompletion finns tre val plus "inte nu"; val 1 visar hur det ångras.
// Väntat: tangenterna "123n" och att texten för 1 innehåller "cod ignore remove /bin/ag".
func TestLearnChoicesWithSystem(t *testing.T) {
	choices := learnChoices(true, "/bin/ag")
	require.Equal(t, "123n", choiceKeysForTest(choices))
	require.Contains(t, choices[0].text, "cod ignore remove /bin/ag")
	require.Contains(t, choices[1].text, "fallback")
	require.Contains(t, choices[2].text, "instead of the system completion")
}

func choiceKeysForTest(choices []choice) string {
	keys := ""
	for _, c := range choices {
		keys += string(c.key)
	}
	return keys
}

// K7.6, K9.2: Täckningsraden jämför systemets och cods flaggor.
// Väntat: 3 systemflaggor, 2 från cod, 1 överlapp; vid okänd täckning bara cods antal.
func TestCoverageLine(t *testing.T) {
	probe := shells.ProbeResult{Exists: true, Function: "_ag", Flags: []string{"--a", "--b", "--c"}, FlagsKnown: true}
	require.Equal(t,
		"ag already has completions (system: _ag): 3 flags, cod found 2, 1 overlap.",
		coverageLine("ag", probe, []string{"--a", "--x"}))

	probe.FlagsKnown = false
	require.Equal(t,
		"ag already has completions (system: _ag); cod found 2 flags.",
		coverageLine("ag", probe, []string{"--a", "--x"}))
}

// K4.2: Färg används bara när den är påslagen (terminal och inget NO_COLOR).
// Väntat: med färg omges texten av ANSI-koder, utan färg är den oförändrad.
func TestStyledRespectsNoColor(t *testing.T) {
	require.Equal(t, "\033[33mhi\033[0m", styled("yellow", "hi", true))
	require.Equal(t, "hi", styled("yellow", "hi", false))

	t.Setenv("NO_COLOR", "1")
	require.Equal(t, "hi", TerminalUI(0).Styled("green", "hi"))
}
