package server

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dim-an/cod/datastore"
	"github.com/pelletier/go-toml"
)

const codRuleMarker = "# added by cod"

// ruleBlock is an active `[[rule]]` section in the config text.
// Lines [start, end) belong to the block, including cod's marker comment and one trailing blank line.
type ruleBlock struct {
	header     int
	start, end int
	Executable string
	Policy     datastore.Policy
}

func isActiveRuleHeader(line string) bool {
	return strings.TrimSpace(line) == "[[rule]]"
}

func isKeyValueLine(line string) bool {
	t := strings.TrimSpace(line)
	return t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "[")
}

func findRuleBlocks(lines []string) (blocks []ruleBlock, err error) {
	for i, line := range lines {
		if !isActiveRuleHeader(line) {
			continue
		}
		b := ruleBlock{header: i, start: i, end: i + 1}
		if i > 0 && strings.TrimSpace(lines[i-1]) == codRuleMarker {
			b.start = i - 1
		}
		for b.end < len(lines) && isKeyValueLine(lines[b.end]) {
			b.end++
		}
		var rule struct {
			Executable string           `toml:"executable"`
			Policy     datastore.Policy `toml:"policy"`
		}
		err = toml.Unmarshal([]byte(strings.Join(lines[i+1:b.end], "\n")), &rule)
		if err != nil {
			return nil, fmt.Errorf("cannot parse rule on line %d: %w", i+1, err)
		}
		b.Executable, b.Policy = rule.Executable, rule.Policy
		if b.end < len(lines) && strings.TrimSpace(lines[b.end]) == "" {
			b.end++
		}
		blocks = append(blocks, b)
	}
	return
}

func readConfigLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	text := strings.TrimSuffix(string(data), "\n")
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\n"), nil
}

func writeConfigLines(path string, lines []string) error {
	err := os.MkdirAll(filepath.Dir(path), 0755)
	if err != nil {
		return err
	}
	text := ""
	if len(lines) > 0 {
		text = strings.Join(lines, "\n") + "\n"
	}
	return os.WriteFile(path, []byte(text), 0644)
}

func tomlString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// AddIgnoreRule adds an ignore rule for executable to the config file without touching other text.
// The rule is placed before the first active rule so it wins over broader rules.
// Returns false if an identical rule already exists.
func AddIgnoreRule(path, executable string) (added bool, err error) {
	lines, err := readConfigLines(path)
	if err != nil {
		return
	}
	blocks, err := findRuleBlocks(lines)
	if err != nil {
		return
	}
	for _, b := range blocks {
		if b.Executable == executable && b.Policy == datastore.PolicyIgnore {
			return false, nil
		}
	}

	block := []string{
		codRuleMarker,
		"[[rule]]",
		"executable = " + tomlString(executable),
		`policy = "ignore"`,
		"",
	}

	var result []string
	if len(blocks) > 0 {
		// Keep comments directly above the first rule attached to that rule.
		insertAt := blocks[0].start
		for insertAt > 0 && strings.HasPrefix(strings.TrimSpace(lines[insertAt-1]), "#") {
			insertAt--
		}
		result = append(result, lines[:insertAt]...)
		result = append(result, block...)
		result = append(result, lines[insertAt:]...)
	} else {
		result = append(result, lines...)
		if len(result) > 0 && strings.TrimSpace(result[len(result)-1]) != "" {
			result = append(result, "")
		}
		result = append(result, block[:len(block)-1]...)
	}
	return true, writeConfigLines(path, result)
}

// RemoveIgnoreRule removes every active ignore rule for exactly executable.
func RemoveIgnoreRule(path, executable string) error {
	lines, err := readConfigLines(path)
	if err != nil {
		return err
	}
	blocks, err := findRuleBlocks(lines)
	if err != nil {
		return err
	}
	var result []string
	pos, removed := 0, 0
	for _, b := range blocks {
		if b.Executable != executable || b.Policy != datastore.PolicyIgnore {
			continue
		}
		result = append(result, lines[pos:b.start]...)
		pos = b.end
		removed++
	}
	if removed == 0 {
		return fmt.Errorf("no ignore rule for %s", executable)
	}
	result = append(result, lines[pos:]...)
	for len(result) > 0 && strings.TrimSpace(result[len(result)-1]) == "" {
		result = result[:len(result)-1]
	}
	return writeConfigLines(path, result)
}

// ListIgnoreRules returns the executables of all active ignore rules, in file order.
func ListIgnoreRules(path string) (executables []string, err error) {
	lines, err := readConfigLines(path)
	if err != nil {
		return
	}
	blocks, err := findRuleBlocks(lines)
	if err != nil {
		return
	}
	for _, b := range blocks {
		if b.Policy == datastore.PolicyIgnore {
			executables = append(executables, b.Executable)
		}
	}
	return
}
