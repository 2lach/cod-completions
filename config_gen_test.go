package main

import (
	"strings"
	"testing"

	"github.com/dim-an/cod/server"
	"github.com/stretchr/testify/require"
)

func fakeDirs(dirs ...string) func(string) bool {
	return func(d string) bool {
		for _, x := range dirs {
			if x == d {
				return true
			}
		}
		return false
	}
}

// K3.1, K3.2, K3.3: Den genererade configen har exempeltexten och ett avsnitt för maskinen
// med de PATH-kataloger som finns på disk, i PATH-ordning, utan dubbletter och bortkommenterade.
// Systemkataloger föreslås som ignore, övriga som trust; kataloger under HOME skrivs med ~/.
// Väntat: /usr/local/bin, ~/.local/bin och /usr/bin i den ordningen; /missing och dubbletten saknas.
func TestGenerateConfigDetectsPathDirs(t *testing.T) {
	out := generateConfig("linux",
		"/usr/local/bin:/home/u/.local/bin:/missing:/usr/bin:/usr/local/bin/:relative",
		"/home/u",
		fakeDirs("/usr/local/bin", "/home/u/.local/bin", "/usr/bin"))

	require.True(t, strings.HasPrefix(out, ExampleConfiguration))
	section := out[strings.Index(out, "# Detected on this machine (linux)"):]
	require.Equal(t, 3, strings.Count(section, "# [[rule]]"))
	require.NotContains(t, section, "/missing")
	require.NotContains(t, section, "relative")

	local := strings.Index(section, `# executable = "/usr/local/bin/*"`+"\n# policy = 'trust'")
	home := strings.Index(section, `# executable = "~/.local/bin/*"`+"\n# policy = 'trust'")
	usr := strings.Index(section, `# executable = "/usr/bin/*"`+"\n# policy = 'ignore'")
	require.True(t, local >= 0 && home > local && usr > home, section)
}

// K3.6: Texten är giltig TOML, både som den är och med förslagen avkommenterade.
// Väntat: inga regler aktiva som standard; avkommenterat blir det två giltiga regler.
func TestGenerateConfigIsValidToml(t *testing.T) {
	out := generateConfig("darwin", "/opt/homebrew/bin:/bin", "/Users/u", fakeDirs("/opt/homebrew/bin", "/bin"))

	cfg, err := server.LoadUserConfigurationFromBytes([]byte(out), "/Users/u")
	require.NoError(t, err)
	require.Empty(t, cfg.Rules)

	section := out[strings.Index(out, "# Detected on this machine (darwin)"):]
	var uncommented []string
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "# [[rule]]") || strings.HasPrefix(line, "# executable") || strings.HasPrefix(line, "# policy") {
			line = strings.TrimPrefix(line, "# ")
		}
		uncommented = append(uncommented, line)
	}
	cfg, err = server.LoadUserConfigurationFromBytes([]byte(strings.Join(uncommented, "\n")), "/Users/u")
	require.NoError(t, err)
	require.Len(t, cfg.Rules, 2)
	require.Equal(t, "trust", string(cfg.GetExecutablePolicy("/opt/homebrew/bin/ag")))
	require.Equal(t, "ignore", string(cfg.GetExecutablePolicy("/bin/ls")))
}
