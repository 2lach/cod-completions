package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var systemBinDirs = map[string]bool{
	"/bin":      true,
	"/sbin":     true,
	"/usr/bin":  true,
	"/usr/sbin": true,
}

// generateConfig returns the example configuration followed by commented rule
// suggestions for the directories in PATH that exist on this machine.
func generateConfig(goos, pathVar, homeDir string, dirExists func(string) bool) string {
	var b strings.Builder
	b.WriteString(ExampleConfiguration)
	fmt.Fprintf(&b, "\n\n#\n# Detected on this machine (%s)\n# ===========================\n", goos)
	b.WriteString("# Directories from PATH. Uncomment the rules you want to use.\n")
	b.WriteString("# System directories are suggested as 'ignore', the others as 'trust'.\n")

	seen := map[string]bool{}
	for _, dir := range filepath.SplitList(pathVar) {
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		dir = filepath.Clean(dir)
		if seen[dir] || !dirExists(dir) {
			continue
		}
		seen[dir] = true

		policy := "trust"
		if systemBinDirs[dir] {
			policy = "ignore"
		}
		selector := dir + "/*"
		if homeDir != "" && strings.HasPrefix(dir+"/", filepath.Clean(homeDir)+"/") {
			selector = "~/" + strings.TrimPrefix(dir, filepath.Clean(homeDir)+"/") + "/*"
		}
		fmt.Fprintf(&b, "\n# [[rule]]\n# executable = %q\n# policy = '%s'\n", selector, policy)
	}
	return b.String()
}

func generateConfigForThisMachine() string {
	home, _ := os.UserHomeDir()
	return generateConfig(runtime.GOOS, os.Getenv("PATH"), home, func(dir string) bool {
		st, err := os.Stat(dir)
		return err == nil && st.IsDir()
	})
}
