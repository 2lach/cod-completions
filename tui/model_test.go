package tui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeBackend struct {
	items   []Item
	rules   []string
	removed []int64
	updated []int64
}

func (f *fakeBackend) ListCommands() ([]Item, error)      { return f.items, nil }
func (f *fakeBackend) ListIgnoreRules() ([]string, error) { return f.rules, nil }
func (f *fakeBackend) UpdateCommand(id int64) error       { f.updated = append(f.updated, id); return nil }
func (f *fakeBackend) RemoveCommand(id int64) error {
	f.removed = append(f.removed, id)
	var keep []Item
	for _, it := range f.items {
		if it.ID != id {
			keep = append(keep, it)
		}
	}
	f.items = keep
	return nil
}
func (f *fakeBackend) RemoveIgnoreRule(executable string) error {
	var keep []string
	for _, r := range f.rules {
		if r != executable {
			keep = append(keep, r)
		}
	}
	f.rules = keep
	return nil
}

func newFake() *fakeBackend {
	return &fakeBackend{
		items: []Item{
			{ID: 1, Name: "ag", Mode: "fallback", Completions: []string{"--all  all files", "--case"}, Described: 1},
			{ID: 2, Name: "git commit", Mode: "override", Completions: []string{"--amend"}},
			{ID: 3, Name: "npm", Mode: "fallback"},
		},
		rules: []string{"/usr/bin/ls", "vim"},
	}
}

// press skickar tangenttryck till modellen och returnerar om sista tangenten avslutade vyn.
func press(m *Model, keys ...string) (quit bool) {
	for _, k := range keys {
		quit = m.HandleKey(k)
	}
	return quit
}

// K5.6: Råa terminalbytes översätts till tangentnamn utan riktig terminal.
// Väntat: pilar, Enter, Esc, Tab, Backspace, Ctrl+C och vanliga tecken (även å) känns igen;
// okända escape-sekvenser (vänsterpil) ignoreras.
func TestParseKeys(t *testing.T) {
	require.Equal(t,
		[]string{"up", "down", "enter", "tab", "backspace", "ctrl+c", "a", "å", "esc"},
		parseKeys([]byte("\x1b[A\x1b[B\r\t\x7f\x03a\x1b[Då\x1b")))
}

// K5.1: Startvyn listar inlärda kommandon med kort namn och antal completions/described.
// Väntat: alla tre kommandon syns och markören står på första.
func TestTuiListsCommands(t *testing.T) {
	m := New(newFake())
	view := m.View()
	require.Contains(t, view, "> 1    ag")
	require.Contains(t, view, "git commit")
	require.Contains(t, view, "npm")
	require.Contains(t, view, "2 completions")
}

// K5.2: "/" filtrerar på namn (skiftlägesokänsligt) och Enter visar detaljer för träffen;
// Esc går tillbaka.
// Väntat: bara "git commit" syns efter filtret "GIT"; detaljvyn visar läge och completion.
func TestTuiFilter(t *testing.T) {
	m := New(newFake())
	press(m, "/", "G", "I", "T", "enter")
	view := m.View()
	require.Contains(t, view, "filter: GIT")
	require.Contains(t, view, "git commit")
	require.NotContains(t, view, " ag ")
	require.NotContains(t, view, "npm")

	press(m, "enter")
	require.Contains(t, m.View(), "git commit (id 2, mode override)")
	require.Contains(t, m.View(), "--amend")

	press(m, "esc")
	require.Contains(t, m.View(), "learned commands")
}

// K5.3: "d" tar bara bort efter bekräftelse med "y"; annan tangent avbryter.
// Väntat: "n" lämnar listan orörd, "y" anropar RemoveCommand(2) och listan uppdateras.
func TestTuiDeleteRequiresConfirm(t *testing.T) {
	f := newFake()
	m := New(f)
	press(m, "down", "d")
	require.Contains(t, m.View(), "Remove git commit (id 2)? [y/n]")

	press(m, "n")
	require.Empty(t, f.removed)
	require.Contains(t, m.View(), "cancelled")

	press(m, "d", "y")
	require.Equal(t, []int64{2}, f.removed)
	require.NotContains(t, m.View(), "git commit")
}

// K5.3: "u" uppdaterar markerat kommando.
// Väntat: UpdateCommand(1) anropas och meddelandet "updated ag" visas.
func TestTuiUpdate(t *testing.T) {
	f := newFake()
	m := New(f)
	press(m, "u")
	require.Equal(t, []int64{1}, f.updated)
	require.Contains(t, m.View(), "updated ag")
}

// K5.4: Tab växlar till ignore-listan; där tar "d" + "y" bort markerad regel.
// Väntat: listan visar båda reglerna; efter borttag finns bara "vim" kvar; Tab går tillbaka.
func TestTuiSwitchToIgnoreList(t *testing.T) {
	f := newFake()
	m := New(f)
	press(m, "tab")
	view := m.View()
	require.Contains(t, view, "ignore rules")
	require.Contains(t, view, "> /usr/bin/ls")

	press(m, "d")
	require.Contains(t, m.View(), "Remove ignore rule for /usr/bin/ls? [y/n]")
	press(m, "y")
	require.Equal(t, []string{"vim"}, f.rules)
	require.False(t, strings.Contains(m.View(), "/usr/bin/ls"))

	press(m, "tab")
	require.Contains(t, m.View(), "learned commands")
}

// K5.5: "q" och Ctrl+C avslutar utan sidoeffekter.
// Väntat: båda avslutar vyn och inga backend-anrop har gjorts.
func TestTuiQuit(t *testing.T) {
	f := newFake()
	require.True(t, press(New(f), "q"))
	require.True(t, press(New(f), "ctrl+c"))
	require.Empty(t, f.removed)
	require.Empty(t, f.updated)
}
