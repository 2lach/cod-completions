// Package tui implements `cod tui`, a full screen view of learned commands and ignore rules.
package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Item struct {
	ID          int64
	Name        string
	Description string
	Mode        string
	// Completions are "flag  description" lines shown in the detail view.
	Completions []string
	Described   int
}

// Backend is what the view needs from cod; the real one talks to the daemon and config file.
type Backend interface {
	ListCommands() ([]Item, error)
	RemoveCommand(id int64) error
	UpdateCommand(id int64) error
	ListIgnoreRules() ([]string, error)
	RemoveIgnoreRule(executable string) error
}

type view int

const (
	viewCommands view = iota
	viewDetails
	viewIgnore
)

type Model struct {
	backend Backend

	view      view
	items     []Item
	rules     []string
	cursor    int
	scroll    int
	filter    string
	filtering bool
	// confirm is the question shown while waiting for y/n; empty if none.
	confirm   string
	onConfirm func() error
	message   string
	height    int
}

func New(backend Backend) *Model {
	m := &Model{backend: backend, height: 24}
	m.reload()
	return m
}

func (m *Model) reload() {
	var err error
	m.items, err = m.backend.ListCommands()
	if err == nil {
		m.rules, err = m.backend.ListIgnoreRules()
	}
	if err != nil {
		m.message = "error: " + err.Error()
	}
	if n := m.listLen(); m.cursor >= n {
		m.cursor = max(n-1, 0)
	}
}

// visible returns the commands matching the filter.
func (m *Model) visible() []Item {
	if m.filter == "" {
		return m.items
	}
	var res []Item
	for _, it := range m.items {
		if strings.Contains(strings.ToLower(it.Name), strings.ToLower(m.filter)) {
			res = append(res, it)
		}
	}
	return res
}

func (m *Model) listLen() int {
	if m.view == viewIgnore {
		return len(m.rules)
	}
	return len(m.visible())
}

// HandleKey handles one key ("up", "down", "enter", "esc", "tab", "backspace",
// "ctrl+c" or a single character) and reports whether the view should quit.
func (m *Model) HandleKey(key string) (quit bool) {
	if key == "ctrl+c" {
		return true
	}
	if m.confirm != "" {
		if key == "y" {
			if err := m.onConfirm(); err != nil {
				m.message = "error: " + err.Error()
			} else {
				m.message = "done"
			}
			m.reload()
		} else {
			m.message = "cancelled"
		}
		m.confirm, m.onConfirm = "", nil
		return false
	}
	if m.filtering {
		switch key {
		case "enter", "esc":
			m.filtering = false
		case "backspace":
			if _, size := utf8.DecodeLastRuneInString(m.filter); size > 0 {
				m.filter = m.filter[:len(m.filter)-size]
			}
		default:
			if utf8.RuneCountInString(key) == 1 {
				m.filter += key
			}
		}
		m.cursor = 0
		return false
	}

	m.message = ""
	switch key {
	case "q":
		return true
	case "up", "k":
		if m.view == viewDetails {
			m.scroll = max(m.scroll-1, 0)
		} else if m.cursor > 0 {
			m.cursor--
		}
		return false
	case "down", "j":
		if m.view == viewDetails {
			if items := m.visible(); m.cursor < len(items) && m.scroll < len(items[m.cursor].Completions)-1 {
				m.scroll++
			}
		} else if m.cursor < m.listLen()-1 {
			m.cursor++
		}
		return false
	case "tab":
		if m.view == viewIgnore {
			m.view = viewCommands
		} else {
			m.view = viewIgnore
		}
		m.cursor = 0
		return false
	case "esc":
		m.view = viewCommands
		return false
	}

	switch m.view {
	case viewCommands:
		m.commandKey(key)
	case viewIgnore:
		if key == "d" && m.cursor < len(m.rules) {
			rule := m.rules[m.cursor]
			m.ask(fmt.Sprintf("Remove ignore rule for %s? [y/n]", rule), func() error {
				return m.backend.RemoveIgnoreRule(rule)
			})
		}
	}
	return false
}

func (m *Model) commandKey(key string) {
	if key == "/" {
		m.filtering = true
		return
	}
	items := m.visible()
	if m.cursor >= len(items) {
		return
	}
	item := items[m.cursor]
	switch key {
	case "enter":
		m.view = viewDetails
		m.scroll = 0
	case "d":
		m.ask(fmt.Sprintf("Remove %s (id %d)? [y/n]", item.Name, item.ID), func() error {
			return m.backend.RemoveCommand(item.ID)
		})
	case "u":
		if err := m.backend.UpdateCommand(item.ID); err != nil {
			m.message = "error: " + err.Error()
		} else {
			m.message = "updated " + item.Name
		}
		m.reload()
	}
}

func (m *Model) ask(question string, action func() error) {
	m.confirm = question
	m.onConfirm = action
}

func (m *Model) View() string {
	var b strings.Builder
	switch m.view {
	case viewCommands:
		b.WriteString("cod: learned commands   [/] filter  [enter] details  [d] remove  [u] update  [tab] ignore rules  [q] quit\n")
		if m.filter != "" || m.filtering {
			fmt.Fprintf(&b, "filter: %s\n", m.filter)
		}
		b.WriteString("\n")
		for i, it := range m.visible() {
			fmt.Fprintf(&b, "%s %-4d %-24s %5d completions  %5d described\n",
				m.marker(i), it.ID, it.Name, len(it.Completions), it.Described)
		}
	case viewDetails:
		items := m.visible()
		if m.cursor < len(items) {
			it := items[m.cursor]
			fmt.Fprintf(&b, "%s (id %d, mode %s)   [esc] back  [q] quit\n%s\n\n", it.Name, it.ID, it.Mode, it.Description)
			lines := it.Completions[min(m.scroll, len(it.Completions)):]
			if limit := m.height - 4; limit > 0 && len(lines) > limit {
				lines = lines[:limit]
			}
			for _, l := range lines {
				b.WriteString("  " + l + "\n")
			}
		}
	case viewIgnore:
		b.WriteString("cod: ignore rules   [d] remove  [tab] commands  [q] quit\n\n")
		for i, r := range m.rules {
			fmt.Fprintf(&b, "%s %s\n", m.marker(i), r)
		}
	}
	if m.confirm != "" {
		b.WriteString("\n" + m.confirm + "\n")
	} else if m.message != "" {
		b.WriteString("\n" + m.message + "\n")
	}
	return b.String()
}

func (m *Model) marker(i int) string {
	if i == m.cursor {
		return ">"
	}
	return " "
}
