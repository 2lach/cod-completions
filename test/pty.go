package test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dim-an/cod/shells"
	"github.com/stretchr/testify/require"
)

// RunCodCmdInPty kör cod i en pseudoterminal (via util-linux `script`) så att
// interaktiva promptar fungerar. När prompten ("] > ") har visats skickas answer.
// Returnerar all utdata från terminalen.
func (wb *Workbench) RunCodCmdInPty(answer string, args ...string) string {
	codCmd := wb.NewCodCmd(args...)
	cmd := exec.Command("script", "-qec", shells.Quote(append([]string{wb.codBinary}, args...)), "/dev/null")
	cmd.Env = codCmd.Env

	stdin, err := cmd.StdinPipe()
	require.NoError(wb.t, err)
	var mu sync.Mutex
	var out bytes.Buffer
	cmd.Stdout = writerFunc(func(p []byte) (int, error) {
		mu.Lock()
		defer mu.Unlock()
		return out.Write(p)
	})
	cmd.Stderr = cmd.Stdout
	require.NoError(wb.t, cmd.Start())

	output := func() string {
		mu.Lock()
		defer mu.Unlock()
		return out.String()
	}
	deadline := time.Now().Add(15 * time.Second)
	for !strings.Contains(output(), "] > ") {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			wb.t.Fatalf("prompt not shown, output: %q", output())
		}
		time.Sleep(20 * time.Millisecond)
	}
	_, err = stdin.Write([]byte(answer))
	require.NoError(wb.t, err)

	err = cmd.Wait()
	_ = stdin.Close()
	require.NoError(wb.t, err, output())
	return output()
}

type writerFunc func(p []byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// WriteZshrc ersätter testets .zshrc, t.ex. för att simulera en systemcompletion.
func (wb *Workbench) WriteZshrc(text string) {
	err := os.WriteFile(filepath.Join(wb.HomeDir(), ".zshrc"), []byte(text), 0644)
	require.NoError(wb.t, err)
}
