package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeTempConfig(t *testing.T, text string) string {
	path := filepath.Join(t.TempDir(), "cod", "config.toml")
	if text != "" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0644))
	}
	return path
}

func readFile(t *testing.T, path string) string {
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

// K10.1, K10.2: Utan aktiva regler läggs blocket sist; kommentarer och övrig text
// (inklusive bortkommenterade exempelregler) lämnas orörda.
// Väntat: originaltexten följd av en tom rad och cods block.
func TestAddRulePreservesComments(t *testing.T) {
	original := "# my config\ncommand-execution-timeout = 2000 # ms\n\n#   [[rule]]\n#   policy = 'trust'\n"
	path := writeTempConfig(t, original)

	added, err := AddIgnoreRule(path, "/opt/bin/ag")
	require.NoError(t, err)
	require.True(t, added)
	require.Equal(t, original+"\n# added by cod\n[[rule]]\nexecutable = \"/opt/bin/ag\"\npolicy = \"ignore\"\n", readFile(t, path))

	_, err = LoadUserConfiguration(path, "/home/u")
	require.NoError(t, err, "filen ska fortfarande vara giltig TOML")
}

// K10.2: Finns aktiva regler placeras blocket före den första, ovanför dess kommentarer,
// så att det specifika valet vinner över breda regler (första träff gäller).
// Väntat: GetExecutablePolicy ger ignore för /usr/bin/ag trots regeln /usr/bin/* = trust.
func TestAddRuleBeforeFirstActiveRule(t *testing.T) {
	original := "timeout = 1\n\n# trust system\n[[rule]]\nexecutable = \"/usr/bin/*\"\npolicy = \"trust\"\n"
	path := writeTempConfig(t, original)

	_, err := AddIgnoreRule(path, "/usr/bin/ag")
	require.NoError(t, err)
	require.Equal(t,
		"timeout = 1\n\n# added by cod\n[[rule]]\nexecutable = \"/usr/bin/ag\"\npolicy = \"ignore\"\n\n"+
			"# trust system\n[[rule]]\nexecutable = \"/usr/bin/*\"\npolicy = \"trust\"\n",
		readFile(t, path))

	cfg, err := LoadUserConfiguration(path, "/home/u")
	require.NoError(t, err)
	require.Equal(t, "ignore", string(cfg.GetExecutablePolicy("/usr/bin/ag")))
	require.Equal(t, "trust", string(cfg.GetExecutablePolicy("/usr/bin/ls")))
}

// K10.3: Saknas config skapas filen (och katalogen) med bara cods block.
// Väntat: filen innehåller exakt blocket.
func TestAddRuleCreatesFile(t *testing.T) {
	path := writeTempConfig(t, "")

	_, err := AddIgnoreRule(path, "ag")
	require.NoError(t, err)
	require.Equal(t, "# added by cod\n[[rule]]\nexecutable = \"ag\"\npolicy = \"ignore\"\n", readFile(t, path))
}

// K10.5: Att lägga till en regel som redan finns ändrar inte filen.
// Väntat: andra anropet returnerar false och filen är oförändrad.
func TestAddRuleIdempotent(t *testing.T) {
	path := writeTempConfig(t, "")
	_, err := AddIgnoreRule(path, "/bin/x")
	require.NoError(t, err)
	before := readFile(t, path)

	added, err := AddIgnoreRule(path, "/bin/x")
	require.NoError(t, err)
	require.False(t, added)
	require.Equal(t, before, readFile(t, path))
}

// K10.4: remove tar bort cods block (inklusive markeringen) och lämnar annan text orörd.
// Lägg till och ta bort ger samma fil som innan.
// Väntat: filen är byte-identisk med originalet; en annan regel finns kvar.
func TestRemoveRule(t *testing.T) {
	original := "# header\n\n# keep me\n[[rule]]\nexecutable = \"/a\"\npolicy = \"trust\"\n"
	path := writeTempConfig(t, original)

	_, err := AddIgnoreRule(path, "/b")
	require.NoError(t, err)
	require.NoError(t, RemoveIgnoreRule(path, "/b"))
	require.Equal(t, original, readFile(t, path))

	// Även en handskriven ignore-regel (utan markering) kan tas bort.
	hand := "x = 1\n\n[[rule]]\nexecutable = \"/c\"\npolicy = 'ignore'\n\n[[rule]]\nexecutable = \"/d\"\npolicy = \"ask\"\n"
	path = writeTempConfig(t, hand)
	require.NoError(t, RemoveIgnoreRule(path, "/c"))
	require.Equal(t, "x = 1\n\n[[rule]]\nexecutable = \"/d\"\npolicy = \"ask\"\n", readFile(t, path))
}

// K10.5: Att ta bort en regel som inte finns ger ett tydligt fel och ändrar inget.
// En regel med samma sökväg men annan policy räknas inte.
// Väntat: felet "no ignore rule for /a".
func TestRemoveMissingRule(t *testing.T) {
	original := "[[rule]]\nexecutable = \"/a\"\npolicy = \"trust\"\n"
	path := writeTempConfig(t, original)

	require.EqualError(t, RemoveIgnoreRule(path, "/a"), "no ignore rule for /a")
	require.Equal(t, original, readFile(t, path))
}

// K10.4: list visar alla aktiva ignore-regler i filordning, inte bortkommenterade eller andra policyer.
// Väntat: ["/x", "y"].
func TestListIgnoreRules(t *testing.T) {
	path := writeTempConfig(t,
		"#[[rule]]\n#executable = \"/commented\"\n#policy = \"ignore\"\n\n"+
			"[[rule]]\nexecutable = \"/x\"\npolicy = \"ignore\"\n\n"+
			"[[rule]]\nexecutable = \"/t\"\npolicy = \"trust\"\n\n"+
			"[[rule]]\nexecutable = \"y\"\npolicy = \"ignore\"\n")

	rules, err := ListIgnoreRules(path)
	require.NoError(t, err)
	require.Equal(t, []string{"/x", "y"}, rules)

	missing, err := ListIgnoreRules(filepath.Join(t.TempDir(), "none.toml"))
	require.NoError(t, err)
	require.Empty(t, missing)
}
