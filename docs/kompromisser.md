# Kompromisser

Beslut där flera rimliga vägar fanns och en valdes medvetet.

## Testdata ligger i /tmp i stället för i repot
**Problem:** E2E-testerna lade testdata (inklusive daemonens unix-socket) i `test/test-data` via en symlänk. När repot ligger på `/mnt/c` i WSL kan sockets inte skapas där (`bind: operation not supported`), så alla E2E-tester fallerade.
**Varför X före Y:** Att lägga testdatan direkt under den temporära katalogen i `/tmp` är en liten ändring som fungerar på Linux, WSL och macOS. Alternativet, att alltid klona repot till Linux-filsystemet innan test, kräver synk och ett extra steg varje gång.
**Beslut:** `test/lib.go` lägger testdata i `/tmp/cod-test-*/test-data`. Vid fel sparas katalogen och sökvägen loggas, så felsökning fungerar som tidigare.

## Läget (fallback/override) gäller per executable, inte per help page
**Problem:** Ett kommando kan ha flera inlärda help pages, till exempel `git --help` och `git commit --help`. Shellen registrerar completion per kommandonamn, så olika lägen per help page kan inte uttryckas där.
**Varför X före Y:** Ett läge per executable motsvarar det shellen faktiskt kan göra. Läge per help page skulle kräva en regel för vilken sida som vinner, utan att det ger användaren något.
**Beslut:** Läget lagras på varje help page men synkas för alla sidor med samma executable. En inlärning utan uttryckligt läge, till exempel `cod update`, behåller det befintliga läget.

## Fallback betyder "systemet gav inga träffar"
**Problem:** Att avgöra om systemets completion är "bra nog" per tangenttryck skulle kräva en kvalitetsbedömning i realtid.
**Varför X före Y:** Att räkna träffar (`compstate[nmatches]` i zsh, `COMPREPLY` i bash) är enkelt, snabbt och förutsägbart. En kvalitetsbedömning vid varje TAB skulle vara långsam och svår att förklara.
**Beslut:** I fallback-läget används cod bara när systemets completion inte gav några träffar. Generiska system-completers (som zsh:s `_gnu_generic`) räknas också som system.

## bash: bara `-F`-completions kan kombineras med cod
**Problem:** bash-completions kan vara funktioner (`-F`), ordlistor (`-W`), kommandon (`-C`) med mera. Ett generellt fallback-omslag för alla typer kräver att bash egen logik återskapas.
**Varför X före Y:** `-F` är den överlägset vanligaste typen (bash-completion använder den). Att stödja den räcker för praktiken och håller skriptet kort. bash har dessutom lägre prioritet än zsh.
**Beslut:** För `-F`-completions fungerar fallback och override. För andra typer behålls systemets completion, och cod registrerar sig inte för kommandot.

## Provkörning via separat interaktiv shell
**Problem:** Daemonen och `cod api postexec` kan inte se vilka completions användarens shell har registrerat. Dessutom kan zsh:s completion-funktioner bara köras inuti en completion-widget.
**Varför X före Y:** En separat `zsh -i` i en pseudoterminal (`zpty`) läser samma rc-filer som användaren och kör completion på riktigt. Det enda alternativet för att samla in kandidater vore att återskapa zsh:s completion-system eller att skicka data från hooken i den interaktiva shellen, vilket ger mer kod och sämre träffsäkerhet.
**Beslut:** Provet startar en interaktiv shell med `COD_PROBE=1` (då gör `cod init` ingenting) och har en tidsgräns på 2 s. Det körs bara när prompten ska visas och vid automatisk inlärning (`trust`). Kostnaden är främst användarens egen shellstart, som brukar ta 0,2–1 s.

## Ignore-regel från prompten använder absolut sökväg
**Problem:** En regel kan anges som basnamn (`ag`), som gäller alla installationer, eller som absolut sökväg, som bara gäller den exakta binären.
**Varför X före Y:** Den absoluta sökvägen gäller precis det kommando användaren svarade på och påverkar inga andra program med samma namn. Basnamn går att ange manuellt med `cod ignore add ag`.
**Beslut:** Val 1 i prompten skriver den absoluta sökvägen.

## `cod learn` kör inte provet
**Problem:** K9.5 vill meddela när en systemcompletion finns även vid inlärning utan fråga. `cod learn` körs dock utanför shell-hooken och vet inte vilken shell som gäller.
**Varför X före Y:** Att gissa shell från `$SHELL` och starta den vid varje manuell inlärning gör kommandot långsammare och läser rc-filer i oväntade sammanhang. Meddelandet är bara informativt, och läget blir ändå fallback.
**Beslut:** Meddelandet visas vid automatisk inlärning via shell-hooken (policy `trust`), inte vid `cod learn`.

## `cod tui` med egen terminalloop i stället för bubbletea
**Problem:** bubbletea v1 frågar terminalen om bakgrundsfärg i sin `init()`. Eftersom paketet länkas in i hela cod-binären sker det vid varje anrop, även vid TAB och efter varje kommando. I terminaler som inte svarar (tmux, ssh, pty) blev det cirka 6 s väntan innan prompten visades.
**Varför X före Y:** En egen loop med `golang.org/x/term` (raw mode, alternativ skärm, enkel tangenttolkning) är cirka 80 rader och gör bara något när `cod tui` körs. bubbletea ger färdiga komponenter, men kostnaden drabbar alla andra kommandon och strider mot N7. Att lägga tui i en separat binär skulle lösa det men ger mer att installera och underhålla.
**Beslut:** Egen terminalloop i `tui/run.go`. Logiken i `tui/model.go` testas utan terminal via `HandleKey` och `parseKeys`. bubbletea är borttaget ur `go.mod`.

