# Kravspecifikation: cod (fork 2lach/cod-completions)

Status: utkast för implementation. Språk: svenska.
Relaterat: [kompromisser.md](./kompromisser.md), [README.2.md](../README.2.md), [TODO.md](../TODO.md).

## 1. Syfte

cod lär sig completions från `--help`-texter. Den här specen beskriver nästa steg:

- cod ska samexistera med systemets completions och inte ta över dem.
- Användaren ska få en tydlig överblick över vad cod har lärt sig.
- Interaktionen ska bli tydligare.

Varje krav har ett ID (`Kx.y`), acceptanskriterier och ett avsnitt "Verifieras av" som pekar på de tester som bevisar kravet.

## 2. Ramar och beslut

| Område | Beslut |
|---|---|
| Shells | **zsh** är huvudmål. **bash** stöds men prioriteras lägre. **fish tas bort.** |
| Testmiljö | WSL (Linux). Kravet räknas som uppfyllt först när `make test` passerar där. |
| Saknad shell i testmiljö | Testet ska inte hoppas över. Miljön åtgärdas i stället. |
| Testkommentarer | Svenska under utveckling. Översätts till engelska när lösningen är klar. |
| Språk i cods utdata | **Allt som slutanvändaren ser (CLI-utdata, promptar, felmeddelanden, `cod tui`) är alltid på engelska**, även under utveckling. Svenska är bara tillåtet i kodbasen (kommentarer, tester, dokumentation). |
| Enkelhet | Den enklaste lösning som uppfyller kravet väljs. Kompromisser dokumenteras i `kompromisser.md`. |

### Antaganden (beslutade under autopilot, kan ändras vid granskning)

| ID | Antagande |
|---|---|
| A1 | cod har två lägen per kommando: **fallback** (standard) och **override**. "Spara sekundärt" är detsamma som fallback. Finns ingen systemcompletion beter sig fallback som vanlig registrering. Både `cod learn` och policy `trust` använder fallback. |
| A2 | Provkörningen i zsh startar en separat interaktiv zsh. Den läser användarens `.zshrc` och skriver `cmd -<TAB>` via `zpty`. Det ger en fördröjning (mål < 2 s) som bara uppstår när inlärningsprompten ska visas. |
| A3 | `example-config --create` skriver de upptäckta reglerna **bortkommenterade** med en föreslagen policy, så att inget aktiveras utan att användaren väljer det. |
| A4 | Ignore-regeln som skapas från prompten använder kommandots **absoluta sökväg**. |
| A5 | `cod tui` använder en egen minimal terminalloop (`golang.org/x/term`), inte `bubbletea`. Se kompromisser.md. |

## 3. Funktionella krav

### K0 Borttagning av fish

| ID | Krav |
|---|---|
| K0.1 | All fish-kod tas bort ur `shells/shells.go`. Beroendet tas också bort i dokumentation (README, README.2) och i hjälptext i `main.go`. |
| K0.2 | `cod init <pid> fish` avslutas med felkod och meddelandet `unknown shell: fish`. |

Acceptans: `grep -ri fish` i Go-koden ger inga träffar utöver felhanteringstestet.
Verifieras av: `shells/shells_test.go: TestNewShellScriptGeneratorRejectsFish`.

### K1 Inventering i `cod list`

Bakgrund: TODO beskriver att det saknas en tydlig överblick över antal completions och descriptions.

| ID | Krav |
|---|---|
| K1.1 | Tabellen i `cod list` har kolumnerna `ID`, `Command`, `Completions`, `Described` och `Description`. `Described` anger antalet completions som har en description. `Description` ligger sist, så att den kan kortas efter terminalbredden utan att de andra kolumnerna förskjuts. |
| K1.2 | Sist i tabellen finns en summeringsrad: `Total: <n> commands, <c> completions, <d> described (<p>%)`. |
| K1.3 | `cod list --format plain` är oförändrat (bakåtkompatibelt), utan nya kolumner och utan summering. |
| K1.4 | Med en tom databas skrivs ingenting ut, alltså inte heller någon summeringsrad. |

Verifieras av: `test/list_test.go: TestLearnListRichDefault`, `TestListInventoryColumns`, `TestListInventoryEmpty`, `TestLearnList` (plain oförändrat); `listview_test.go: TestRenderListTable`, `TestRenderListTableNoLimit`.

### K2 Descriptions i tab-menyn (zsh)

| ID | Krav |
|---|---|
| K2.1 | `cod api complete-words --descriptions` returnerar en rad per kandidat i formatet `flagga<TAB>description`. Fältet efter TAB är tomt om description saknas. |
| K2.2 | Utan `--descriptions` är utdata oförändrad, en flagga per rad. bash använder detta format. |
| K2.3 | zsh-skriptet anropar `--descriptions` och visar dem i menyn som `--flagga  -- description` via `compadd -d`. Kandidater utan description visas utan suffix. |
| K2.4 | bash visar inga descriptions, eftersom bash saknar stöd för det. Det dokumenteras i README. |

Verifieras av: `test/complete_test.go: TestCompleteWordsDescriptions` (båda formaten); `shells/zsh_test.go: TestZshMenuShowsDescriptions` (kör riktig zsh).

### K3 Genererad config utifrån miljön

| ID | Krav |
|---|---|
| K3.1 | `cod example-config --create` genererar en config som innehåller den befintliga förklarande texten och ett avsnitt `Detected on this machine (<GOOS>)`. |
| K3.2 | Avsnittet listar de kataloger som både finns i `PATH` och existerar på disk, i PATH-ordning och utan dubbletter, som regelförslag (`executable = "<dir>/*"`). |
| K3.3 | Föreslagen policy: systemkataloger (`/usr/bin`, `/bin`, `/usr/sbin`, `/sbin`) får `ignore`. Övriga kataloger får `trust` (`ask` är redan standard, så ett sådant förslag skulle inte göra något). Kataloger under HOME skrivs som `~/...`. Enligt A3 är alla förslag bortkommenterade. |
| K3.4 | En befintlig config skrivs aldrig över. Då avbryts kommandot med felet `already exists`, precis som idag. |
| K3.5 | `cod example-config` utan `--create` skriver ut samma genererade text till stdout. |
| K3.6 | Den genererade texten är giltig TOML och laddas utan fel. |

Verifieras av: `config_gen_test.go: TestGenerateConfigDetectsPathDirs`, `TestGenerateConfigIsValidToml`; `test/example_configuration_test.go: TestExampleConfiguration` (K3.4).

### K4 TUI fas 1: prompt och output

| ID | Krav |
|---|---|
| K4.1 | Prompten byggs från en lista med val (tangent och text). Hjälptexten (`?`) genereras från samma lista. |
| K4.2 | Färg används bara när stdout är en terminal och `NO_COLOR` inte är satt. |
| K4.3 | Är stdin inte en terminal avslutas prompten med ett tydligt fel (som idag) och inget sparas. |
| K4.4 | Tabellbredd i `cod list` följer K6.3. |

Verifieras av: `prompt_test.go: TestRenderPromptFromChoices`, `TestStyledRespectsNoColor`; `test/ignore_test.go: TestDaemonReloadsConfig` (K4.3, inget sparas utan terminal).

### K5 TUI fas 2: `cod tui`

| ID | Krav |
|---|---|
| K5.1 | `cod tui` öppnar en fullskärmsvy som listar inlärda kommandon (kort namn, antal completions och antal described). |
| K5.2 | `/` filtrerar listan på namn. `Enter` visar ett kommandos completions och descriptions. `Esc` går tillbaka. |
| K5.3 | `d` tar bort markerat kommando efter bekräftelse (`y`). `u` uppdaterar markerat kommando. |
| K5.4 | `Tab` växlar till ignore-listan (K10). Där tar `d` bort markerad regel efter bekräftelse. |
| K5.5 | `q` eller `Ctrl+C` avslutar utan sidoeffekter. |
| K5.6 | Logiken (tillstånd och tangenttryck) testas utan riktig terminal. |

Verifieras av: `tui/model_test.go: TestTuiListsCommands`, `TestTuiFilter`, `TestTuiDeleteRequiresConfirm`, `TestTuiUpdate`, `TestTuiSwitchToIgnoreList`, `TestTuiQuit`, `TestParseKeys`. Status: se avsnitt 7.

### K6 Visning i `cod list`

Bakgrund: idag visas `/opt/homebrew/bin/ag --help` i stället för `ag`, och långa descriptions bryter tabellen.

| ID | Krav |
|---|---|
| K6.1 | Kolumnen `Command` visar basnamnet plus övriga argument, men utan `--help` och `-h`. Exempel: `/opt/homebrew/bin/ag --help` visas som `ag`, och `/usr/bin/git commit --help` som `git commit`. |
| K6.2 | Radbrytningar och TAB i descriptions ersätts med ett mellanslag, och upprepade mellanslag slås ihop. |
| K6.3 | Tabellbredden bestäms av `COLUMNS` om variabeln är satt, annars av terminalens bredd om stdout är en terminal. Annars trunkeras ingenting. Description trunkeras så att raden ryms och slutar då med `…`. |
| K6.4 | Fullständig sökväg och argument visas av `cod show` och `cod list --format plain`, som är oförändrade. |

Verifieras av: `test/list_test.go: TestLearnListRichDefault`, `TestListTruncatesDescription`, `TestShowCommandDetails` (K6.4); `listview_test.go: TestShortCommandName`, `TestNormalizeDescription`, `TestTruncate`, `TestRenderListTable`.

### K7 Detektering av befintlig completion

| ID | Krav |
|---|---|
| K7.1 | För zsh avgör cod om kommandot (basnamnet) har en registrerad completion via `$_comps[<namn>]` i en interaktiv zsh som läser användarens `.zshrc` (A2). cods egna funktioner (`__cod_*`) räknas inte. |
| K7.2 | För zsh provkörs `<namn> -<TAB>`, och de kandidater som börjar med `-` samlas in. |
| K7.3 | För bash laddas lat-laddade completions först (`__load_completion` eller `_completion_loader`, om de finns). Därefter läses `complete -p <namn>`. Vid `-F <funktion>` anropas funktionen med `COMP_WORDS=(<namn> -)` och kandidaterna samlas in. |
| K7.4 | Provet har en timeout (2 s). Vid timeout eller fel räknas completion som "finns, okänd täckning" om existens kunde fastställas, annars som "finns inte". Prompten blockeras aldrig. |
| K7.5 | När provet körs sätts `COD_PROBE=1`. `cod init` skriver då inget skript och attachar inte, så att det inte uppstår några sidoeffekter i daemonen. |
| K7.6 | Täckning jämförs mot cods egen parsning (dry-run, sparas inte): antal flaggor från systemet, från cod och överlapp. |

Verifieras av: `shells/probe_test.go: TestProbeZshExisting`, `TestProbeZshMissing`, `TestProbeZshIgnoresCod`, `TestProbeTimeout`, `TestProbeBashExisting`, `TestProbeBashMissing`; `test/postexec_test.go: TestInitWithCodProbeIsSilent` (K7.5), `TestPostexecIgnoreChoiceWritesRule` (K7.6: dry-run visar täckning och sparar inget); `prompt_test.go: TestCoverageLine`.

### K8 Samexistens och prioritet

| ID | Krav |
|---|---|
| K8.1 | Varje inlärt kommando har ett läge, `fallback` (standard) eller `override`, som sparas i databasen (schema v3 med migrering från v1 och v2). |
| K8.2 | **fallback**: om systemets completion ger minst en kandidat används den. Annars används cods kandidater. Finns ingen systemcompletion används cods direkt. |
| K8.3 | **override**: cods completion används i stället för systemets. |
| K8.4 | När cod avregistrerar ett kommando (remove eller update) återställs systemets ursprungliga completion. |
| K8.5 | cod ersätter aldrig tyst en systemcompletion. override kräver ett aktivt val (K9). |
| K8.6 | `cod show` visar läget (`Mode: fallback` eller `Mode: override`). |
| K8.7 | bash: fallback och override fungerar för `complete -F`-completions. För andra typer (`-W`, `-C`) behålls systemets completion, och cod registreras inte för kommandot. Det dokumenteras. |

Verifieras av: `datastore/sqlitedb_test.go: TestSchemaV3Migration`, `TestMigrationV1ToV2` (v1 till v3), `TestModeStored`; `shells/zsh_test.go: TestZshFallbackRegistration`, `TestZshFallbackUsesSystemFirst`, `TestZshFallbackUsesCodWhenSystemEmpty`, `TestZshOverride`, `TestZshClearRestoresSystem`; `shells/bash_test.go: TestBashFallbackRegistration`, `TestBashFallback`, `TestBashOverride`; `test/poll_update_test.go: TestPollUpdates`; `test/list_test.go: TestShowCommandDetails` (K8.6); `test/postexec_test.go: TestPostexecOverrideChoice`.

### K9 Ny inlärningsprompt

| ID | Krav |
|---|---|
| K9.1 | Saknas systemcompletion visas dagens prompt: `y` lär (fallback), `n` inte nu, `?` hjälp. |
| K9.2 | Finns systemcompletion visas först en informationsrad: `<namn> already has completions (system: <funktion>): <s> flags, cod found <c>, <o> overlap.` |
| K9.3 | Därefter visas valen: `1` spara inte (permanent ignore-regel i config, ångras med `cod ignore remove <sökväg>`), `2` spara som fallback, `3` använd i stället för systemets (override), `n` inte nu, `?` hjälp. |
| K9.4 | Val `1` lägger till en ignore-regel (K10). Därefter frågar cod inte igen för kommandot. |
| K9.5 | Policy `trust` (automatisk inlärning via shell-hooken) frågar inte. Finns systemcompletion skrivs `cod: <namn> already has completions; cod will be used as fallback`. `cod learn` kör inte provet (se kompromisser.md). |

Verifieras av: `prompt_test.go: TestLearnChoicesWithoutSystem`, `TestLearnChoicesWithSystem`, `TestCoverageLine`; `test/postexec_test.go: TestPostexecWithoutSystemCompletion`, `TestPostexecIgnoreChoiceWritesRule`, `TestPostexecFallbackChoice`, `TestPostexecOverrideChoice`, `TestPostexecTrustWithSystemCompletion`; `test/ignore_test.go: TestDaemonReloadsConfig` (K9.4).

### K10 Regler i config.toml

| ID | Krav |
|---|---|
| K10.1 | cod lägger till en regel som ett textblock: `# added by cod`, `[[rule]]`, `executable` och `policy`. Befintliga kommentarer, ordning och formatering bevaras byte för byte. |
| K10.2 | Blocket placeras före den första aktiva `[[rule]]`-raden, så att det specifika valet vinner över breda regler (första träff gäller). Finns ingen aktiv regel läggs blocket sist i filen. |
| K10.3 | Finns ingen config skapas filen (med katalog) och innehåller bara blocket. |
| K10.4 | `cod ignore add <executable>`, `cod ignore list` och `cod ignore remove <executable>`. `remove` tar bort varje `[[rule]]`-block med exakt den sökvägen och `policy = "ignore"`, inklusive cods markeringskommentar. Annan text lämnas orörd. |
| K10.5 | Att lägga till en regel som redan finns ändrar inte filen. Att ta bort en regel som inte finns ger felet `no ignore rule for <executable>`. |
| K10.6 | Daemonen läser om config när filens ändringstid ändras. Ändringen gäller vid nästa postexec utan omstart. En config som inte går att tolka loggas, och den senast giltiga används. |

Verifieras av: `server/config_edit_test.go: TestAddRulePreservesComments`, `TestAddRuleBeforeFirstActiveRule`, `TestAddRuleCreatesFile`, `TestAddRuleIdempotent`, `TestRemoveRule`, `TestRemoveMissingRule`, `TestListIgnoreRules`; `test/ignore_test.go: TestIgnoreCommandsRoundTrip`, `TestDaemonReloadsConfig`.

## 4. Icke-funktionella krav

| ID | Krav |
|---|---|
| N1 | `api complete-words` ska inte bli märkbart långsammare. Ingen ny I/O utöver dagens per anrop. |
| N2 | Bakåtkompatibilitet: databasen migreras automatiskt (v1 och v2 till v3). `list --format plain` och `complete-words` utan flagga är oförändrade. |
| N3 | Alla nya beteenden har tester med en kommentar som anger krav-ID, vad som testas och väntat resultat. |
| N4 | `make test` passerar i WSL. Shelltester kör riktig zsh och bash. |
| N5 | README, README.2 och changelog uppdateras. Kompromisser dokumenteras i `kompromisser.md`. |
| N6 | All utdata som slutanvändaren ser är på engelska (se avsnitt 2). |
| N7 | Anrop som körs vid varje TAB eller prompt (`api complete-words`, `api postexec`, `init`) får inte fråga terminalen eller vänta på den. Ett bibliotek som gör det i `init()` får inte länkas in i cod. |

## 5. Utanför scope

- fish (tas bort, se K0).
- Descriptions för subkommandon och flaggvärden. Parsern ändras inte.
- Felaktigt vald kommandodescription i parsern (exempelvis "Environment variables: ..." för bash-language-server). Detta noteras som ett känt parserproblem.
- Att byta läge på ett inlärt kommando utan att lära om det. I dag görs det med `cod remove` följt av ny inlärning.
- macOS och CI (GitHub Actions) som godkännandekrav. Workflow-filen lämnas oförändrad.

## 6. Spårbarhet

Varje testkommentar inleds med krav-ID, till exempel `// K6.1: ...`. Ett verifieringspass efter implementationen kontrollerar att alla krav ovan har minst ett passerande test och att testnamnen i "Verifieras av" stämmer.

## 7. Öppna punkter

| Punkt | Status |
|---|---|
| `cod tui` (K5) | Klar. Egen terminalloop (`tui/run.go`, beslut A), testerna i `tui/model_test.go` passerar. bubbletea är borttaget ur `go.mod`. |
| Engelsk utdata (N6) | Klar. En sökning efter svensk text i strängliteraler i alla `.go`-filer gav träffar bara i tester och testkommentarer, inte i utdata. |
| Testkommentarer | Öppen. Översätts till engelska som sista steg, efter granskning. |
