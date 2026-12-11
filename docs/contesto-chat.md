# gofm — contesto per proseguire in una nuova chat (versione 1.30)

> Da allegare all'inizio di una nuova chat. Contiene: stato del progetto, cose in sospeso, regole di lavoro, note tecniche sull'ambiente di sviluppo e, in fondo, le **specifiche compatte complete della 1.30**. Il dettaglio di ogni scelta, con motivazioni e storico, è in `docs/gofm-documentazione.md` nel repository.

## A. Dove sono le cose

- **Repository GitHub**: <https://github.com/rives1/goFm_src> (ramo `main`).
- **Copia locale** (PC dell'utente): `C:\Users\ammin\Documents\Claude CLI\gofm-repo\goFm_src`.
- **Cartella dei pacchetti**: `C:\Users\ammin\Documents\Claude CLI\gofm-repo\`, con `gofm-<versione>-windows.zip`, `.sha256`, `gofm-<versione>-repo.zip`, `gofm-<versione>-specifiche-compatte.md`, `gofm-<versione>-contesto-chat.md` e `microsoft-false-positive-submission.md`. Nel repository: `docs/contesto-chat.md`.
- **Stato git all'11/12/2026**:
  - inviate fino alla 1.29 (`origin/main` = `e7c6652`, controllato l'11/12/2026, con i tag fino a `v1.29`);
  - commit `versione 1.30` con tag annotato `v1.30` (questo file è nel commit stesso). **Non** modificare commit o tag già inviati.
- **SHA-256 dell'eseguibile**: nelle note della Release `v1.30` su GitHub e nel file `gofm-1.30-contesto-chat.md` della cartella dei pacchetti (qui non può stare: l'eseguibile incorpora il commit che contiene questo file).

## B. In sospeso

1. **Push** della 1.30 (`git push --follow-tags`) e controllo delle Release (1.26–1.30) (SHA-256 attesi sopra; CI verde).
2. **Prove su Windows reale della 1.30 e della 1.29**: **Ctrl+C/X/V** in Windows Terminal e nella console classica: copia/taglio in gofm e incolla in gofm, in Esplora e sul desktop; copia/taglio in Esplora (anche più file) e Ctrl+V in gofm; testo nei campi delle finestre (Rename, Go to): selezione con Shift+frecce o mouse, Ctrl+C/X verso un altro programma e Ctrl+V da un altro programma; Ctrl+C in una finestra; console classica senza bracketed paste (il percorso arriverebbe come tasti: lì Ctrl+P). **Della 1.28**: nel riquadro (F8) Up/Down e **Shift+↑/↓**, **Run now e Ctrl+Enter** (Ctrl+Enter si distingue da Invio solo se il terminale passa i modificatori: su Windows dovrebbe; altrimenti resta il pulsante) durante una copia grande, anche verso una share: la copia in corso si ferma subito (a metà file) e riprende al suo turno; più sospese; Remove di una sospesa; Ctrl+W con sospese. **Della 1.27 non è ancora arrivato l'esito** delle prove (clic sul percorso, separatore mobile); la 1.26 e precedenti sono verificate.
3. **Nessuna richiesta aperta** oltre alle prove. La prossima versione dipende da nuove richieste dell'utente.
4. **Scelte di Claude da confermare (1.29)**: nessun testo negli appunti (come Esplora; il terminale incolla comunque il percorso del file); incolla del terminale sui pannelli = Ctrl+V qualunque testo; Ctrl+V nell'albero e nel riquadro come Ctrl+P (avviso / nulla); dopo un taglio incollato appunti di Windows svuotati; se dopo la copia di gofm negli appunti entra altro, nulla da incollare; copia interna come riserva quando gli appunti sono occupati. (1.28) tasti Shift+↑/↓ e Ctrl+Enter nella lista; Run now rifiutato (con avviso) mentre l'operazione in corso controlla le cartelle o fa le sue domande; la sospensione è separata dalla pausa (una sospesa messa in pausa dall'utente resta in pausa quando riprende); Remove su una sospesa la annulla (il file a metà viene rimosso); una sospesa fa la domanda sui file presenti solo quando riprende. (1.27) separatore dopo un nome = quel nome; clic sul percorso attiva il pannello; minimo 34 colonne; Go to da `…` con la cartella del pannello.
5. **Defender**: chiuso il 07/12/2026: le versioni recenti non vengono più segnalate; nessuna segnalazione a Microsoft, firma del codice non richiesta.
6. **Font**: domanda chiusa il 07/12/2026 (risposta E: l'alternativa a Cascadia Mono NF non serve più).
7. **File dei punti aperti**: `gofm-punti-aperti.md` nella cartella dei pacchetti, compilato dall'utente il 07/12/2026 e applicato nella 1.23 (push 1.22 fatto, `build.cmd` già tolto, tre file recuperati).
9. **Test instabile su Windows** (visto l'11/12/2026, anche sulla 1.28 e nella 1.30): `TestFolderSortBySizeArchive` fallisce spesso nella pulizia (`a.zip` ancora aperto: "being used by another process"); non legato alla 1.29, da correggere in un commit separato se l'utente lo chiede; può rendere rossa la CI su Windows.
8. **Ambiente cloud** (dalla 1.22, sessioni non collegate al PC): Go 1.27.3 da `actions/go-versions`, moduli `golang.org/x/*` e `gopkg.in/*` da un proxy locale ricostruito dalle copie GitHub (`mkzip` con `golang.org/x/mod/zip.CreateFromDir`; nelle pseudo-versioni `vX.Y.Z-dev.0.<data>-<commit>` la data segue un punto), `go mod verify` superato; commit e tag creati nel cloud e portati nella copia locale con un **bundle git** (`git fetch <bundle> "refs/tags/v<x>:refs/tags/v<x>"` e `git merge --ff-only v<x>`), così il commit è identico e il pacchetto si compila nel cloud.

## C. Regole di lavoro (fissate dall'utente)

- Risposte in **italiano**, dirette e critiche; spiegare i concetti, se possibile in modo visuale.
- Agire solo con certezze condivise dagli esperti; **fare domande prima di implementare** quando qualcosa è ambiguo.
- Interfaccia del programma, README e `gofm.ini` in **inglese**.
- **A ogni nuova versione aggiornare sempre**: `const version`; CHANGELOG (testo della Release); README; `docs/gofm-documentazione.md` con test (§10), limiti (§11), storico (§12), prompt (§13); le specifiche compatte; **questo file di contesto** (regola della v1.15: `gofm-<v>-contesto-chat.md` nella cartella dei pacchetti con gli SHA-256, copia in `docs/contesto-chat.md` nel repository che per gli hash rimanda alle note della Release, perché Go incorpora il commit nell'eseguibile; inviato anche nella chat); commit `versione <x>` e tag annotato `v<x>` nella copia locale (li prepara Claude; il push lo fa l'utente); il pacchetto compilato. **Il pacchetto compilato va sempre anche in `goFm_src\dist\`** (regola dell'utente del 07/12/2026, come per la 1.21): cartella `gofm-<v>\` completa (`gofm.exe`, README, CHANGELOG, LICENSE, THIRD_PARTY_NOTICES, `windows-terminal\`), `gofm-<v>-windows.zip`, `.sha256` e `release-notes.md`, cioè l'uscita di `scripts/build-release.sh` dal clone pulito del tag; le versioni precedenti già in `dist` restano.
- Licenza MIT, "Copyright (c) 2026 rives".

## D. Note tecniche sull'ambiente di sviluppo (per Claude)

- Il lavoro si è svolto nella shell Linux collegata al PC dell'utente, nella cartella connessa `gofm-repo` montata in `$HOME/mnt/gofm-repo`.
- **Go**: si scarica da `github.com/actions/go-versions`: l'URL esatto (con il numero di build, es. `1.27.3-39437817176`) va letto da `versions-manifest.json` del ramo `main`, perché `go.dev`, `proxy.golang.org` e `sum.golang.org` non sono raggiungibili.
  - Versione delle release: **Go 1.27.3**, fissata in `go.mod` (`toolchain go1.27.3`) e in `GO_VERSION` dei due workflow. Un test verifica che coincidano.
- **Moduli `golang.org/x/*` e `gopkg.in/*`**: proxy locale `GOPROXY=file://$HOME/gp,direct`, con `GOSUMDB=off` e `GOTOOLCHAIN=local`.
  - Il proxy si ricostruisce dalle copie GitHub (`github.com/golang/<modulo>`, `go-yaml/yaml`, `go-check/check`) con `golang.org/x/mod/zip.CreateFromDir`: per ogni voce di `go.sum` `.mod` + `.info` (raw.githubusercontent al commit; pseudo-versioni risolte con l'API GitHub; senza go.mod → `module <path>`), `.zip` solo per le voci senza `/go.mod`. Controllo finale con `go mod verify` (un `.mod` scaricato male dà *checksum mismatch*: riscaricarlo).
  - `go.mod` resta pulito: l'unico `replace` è `go4.org => ./third_party/go4`.
  - `go.sum` verifica gli hash; GitHub li controlla poi contro `sum.golang.org`.
- **go-winres** v0.3.3 è registrato come `tool` in `go.mod` e genera versione, manifest *asInvoker* e icona da `winres/winres.json`. Per farlo funzionare servono nel proxy `golang.org/x/image` v0.15.0 e `golang.org/x/text` v0.14.0.
- **Git sulla cartella connessa**: serve il permesso di cancellazione (git sostituisce i file cancellandoli). Usare `-c safe.directory=* -c maintenance.auto=false -c gc.auto=0`, l'identità `rives1 <rivesone@outlook.com>` e il trailer `Co-Authored-By: Claude …`. Il repository è nato su Windows (`core.filemode=false`), quindi gli script si lanciano con `bash`.
- **Pacchetto**: `bash scripts/build-release.sh v<x>`, da lanciare in un **clone pulito del tag**. Lo script verifica tag, CHANGELOG e compilatore; produce zip, `.sha256` e note di rilascio con compilatore, commit e SHA-256.
- **Lavoro direttamente su Windows (dalla 1.20)**: Go 1.27.3 installato, `gh` autenticato, Git Bash e PowerShell 7; manca `zip` (lo script si ferma dopo la compilazione).
  - Per una build riproducibile il clone va fatto **con a capo LF**: `git clone -c core.autocrlf=false --branch v<x> …`. Con il CRLF predefinito di Git per Windows l'eseguibile cambia (1.20: `7b936c…` invece di `61ba09…`, quello della Release). Dalla 1.21 (`.gitattributes` con `eol=lf`) i cloni sono comunque in LF.
  - Poi gli stessi passi dello script: `go tool go-winres make --arch amd64 --product-version <x> --file-version <x>`, `GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w"`, togliere i `.syso`.
  - Se il tag è già pubblicato, il pacchetto ufficiale si scarica con `gh release download v<x>` e si verifica con l'hash dell'exe.
  - Prima di toccare commit o tag controllare sempre `git status -sb` e `git ls-remote origin`: l'utente può aver già fatto il push.
- **Prove dell'interfaccia**: `tmux` con `TERM=xterm-256color`, eseguibile in una cartella temporanea propria (dalla 1.13 `gofm.ini` e `state.json` nascono accanto all'eseguibile), oppure `GOFM_STATE`/`GOFM_CONFIG` puntati a file temporanei. Tutta la prova va fatta in **un solo comando**, perché la sessione `tmux` non sopravvive da una chiamata all'altra.

## E. Storico in breve

| Versione | Contenuto principale |
|---|---|
| 1.9 | icone per tipo di file (Nerd Font / simboli, Alt+I) |
| 1.10 | correzione del focus alla chiusura delle finestre; seconda conferma per cartelle con sottocartelle; riepilogo dei tasti; F12 per nome+dimensione+data; Release GitHub con pacchetto |
| 1.11 | Go 1.27.3 fissato; metadati Windows (versione, manifest, icona); build riproducibile; nota sui falsi positivi degli antivirus |
| 1.30 | testo nei campi delle finestre: Ctrl+C/X/V sulla parte selezionata con gli appunti di Windows |
| 1.29 | Ctrl+C/X/V con gli appunti di Windows condivisi con Esplora (nei due sensi; Ctrl+O/I/P restano); incolla del terminale = Ctrl+V; Ctrl+C in una finestra non chiude più gofm |
| 1.28 | ordine della coda: Up/Down (Shift+↑/↓), Run now (Ctrl+Enter) che sospende subito l'operazione in corso e la riprende al suo turno; più sospese |
| 1.27 | clic sul percorso per andare a una cartella (`…` = Go to); separatore mobile fra i pannelli (mouse, doppio clic = metà, minimo 34 colonne, sessione) |
| 1.26 | archivi grandi: totali delle cartelle una volta per archivio (ordinamento per dimensione ~1,2 s → ~20 ms su 200 000 voci), filtro della selezione con un insieme, cartelle create una volta, Alt+U con una lettura |
| 1.25 | letture in parallelo: ricerca di un testo (4 file, buffer riusati: ~800 → ~41 ms su 10 000 file), vista piatta e preparazione delle copie (8 cartelle), stessi risultati; albero: → legge il ramo in background |
| 1.24 | tabella virtuale: celle costruite solo per le righe disegnate (marcatura su 200 000 voci ~8 ms invece di ~400) |
| 1.23 | storico delle cartelle per pannello con Alt+←/→ (cursore restituito, archivi, luoghi spariti tolti); ricerca in vista piatta 4 volte più veloce; buffer della copia portabile riusato |
| 1.22 | cartelle ordinate per dimensione (tutte misurate in background, riordino man mano); Ctrl+L aggiorna tutto e ridisegna lo schermo |
| 1.21 | albero (Ctrl+T) sotto le cartelle nascoste (antenati nascosti elencati, attenuati) e da percorsi con nomi corti 8.3 (nomi lunghi); CI di nuovo verde (a capo LF con `.gitattributes`, test indipendenti dall'ambiente) |
| 1.20 | prestazioni: ordinamento per indici (200 000 voci 145 → 62 ms per nome, 126 → 47 ms per dimensione, stesso ordine), escape delle righe solo con `[` (render −18%); misure su Windows |
| 1.19 | riquadro delle operazioni in basso con coda (copia, spostamento, incolla una alla volta, pannelli utilizzabili, domande alla partenza); F8 Pause/Cancel/Remove; conferma all'uscita; multimediali verdi e programmi rossi; versione nel riepilogo; niente ARM64 |
| 1.18 | cursore sul primo elemento entrando e chiudendo vista piatta/albero; doppio clic = Invio; Ctrl+R iniziali maiuscole; nomi doppi in vista piatta con domanda Skip/Overwrite; Ctrl+U scambia i pannelli; Pause/Resume in copia, spostamento e incolla |
| 1.17 | prestazioni: preparazione della copia in un solo percorso, misura delle cartelle 3 alla volta, ordinamento e totali senza ricalcoli; benchmark; barra dei tasti con `C+` |
| 1.16 | appunti di gofm (Ctrl+O copia, Ctrl+I taglia, Ctrl+P incolla); Ctrl+W esce (F10 nulla); ultimo prefisso di Ctrl+K; clic destro marca; Shift+Canc senza conferma |
| 1.15 | barra di scorrimento cliccabile e trascinabile; copia su sé stessi saltabile (Skip, Skip all, Cancel); selezione con Shift+frecce/PgUp/PgDn/Home/End; contesto anche in `docs/contesto-chat.md` |
| 1.14 | vista ad albero (Ctrl+T) con pannello destro che segue dopo 150 ms; prefisso ai nomi (Ctrl+K) con anteprima e nomi esistenti saltati |
| 1.13 | programma portatile (`gofm.ini` e `state.json` accanto all'exe, nulla salvato se non scrivibile); `gofm.ini` commentato riletto con Alt+R; domanda Merge/Cancel per le cartelle omonime in copia, spostamento ed estrazione; Invio = cancella nelle conferme di Canc (impostabile); icona a 16/32/48/256 px |
| 1.12 | Ctrl+A, F4 editor, Canc al posto di F8, Alt+F7/Ctrl+F7/Ctrl+F2, Alt+D senso dell'ordinamento, 3 schemi di colori (Ctrl+F9), barra dei tasti per priorità e cliccabile, conflitti file per file, cancellazione definitiva in rete, tipi di unità |

---

## Specifiche compatte 1.30

Riepilogo per riprendere il lavoro in una nuova chat. Il codice completo è nel repository <https://github.com/rives1/goFm_src> (copia locale: `C:\Users\ammin\Documents\Claude CLI\gofm-repo\goFm_src`) e in `gofm-1.30-repo.zip`; la documentazione estesa (con motivazioni, storico e prompt di rigenerazione) è in `docs/gofm-documentazione.md`.

### 0. Regole di lavoro

- Risposte in **italiano**; interfaccia del programma in **inglese**.
- **A ogni nuova versione aggiornare sempre e tutte** (regola della v1.10, dettagli in §0 e §9.5 della documentazione):
  1. `const version` in `main.go`;
  2. `CHANGELOG.md` (sezione `## <versione> — <data>`: è anche il testo della Release);
  3. README (inglese);
  4. `docs/gofm-documentazione.md`, compresi test, limiti, storico e prompt di rigenerazione (§13);
  5. queste specifiche compatte (`gofm-<versione>-specifiche-compatte.md`) e il **file di contesto** (`gofm-<versione>-contesto-chat.md` nella cartella dei pacchetti, con gli SHA-256, e `docs/contesto-chat.md` nel repository, che rimanda alla Release per gli hash), inviato anche nella chat (v1.15);
  6. **pubblicazione su GitHub**: tutti i file (anche `.github/` e `.gitignore`) nella copia locale `goFm_src`, `git add -A`, commit `versione <x>`, tag annotato `v<x>` preparati da Claude; l'utente esegue `git push --follow-tags`. Il workflow `release.yml` pubblica la Release con il **pacchetto compilato** `gofm-<x>-windows.zip` e il suo `.sha256`. Lo stesso pacchetto (cartella `gofm-<x>\`, zip, `.sha256`, `release-notes.md`) va sempre anche in `goFm_src\dist\` della copia locale (regola del 07/12/2026).
- Licenza **MIT**, "Copyright (c) 2026 rives". Repository pronto per GitHub.
- Prima di implementare, chiarire con domande i punti ambigui.

### 1. Prodotto

File manager a **doppio pannello** per il terminale di Windows (Windows Terminal consigliato, funziona anche nella console classica), stile Norton/Midnight/Total Commander. **Go** (minimo 1.24; release compilate con **Go 1.27.3**, fissato in `go.mod` con `toolchain go1.27.3` e nei workflow), un solo eseguibile senza dipendenze: `gofm.exe` (x64, circa 7 MB; nessuna build ARM64 dalla v1.19). Librerie: tview v0.42, tcell v2.13.10, uniseg, bodgit/sevenzip v1.6 (7z in sola lettura), fsnotify v1.8, x/sys, x/text. Compila e gira anche su Linux e macOS, per sviluppo e test.

Avvio: `gofm [left_folder] [right_folder]`; `-h`, `--help` o `/?` stampa `gofm 1.30 — usage: …`. Senza argomenti riapre le ultime cartelle (§5.13).

### 2. Interfaccia

**Layout.** Due pannelli affiancati; sotto, la barra di stato e la barra dei tasti. Mouse attivo (clic su una riga; clic su una voce della barra dei tasti = quel tasto).

**Pannello**
- Bordo superiore: a sinistra il percorso (tagliato a sinistra con `…`) e, tra parentesi, `[flat view…, filter: …, sort: name|size|date ↑|↓, hidden shown]`; `sort:` sempre presente (v1.12), ↑ crescente, ↓ decrescente.
- Bordo superiore, a destra, in giallo: ` N selected · <dimensione> · M files ` (+ ` · counting…`).
- Bordo inferiore, a destra: ` 12 files 3.4 MB │ 28.5G free (11%) `.
  - La prima parte conta i file elencati (non le cartelle, non ricorsivo).
  - La seconda è lo spazio disponibile all'utente in forma compatta, cioè senza spazio e senza "B".
  - Se manca spazio si toglie prima la parte del disco, poi quella dei file.
- Schema navy: pannello attivo con bordo `#FFE14D`, riga del cursore su `#2AB3C8` con testo `#06122E`; pannello inattivo con bordo `#5A6E9A`, riga del cursore su `#2B3F6E` con testo bianco.

**Colonne del pannello**: marca, icona, nome, dimensione, data (separate da uno spazio).
- Marca: `*` se selezionato, altrimenti spazio.
- Icona (v1.9): una cella per tipo, vedi sotto.
- Nome: si adatta allo spazio (`larghezza − 4 − 9 − 11 − 2`), troncato con `…` mantenendo un'estensione fino a 6 celle; misura in celle con uniseg. Nessun prefisso (fino alla 1.8 le cartelle avevano `\`).
- Dimensione: 9 caratteri.
  - `UP` per `..`; per le unità il tipo `LOCAL`, `NETWORK`, `REMOVABLE`, `CD/DVD` (v1.12); `SHARE`.
  - Per una cartella `<DIR>`; se la cartella è selezionata, il suo totale ricorsivo (`…` mentre lo calcola).
- Data: 11 caratteri, `gg/mm hh:mm` se dell'anno corrente, altrimenti `gg/mm/aaaa`.
- Link seguiti da ` ~`.
- Ordine: cartelle prima; poi nome, dimensione decrescente o data decrescente.

**Schemi di colori** (v1.12, `theme.go`, tutti RGB): tre schemi, **Ctrl+F9** a rotazione, ricordato in `state.json` (`colorScheme`); `colorScheme` in `gofm.ini`, se impostato, vale a ogni avvio (v1.13).
- **navy** (principale, quello di sempre): sfondo `#0A1946`; campi, pulsanti e messaggi `#1E3A78`; testo `#D5DEEE`; barre in basso `#06122E`; etichette dei moduli `#8FD3FF`; file nascosti `#7F8FB4`; selezione `#FFE14D`.
- **dark**: sfondo `#1E1E1E`, testo `#D4D4D4`, cursore `#5FA8E8`, bordi `#707070`/`#FFE14D`, barre `#121212`; famiglie e selezione come navy.
- **light**: sfondo `#F6F8FA`, testo `#1F2328`, cartelle nere, cursore `#0969DA` con testo bianco, bordi `#808994`/`#0969DA`, selezione **`#986800`** (oro scuro: il giallo su bianco è illeggibile); famiglie scurite (`#BF3989`, `#1A7F37`, `#8250DF`, `#0550AE`, `#D80838`, `#0E7C86`, `#57606A`).
- I test verificano per **ogni** schema: famiglie ≥ 120 dal colore di selezione e ≥ 60 tra loro; contrasto WCAG ≥ 4,5:1 per i testi, ≥ 3:1 per bordi e icone. Tabella completa in §3.6 della documentazione.

**Colori per estensione** (schema navy)

| Tipo | Colore |
|---|---|
| Archivi | `#FF79C6` |
| Programmi e script | `#FF6B6B` (light `#D80838`; verde fino alla v1.18) |
| Immagini | `#C792EA` |
| Documenti | `#79C0FF` |
| Audio e video | `#5AF78E` (light `#1A7F37`; rosso fino alla v1.18) |
| Codice, configurazione, log | `#4EE6C8` |
| File di sistema e supporto | `#9AA3B5` |
| Cartelle | bianco grassetto |
| **Selezionati** | **giallo `#FFE14D` grassetto, riservato** |

I test verificano che ogni famiglia disti almeno 120 dal giallo e almeno 60 dalle altre.

**Icone** (v1.9, `icons.go`): una per famiglia + cartella, file generico, `..`, share e quattro tipi di unità (v1.12): locale `U+F0A0`/`■`, rete `U+F0E8`/`≈`, rimovibile/USB `U+F287`/`▬`, CD/DVD `U+F192`/`○`.
- Predefinite: glifi **Nerd Font** (intervallo Font Awesome: cartella `U+F07B`, `..` `U+F062`, unità `U+F0A0`, share `U+F233`, archivi `U+F1C6`, programmi `U+F120`, immagini `U+F1C5`, documenti `U+F0F6`, audio/video `U+F144`, codice `U+F1C9`, sistema `U+F013`, altri `U+F016`). Richiedono il font **Cascadia Mono NF**, installato a mano dall'utente.
- **Alt+I**: simboli semplici della codepage 437 (`► ↑ ■ ≡ ▒ ♦ ☼ ¶ ♫ § ◘ ·`), ricordati in `state.json` (`basicIcons`); `icons = nerd|basic` in `gofm.ini` vale a ogni avvio (v1.13).
- Colore: quello della famiglia **anche se selezionato**; attenuato se nascosto; sulla riga del cursore del pannello **attivo** il colore del testo del cursore `#06122E` (sul ciano tutte le famiglie hanno contrasto < 2:1).

**Barra di stato**
- Colonne fisse a destra: `%9s │ %-16s │ %-4s │ %11s`, cioè dimensione │ data e ora │ attributi RHSA │ `N items`.
- Il nome prende lo spazio rimanente.
- Durante la ricerca digitando compare il badge ` Search: … ` (e `no match` in rosso).
- Un avviso, per esempio dopo F12, Ctrl+B, Alt+I, Ctrl+F9 o F4, sostituisce la riga fino al tasto successivo.

**Barra dei tasti** (v1.12, `keybar.go`): voci per priorità, **quante ne entrano** nella larghezza (alla prima che non entra si ferma): F4 Edit · F6 Move · Del Delete · F9 Zip · F12 Compare · F8 Queue (v1.19) · Ctrl+A Select · Ctrl+C Copy · Ctrl+X Cut · Ctrl+V Paste (v1.29) · Ctrl+T Tree · Ctrl+K Prefix · Ctrl+R Caps · Ctrl+U Swap · Ctrl+B Flat · Alt+F7 Find · Ctrl+F7 Filter · Alt+U Extract · Alt+V Drives · Ctrl+F2 Keys · Alt+O Sort · Alt+D Reverse · Alt+H Hidden · Ctrl+F9 Colours · Alt+I Icons · Ctrl+L Refresh (v1.22) · Shift+X Drive X: · Alt+L Go to. A 80 colonne 9 voci, a 120 14, a 200 21, tutte e 28 da 277 (v1.22). **Mai** F2, F3, F5, F7 (F10 non fa nulla dalla v1.16). Dalla v1.17 `Ctrl+` è scritto `C+` con la lettera minuscola (`C+a`, `C+F7`); il riepilogo usa i nomi completi. **Clic** su una voce = evento del tasto passato a `FM.keys`, il focus resta al pannello; Shift+X non è cliccabile.

**Riepilogo dei tasti (Ctrl+F2, v1.12)**: finestra con **tutti** i tasti (sezioni Navigation, Search and selection, Files, View, Program); righe ≤ 76 celle, altezza limitata allo schermo con scorrimento; si chiude con Esc, Invio, F2, `q`. Un test verifica che ogni voce della barra vi compaia.

**Cursore di testo**: trattino basso lampeggiante.

**Profilo Windows Terminal** (`windows-terminal/`)
- `gofm-terminal-profile.json`: fragment con **Cascadia Mono NF** 11, schema "gofm Navy" e cursore `underscore`.
- `install-gofm.ps1 [-AddToPath]`: copia l'eseguibile in `%LOCALAPPDATA%\Programs\gofm` e il fragment in `…\Windows Terminal\Fragments\gofm\`; se Cascadia Mono NF manca lo segnala (non installa font).

**Finestre di dialogo**: messaggi (Modal) e conferme; richieste di testo in un Form 76×7. Con Invio l'azione va rimandata con `go app.QueueUpdateDraw(accept)` per un problema di focus di tview. Ogni testo derivato da nomi di file va passato per `tview.Escape`.
- **Focus alla chiusura** (bug corretto nella v1.10): `Pages.RemovePage` rimette il focus sul primo elemento del layout, il pannello sinistro, che diventa attivo. `closeModal` memorizza il pannello attivo prima di `RemovePage` e poi chiama `setActive(active, true)`.

### 3. Luoghi e navigazione

- **Luoghi possibili**: elenco unità (`dir=""`), elenco share (`\\server`, con `NetShareEnum`; `C$` e `ADMIN$` solo con Alt+H), cartella (anche UNC), interno di un archivio .zip/.7z, vista piatta.
- **Cartella superiore** (calcolata con logica di stringhe): `C:\` porta all'elenco unità; `\\srv\sh\` porta all'elenco share; `\\srv` porta all'elenco unità.
- **Cambio cartella**: se la lettura fallisce, si ripristina lo stato precedente.
- **Cursore dopo un caricamento (v1.18, `firstRow`)**: sul nome richiesto; senza nome (entrata in cartella, unità, archivio, Alt+L, Shift+lettera, chiusura di vista piatta e albero) sulla **prima voce dopo `..`** (`..` se la cartella è vuota). Risalendo (←, Backspace, `..`) sulla cartella lasciata.
- **Rilettura**: il cursore resta sullo stesso elemento; se è sparito va al successivo ancora presente, altrimenti al precedente. Lo scorrimento viene mantenuto.

### 4. Tasti

| Tasto | Azione |
|---|---|
| ↑ ↓ PgUp PgDn Home End | cursore |
| → | entra in cartella, unità o share; apre .zip/.7z; su un file normale niente |
| ← | cartella superiore o uscita dall'archivio |
| Backspace | cancella un carattere della ricerca, altrimenti cartella superiore |
| Invio / **doppio clic** | apre la cartella; nell'archivio mostra l'anteprima; altrimenti apre il file con il programma associato (doppio clic dalla v1.18) |
| Tab | cambia pannello |
| lettere **minuscole** e altri caratteri (anche `*`) | ricerca digitando (prima per inizio del nome, poi per contenimento; azzerata dopo 1,5 s) |
| **Shift+lettera** (maiuscola A–Z) | va all'unità, nell'ultima cartella usata lì. Indistinguibile dal Blocco Maiuscole: con Blocco Maiuscole attivo ogni lettera cambia unità |
| **Ctrl+A** | nulla selezionato: seleziona tutto (file e cartelle); altrimenti **inverte** (v1.12, sostituisce `*` e Alt+A) |
| **Ctrl+B** | vista piatta sì/no (§5.10) |
| **Ctrl+T** | vista ad albero sì/no (§5.15, v1.14) |
| **Ctrl+U** | scambia i due pannelli, evidenziazione sullo stesso lato (§5.20, v1.18) |
| **Ctrl+R** | iniziali maiuscole nei nomi (§5.20, v1.18) |
| **Ctrl+K** | prefisso ai nomi (§5.16, v1.14); le altre Ctrl+lettera non fanno nulla (Ctrl+C non chiude) |
| Ctrl+→ (pannello sinistro) / Ctrl+← (pannello destro) | stesso luogo nel pannello opposto |
| **Shift+↑/↓** | inverte la marcatura dell'elemento sotto il cursore e si sposta (v1.15) |
| **Shift+PgUp/PgDn/Home/End** | inverte le righe attraversate, esclusa quella d'arrivo salvo prima/ultima (v1.15) |
| Spazio / Ins | seleziona o deseleziona e scende (Spazio durante la ricerca va nel testo) |
| Esc | termina la ricerca, poi toglie il filtro, poi le selezioni |
| F2 / F3 / F4 / F5 / F6 / F7 / Canc / F9 | rinomina / anteprima / **editor** (v1.12) / copia / sposta / nuova cartella / cancella / zip |
| **Shift+Canc** | cancella senza la prima conferma, anche in rete; resta l'avviso per le sottocartelle (v1.16) |
| **Ctrl+C** / **Ctrl+X** / **Ctrl+V** | copia / taglia negli appunti di Windows (come Esplora) / incolla nella cartella del pannello attivo, anche file di Esplora (v1.29, §5.31); **Ctrl+O** / **Ctrl+I** / **Ctrl+P** uguali (v1.16, §5.18) |
| **Ctrl+W** / Alt+Q | esci (v1.16; F10 non fa più nulla); con operazioni in corso o in coda chiede conferma, Cancel predefinito (v1.19) |
| Clic destro | marca/smarca l'elemento sotto il puntatore e vi porta il cursore (v1.16) |
| F12 | confronto delle cartelle |
| **Alt+F7** / **Ctrl+F7** | cerca / filtro (v1.12; erano Alt+S / Alt+F) |
| Alt+U / Alt+L / Alt+V | estrai / vai a percorso / elenco unità |
| **Ctrl+L** | aggiorna tutto e ridisegna lo schermo (v1.22, §5.24) |
| **Alt+← / Alt+→** | indietro / avanti nello storico delle cartelle del pannello (v1.23, §5.25) |
| Alt+E / Alt+O / **Alt+D** / Alt+H / Alt+R / Alt+I / Alt+Q | stesso luogo nell'altro pannello / tipo di ordinamento / **inverte il senso** (v1.12) / nascosti / aggiorna, rilegge `gofm.ini` (v1.13) e rimisura / icone Nerd Font ↔ simboli / esci |
| **Ctrl+F2** | riepilogo di tutti i tasti (v1.12; era Alt+F1), con la versione nel titolo ` gofm <v> — Keys — Esc to close ` e nella prima riga (v1.19) |
| **Ctrl+F9** | schema di colori successivo (v1.12) |
| **F8** | riquadro delle operazioni: focus, ↑↓ attese, Tab pulsanti Pause/Resume, Cancel, Remove; F8/Esc tornano ai pannelli (§5.21, v1.19; F8 cancellava fino alla v1.11) |
| F1 | nessuna funzione |

**Decodifica dei tasti**
- Ctrl+lettera arriva in due forme, `KeyCtrlA…Z` oppure `Key('A'…'Z')` con `ModCtrl`; Ctrl+Alt va escluso perché è AltGr.
- Alt+lettera arriva come `KeyRune` con `ModAlt`.
- Tasti funzione con Ctrl/Alt (`KeyF1…F64` con `ModCtrl`/`ModAlt`) controllati **prima** di quelli semplici; le combinazioni non assegnate non fanno nulla (Ctrl+F7 non ricade su F7).

Le operazioni agiscono sui selezionati, altrimenti sull'elemento sotto il cursore.

### 5. Funzioni

#### 5.1 Copia e spostamento (F5/F6)
- Nessuna richiesta di destinazione: si copia sempre nella cartella dell'altro pannello. Se l'altro pannello non è una cartella su disco: `The destination is the other panel:\nopen a folder on disk there first.`
- Controlli bloccanti:
  - origine e destinazione coincidono;
  - cartella copiata dentro sé stessa;
  - elemento di tipo diverso con lo stesso nome;
  - nomi doppi nella selezione (vista piatta).
- **Copia su sé stessi (v1.15)**, non più blocco: per ogni elemento con origine = destinazione o cartella che finirebbe dentro sé stessa una domanda `<motivo> (i of n)` + percorso + `It cannot be copied onto itself.` (`moved` per F6) + `Skip it and go on with the others?`: **Skip** (predefinito) / Skip all / Cancel (Esc); se non resta nulla avviso `Copy: nothing to do, every item was skipped`. Poi la domanda sulle cartelle omonime.
- **Cartelle omonime (v1.13)**: se per elementi che sono cartelle (`Lstat`) la destinazione esiste già come cartella (`sameNameFolders`), **una sola domanda** prima di iniziare (`askMerge`): `A folder with the same name already exists in` / `N folders with the same name already exist in` + destinazione + nomi (max 8, `… and N more`) + `Merge the contents? Files that exist in both are asked about one by one.` + `Cancel stops the whole operation.`; **Merge** (predefinito) / **Cancel**; Cancel o Esc annullano l'intera operazione. Vale per F5 e F6 e per l'estrazione (seguito `You will then be asked about existing files.`), dove dopo Merge resta la domanda Overwrite / Skip existing / Cancel. Estrazione completa: contano la destinazione stessa (se diversa dall'altro pannello e non vuota) e le cartelle di primo livello dell'archivio (`archiveTopFolders`); selezione nell'archivio: le cartelle selezionate.
- **Preparazione in un solo percorso (v1.17, `scan.go`)**: fase `Reading the folders…`: ogni cartella sorgente letta una volta; se la cartella esiste nella destinazione, letta una volta e confrontata per nome in memoria (minuscole su Windows); informazioni da `DirEntry.Info()` (su Windows nessuna stat per file); somma, dimensioni per coppia, conflitti; il motore (`copyPlan`/`movePlan`, `copier.addNode`) riusa l'albero e crea le cartelle nuove con `Mkdir`; spostamento verso un nome libero sulla stessa unità (`sameVolume`) non letto.
- **File già presenti (v1.12)**: trovati da `scan` (prima `findConflicts`, ora suo involucro): ogni **file** già esistente, anche dentro le cartelle omonime (che vengono unite). Una domanda per file con dimensione e data delle due copie (`(newer)` sulla più recente di oltre 2 s): **Skip** (predefinito), Skip all, Overwrite, Overwrite all, Cancel/Esc. Tutte le domande arrivano **prima** della copia (`askSync` dal lavoro in background). I file saltati (`opCtx.skip`) restano dove sono; gli altri procedono. Negli spostamenti `removeExcept` lascia nella sorgente solo i file saltati. L'estrazione dagli archivi mantiene la domanda unica Overwrite / Skip existing / Cancel.
- **Motore di copia**:
  - un unico motore per tutta la selezione, 4 file in parallelo, un solo file ≥ 64 MB alla volta;
  - su Windows `CopyFileExW` con callback di avanzamento e annullamento (`PROGRESS_CANCEL`), `COPY_FILE_NO_BUFFERING` per file ≥ 256 MB, percorsi `\\?\`;
  - altrove copia con buffer da 1 MB (dalla v1.23 da un `sync.Pool` e davvero usato: destinazione avvolta per nascondere `ReadFrom`).
- Lo **spostamento** rinomina subito ciò che può (stessa unità) e copia il resto; l'origine viene eliminata solo per gli elementi copiati completamente.
- Avanzamento: finestra ` Working ` con barra da 60 caratteri, percentuale, `X of Y · velocità/s · m:ss left` (velocità media sugli ultimi 5 s) e pulsante Cancel. **Copia, spostamento e incolla** dalla v1.19 non la usano: girano nel **riquadro delle operazioni** in coda, con Pause/Resume, Cancel, Remove (§5.21).

#### 5.2 Altre operazioni
- **F2**: rinomina; non accetta `\ / . ..` né `: * ? " < > |`; in vista piatta il file resta nella sua sottocartella.
- **F7**: crea la cartella con `MkdirAll`.
- **F4 (v1.12)**: editor esterno sul file sotto il cursore: `GOFM_EDITOR`, altrimenti `editor` di `gofm.ini` (v1.13), altrimenti `notepad.exe` (programma, anche tra virgolette o con spazi se esiste, più argomenti); avviato con `DETACHED_PROCESS`, senza attenderlo; solo editor con finestra. Su cartelle e dentro gli archivi un messaggio.
- **Canc** (F8 non cancella più, v1.12). Unità **locali**: conferma `Move … to the Recycle Bin?` Yes/No. Unità **di rete** (UNC o unità mappate, `isNetworkLocation`): `Delete … PERMANENTLY?` con Delete / Cancel, poi cancellazione definitiva (`removeTree`: `RemoveAll`, e se fallisce toglie la sola lettura e riprova). **Seconda conferma (v1.10)** se tra gli elementi ci sono cartelle vere (no link) con almeno una sottocartella: controllo in background (lettura a blocchi di 256, stop alla prima sottocartella), avviso `WARNING: this folder contains subfolders:` / `WARNING: N folders contain subfolders:` con i **soli nomi** (max 8, poi `… and N more`), pulsanti `Move to Recycle Bin` (in rete `Delete permanently`) e `Cancel`. **Pulsante predefinito (v1.13)**: in tutte le conferme di Canc il pulsante che cancella è il primo ed è selezionato (Invio cancella); `deleteDefault` (locale) e `networkDeleteDefault` (rete) in `gofm.ini` possono scegliere `cancel` (`confirmDefault` + `Modal.SetFocus`); `networkDelete = off` disattiva Canc sulle unità di rete (messaggio `Deleting on network drives is turned off`). Fino alla v1.12 il predefinito era Cancel in rete e nella seconda conferma. Cestino: `SHFileOperationW`, flag ALLOWUNDO, NOCONFIRMATION, SILENT, NOERRORUI e WANTNUKEWARNING.
- **F9**: crea uno ZIP (Deflate, nomi in UTF-8) nella cartella dell'altro pannello.

#### 5.3 Archivi
- → apre .zip/.7z come una cartella; F5 o Alt+U estraggono la selezione nell'altro pannello.
- Alt+U su un archivio estrae tutto; se l'archivio ha un'unica cartella radice non crea una cartella doppia.
- Protezione Zip Slip; i link vengono saltati.
- Archivi cifrati: `archive is password-protected (not supported)`.
- Nomi ZIP in codepage OEM decodificati con `GetOEMCP`.

#### 5.4 Ricerca (Alt+F7) e filtro (Ctrl+F7)
- Ricerca: nome con caratteri jolly e/o testo contenuto (a blocchi di 256 KB), massimo 2000 risultati.
- Filtro: `testo` oppure `*.ext`.

#### 5.5 Anteprima (F3)
- Testo fino a 512 KB: UTF-8, UTF-16 con BOM, altrimenti Windows-1252.
- File binari: dump esadecimale.
- Archivi: elenco del contenuto.
- Cartelle: dimensione calcolata in modo asincrono.

#### 5.6 Confronto (F12) — v1.10
- Solo **file** elencati, per **nome** (senza maiuscole su Windows), **dimensione** e **data** con tolleranza **2 s** (FAT/exFAT/NAS); 1 ora esatta = differenza; data zero = mai più recente.
- In ogni pannello sostituisce la selezione con: i file **mancanti** nell'altro; per i file presenti in entrambi la copia **più recente** (anche con dimensione diversa); stessa data ±2 s ma dimensione diversa → **entrambe**.
- Avviso: `Compare: left N only here, M newer · right P only here, Q newer` (+ ` · K same date, different size`), oppure `Compare: same files on both sides (name, size, date ±2 s)`.
- Funzione pura `compareSides(left, right, foldCase) compareResult`.

#### 5.7 Selezione
- Totale cumulativo sul bordo superiore.
- Le cartelle selezionate sono misurate in background e la misura si annulla se le deselezioni.

#### 5.8 Aggiornamento automatico
- Usa fsnotify (`ReadDirectoryChangesW`) sulle cartelle di entrambi i pannelli.
- Gli eventi vengono raggruppati: attesa di `max(400 ms, 2 × durata dell'ultima lettura)`.
- Cursore, selezioni e totali vengono mantenuti. Se le notifiche non sono disponibili resta Alt+R.

#### 5.9 UNC
- Alt+L accetta `\\server` (elenco share) e `\\server\share\…`.
- In caso di errore suggerisce di collegare la share con `net use`.

#### 5.10 Vista piatta (Ctrl+B)
- Funziona solo in cartelle su disco.
- Si costruisce in una finestra annullabile e mostra solo i file, con il percorso relativo (`src\deep\util.go`).
- Link e junction non vengono seguiti; i nascosti seguono Alt+H; massimo 200 000 file.
- Ctrl+B di nuovo, oppure ogni cambio di cartella, torna alla vista normale; chiudendo con Ctrl+B il cursore va sul primo elemento (v1.18).
- F5/F6 mettono tutti i file direttamente nella destinazione; i **nomi doppi** non sono più rifiutati: una domanda per ogni file in più (v1.18, §5.20).
- F12 confronta i percorsi relativi; la ricerca digitando confronta il nome del file.
- Dopo un'operazione la lista si rilegge in background (`updating…`).
- Le notifiche osservano solo la cartella radice: le modifiche nelle sottocartelle compaiono con Alt+R.

#### 5.11 Spazio su disco
- `GetDiskFreeSpaceExW` (percorso con `\` finale) oppure `statfs`.
- Misura asincrona, al massimo ogni 2 s per cartella.

#### 5.12 Ctrl+→ / Ctrl+←
La freccia indica il pannello che cambia; nella direzione opposta non succede nulla.

#### 5.12b Tipi di unità (v1.12)
- `GetDriveType`: rete, rimovibile, CD/DVD; i dischi **fissi** su bus USB/1394/SD/MMC (letto con `DeviceIoControl(IOCTL_STORAGE_QUERY_PROPERTY)` su `\\.\X:` aperto con accesso 0) sono **rimovibili**; il resto locale.

#### 5.12c Ordinamento (v1.12)
- `..` in cima, cartelle prima, poi per tipo nel senso del pannello; a parità per nome A→Z (`entryCmp` a tre vie; `entryLess` = `entryCmp < 0`, v1.20). Le cartelle seguono lo stesso criterio; per dimensione con il totale ricorsivo misurato (`dsize`, −1 durante la misura, v1.22, §5.24). Alt+O cambia tipo e riparte dal senso naturale (nome ↑, dimensione e data ↓); Alt+D inverte. Il senso non viene salvato.

#### 5.13 Memoria delle cartelle
- File (v1.13): `state.json` **nella cartella dell'eseguibile** (sostituibile con `GOFM_STATE`); fino alla v1.12 `%APPDATA%\gofm\state.json`, **non importato**. Mai scritto se la cartella non è scrivibile.
- Contenuto: `{version, left, right, active, driveDirs, basicIcons, colorScheme}`.
- Salvataggio atomico a ogni cambio di cartella, a ogni Alt+I e Ctrl+F9, solo se qualcosa è cambiato.
- All'avvio:
  - una cartella che non risponde entro 3 s diventa la cartella corrente;
  - una cartella locale che non esiste più diventa la prima cartella superiore esistente;
  - gli argomenti della riga di comando hanno la precedenza.

##### 5.14 Programma portatile e `gofm.ini` (v1.13, `config.go`)
- **Posizione**: `appDir()` = cartella di `os.Executable()` dopo `EvalSymlinks`; `appDirInfo` (`sync.OnceValues`) calcola una volta cartella e scrivibilità (`dirWritable`: crea e cancella `.gofm-write-test-*`). `findStorage()`: `state.json` / `GOFM_STATE`, `gofm.ini` / `GOFM_CONFIG`.
- **Cartella non scrivibile**: niente stato né impostazioni salvati, `gofm.ini` non creato, file già presenti letti; avviso `The gofm folder is read-only: settings and folders are not saved`. Ogni avvio riparte dai predefiniti.
- **`gofm.ini`**: scritto dall'utente, mai riscritto da gofm; se manca (e si può scrivere) viene creato **tutto commentato**, CRLF, con un blocco di commenti per ogni chiave. Sintassi `chiave = valore`, commenti `#`/`;`, `[sezioni]` ignorate, BOM tolto, chiavi e valori senza maiuscole, virgolette facoltative, `chiave =` = non impostata. Errori (`line N: …`) ignorati riga per riga e mostrati nella barra di stato.
- **Chiavi** (predefinito per primo): `editor` (`notepad.exe`; `GOFM_EDITOR` prevale), `colorScheme` navy|dark|light, `icons` nerd|basic (non impostate = ultimo valore di `state.json`), `showHidden` no|yes, `sortBy` name|size|date (all'avvio nei due pannelli), `deleteDefault` delete|cancel, `networkDelete` permanent|off, `networkDeleteDefault` delete|cancel.
- **Alt+R** (`reloadSettings`): rilegge (ricrea se manca) e applica **solo le chiavi cambiate nel file**, così non annulla Alt+H, Alt+O, Ctrl+F9, Alt+I; avviso `Settings reloaded from gofm.ini`.
- Lo script di installazione copia solo `gofm.exe` in `%LOCALAPPDATA%\Programs\gofm`: reinstallando, `gofm.ini` e `state.json` restano.


##### 5.15 Vista ad albero (Ctrl+T, v1.14, `tree.go`)
- Rifiutata (finestra `Tree`) da archivio, vista piatta, elenco unità ed elenco share.
- L'albero dell'unità (`treeRoot`: `C:\`, `\\srv\share\`, `/`) prende il posto del pannello sinistro, aperto fino alla cartella del pannello attivo; il pannello destro mostra la cartella sotto il cursore **150 ms** dopo che il cursore si ferma (`treeDelay`, timer con contatore di generazione; errore solo nella barra di stato).
- Righe: rientro di 2 spazi per livello, marcatore `U+F054`/`U+F078` (con Alt+I `+`/`-`; nessuno se aperta e senza sottocartelle), icona cartella, nome; figli letti alla prima apertura, solo cartelle, nascoste con Alt+H (flag del pannello sinistro); titolo ` Tree  <radice> `.
- Tasti sull'albero: frecce/PgUp/PgDn/Home/End; → apre o va alla prima sottocartella; ← chiude o va al padre; Backspace padre; Invio/Tab al pannello destro (subito); Shift+lettera altra unità; Alt+H, Alt+R (rilettura), Alt+I, Ctrl+F9, Ctrl+F2, Ctrl+W, Alt+Q; gli altri tasti solo l'avviso `Tree: Tab or Enter moves to the files on the right · Ctrl+T back to two panels`.
- A destra tutto normale salvo F5, F6, F12 ed estrazione della selezione: `This needs the two panels:\nleave the tree view with Ctrl+T first.`. L'albero segue il pannello destro (cambio di cartella → `reveal`; rilettura → ramo riletto); Alt+E/Ctrl+← rivelano la sua cartella.
- Ctrl+T di nuovo: due pannelli, **entrambi sulla cartella evidenziata**. Modalità non salvata; `state.json` registra a sinistra la cartella dell'albero.
- **Fino alla cartella (v1.21)**: `treeView.pin` = ultima cartella di `reveal`; `treeNode.load(nascosti, pin)` elenca sempre le cartelle nascoste sul percorso verso `pin` (`isWithin`), attenuate; le altre seguono Alt+H. Un ramo già letto senza la cartella cercata viene riletto (`refreshNode`, ciò che è aperto sotto resta aperto). `reveal` e Ctrl+T passano il percorso per `longName` (Windows: `GetLongPathName` se contiene `~`; altrove invariato): da `C:\PROGRA~1\...` albero e pannello destro con i nomi lunghi. Prima l'albero si fermava all'ultimo antenato visibile o con lo stesso nome e il pannello destro lo seguiva.

##### 5.16 Prefisso ai nomi (Ctrl+K, v1.14, `prefix.go`)
- Elementi: selezionati (file e cartelle) o quello sotto il cursore; fuori da una cartella su disco i messaggi di sola lettura.
- Finestra 76×14 ` Add a prefix to … `, campo `Prefix: ` con caratteri non validi non digitabili (`\ /`, su Windows anche `: * ? " < > |`), anteprima `<nome> → <prefisso><nome>` (6 righe, poi `… and N more`); vuoto = annulla.
- In background: rinomina nella stessa cartella (vista piatta: la sottocartella resta); nome già esistente = **saltato**. Dopo: nessuna selezione; se saltati, messaggio `Renamed N of M items.` + elenco (max 8), altrimenti avviso `Renamed N items`.


##### 5.17 Barra di scorrimento (v1.15, `scrollbar.go`)
- Sul bordo destro di pannelli e albero, solo se l'elenco non entra: `█` nel colore del bordo, lunghezza `max(1, round(h²/n))`, inizio `round(offset·(h−lung.)/(n−h))`.
- Tasto sinistro premuto sul bordo destro → trascinamento; il cursore va alla riga `round(y·(n−1)/(h−1))`; si aggiorna muovendo con il tasto premuto; il pannello prende il focus.


##### 5.18 Appunti, uscita, clic destro, ultimo prefisso (v1.16, `clipboard.go`)
- Ctrl+O / Ctrl+I: percorsi di `targets()` in `FM.clip` (flag taglio), avviso `<descr> copied — Ctrl+P pastes them into the folder of the active panel` / `<descr> cut — Ctrl+P moves them …`; marcature conservate.
- Ctrl+P: vuoto → `Nothing to paste: copy with Ctrl+O or cut with Ctrl+I first`; elementi spariti tolti (nessuno → `The copied items no longer exist.`); poi `FM.transfer(elementi, cartella del pannello attivo, taglio, dopo)` = la funzione di F5/F6 con tutte le domande; dopo un taglio appunti vuoti. Funziona anche nel pannello destro dell'albero. Appunti interni, persi all'uscita. Ctrl+C/X/V non usati: Ctrl+V è dei terminali (su Windows tcell non segnala l'incolla).
- Ctrl+W e Alt+Q chiudono (`FM.quit`); F10 nulla.
- Clic destro su una riga: `flipMark` (no `..`, unità, share), cursore sulla riga, focus al pannello.
- Ctrl+K propone l'ultimo prefisso della sessione (`FM.lastPrefix`, non salvato).


##### 5.19 Prestazioni (v1.17)
- Misura delle cartelle selezionate: al massimo 3 insieme (`sizeSlots`), posto liberato prima di avvisare l'interfaccia, un solo ridisegno per gruppo di risultati (`renderSoon`).
- `entry.lname` (minuscolo) e `entry.fam` (famiglia) calcolati una volta per voce; `entryLess` con puntatori; stesso ordine di prima.
- `panelTotals`: totali di bordi e barra di stato calcolati una volta dopo ogni `render` (o se cambia il numero di voci/marcature), non a ogni fotogramma.
- Benchmark (`bench_test.go`, Linux): preparazione di F5 su 10 000 file con metà presenti 76,6 → 21,3 ms e 30 106 → 15 105 stat; ordinamento di 200 000 nomi 545 → 148 ms; fotogramma con 200 000 voci 3,08 → 1,05 ms. Resta: `render` ricostruisce tutte le righe (≈ 250 ms con 200 000 voci).

##### 5.20 Novità della v1.18
- **Doppio clic** (`panelView.doubleClick`): `MouseLeftDoubleClick` sulla riga del cursore = `Panel.enter()` (Invio); su un'altra riga sposta solo il cursore; il pannello prende il focus.
- **Ctrl+R** (`capitalize.go`): maiuscola la prima lettera del nome e quella dopo spazio, `_`, `-`; **resto invariato**, **estensione invariata** (cartelle: tutto il nome; `.profile` senza estensione). Selezionati o elemento sotto il cursore, file e cartelle. Nessun cambiamento → avviso. Conferma con anteprima `vecchio → nuovo` (max 6), **Rename** predefinito / Cancel. `renameEach`: nome esistente di un altro file → saltato; stesso file (`os.SameFile`, cambio di sole maiuscole) → rinominato; poi `afterRename` comune a Ctrl+K.
- **Nomi doppi in vista piatta**: `resolveDuplicates` in una goroutine con `askSync`; il primo con un nome è "scelto", per ogni altro `Selected files with the same name (i of n):` + `Chosen:`/`This one:` (percorso relativo alla cartella comune, dimensione, data, `(newer)`); **Skip** (predefinito, tiene lo scelto) / Skip all / Overwrite (prende questo) / Overwrite all / Cancel-Esc (annulla tutto); i file scartati restano nella sorgente; poi `transferPairs` con le domande di sempre.
- **Ctrl+U** (`swapPanels`): scambia i puntatori `fm.left`/`fm.right` e il layout (tutto lo stato viaggia con il pannello, anche le misure in background); evidenziazione sullo stesso lato; stato salvato; avviso `Panels swapped — Ctrl+U to swap them back`; rifiutato con l'albero.
- **Pausa** (nella v1.18 `runTaskEx(…, pausable)`, tolto nella v1.19: ora nel riquadro, §5.21): pulsanti **Pause** → **Resume**, e Cancel; `opCtx.paused` + `waitIfPaused` (passi di 100 ms, esce con Cancel) nei lavoratori prima di ogni file, nel Reader della copia, nella callback di `CopyFileExW`, prima delle rinomine e in `scanNode`; in pausa `PAUSED — press Resume to go on` e campioni della velocità azzerati. Con la copia lato server SMB la pausa può scattare solo a fine file.

##### 5.21 Novità della v1.19
- **Coda (`queue.go`)**: F5, F6, Ctrl+P → `transfer` mette in coda un `job` (titolo `<Copy|Move> <describe> → <dest>`, stati `jobQueued` → `jobAsking` → `jobRunning`, `start`, `opCtx`, misuratore, `cancel`, canale `stopped`). Marcature e misure tolte subito; Ctrl+P dopo un taglio svuota subito gli appunti. Con altre operazioni prima: avviso `Queued: <titolo> (N before it) — F8 shows the operations`. **Una alla volta**, in ordine. Le **domande** partono quando arriva il turno (`startNext` → `start` sulla goroutine dell'interfaccia: `transferJob`, `askSelfCopiesOr`, `askMergeOr`, nomi doppi; file esistenti con `askSync` dalla goroutine del lavoro, fase `Waiting for your answer…`). Ogni uscita chiama `j.finish()` (idempotente: toglie il job, chiude `stopped`, avvia il successivo). Fine: `refreshAll`, callback, avviso `Done: <titolo>` / `Cancelled: <titolo>` o finestra degli errori.
- **Riquadro (`queuePane`)** in `fm.root` tra pannelli (che si accorciano) e barra di stato, solo con operazioni; ticker 250 ms. Bordo ` Operations — F8 ` (+ ` (N waiting, ↑↓ to see them)`), doppio e colore attivo con il focus. Altezza `paneHeight(n) = 2+3+min(max(n,1),3)+1`. Righe: `▶ <titolo>` (+ ` — PAUSED`), barra + `X of Y · velocità · m:ss left` o `PAUSED — Resume to go on` o la fase, file corrente (durante i controlli `waiting for your answer (or checking the folders)…`); lista `N. <titolo>  queued` o `No other operations queued`; pulsanti **Pause**/**Resume**, **Cancel** (in corso), **Remove** (attesa selezionata).
- **F8** (`focusQueue`): senza operazioni `F8: no operations are running or queued`; focus alla lista (con attese) o ai pulsanti. Nel riquadro `queueKeys`: F8/Esc → pannello attivo, Tab/Shift+Tab tra lista e pulsanti; Ctrl+F2, Ctrl+W, Alt+Q passano (`paneGlobalKey`); una finestra aperta dal riquadro gli rende il focus (`backToPane`).
- **Uscita** (`quitQueue`): `An operation is running:\nquit anyway? It is cancelled.` / `N operations running or queued:\nquit anyway? The running one is cancelled.`, **Cancel** predefinito / Quit (scarta le attese, annulla la corrente, attende `stopped` max 5 s).
- Fuori coda (finestra ` Working `): estrazione (anche F5 in archivio), ZIP, cancellazione, vista piatta, ricerca, rinomine. Nessun blocco sui file coinvolti (scelta dell'utente).
- **Colori**: programmi e multimediali scambiati (multimediali verdi). **Versione** nel riepilogo. **Niente ARM64**: solo `gofm.exe` x64; `install-gofm.ps1` avvisa sui PC ARM (emulazione x64 di Windows 11).

##### 5.22 Novità della v1.20 (prestazioni)
- **Ordinamento per indici** (`sortEntries`): `[]int32` di indici ordinato con `slices.SortStableFunc` ed `entryCmp` (tre vie), poi voci messe al loro posto sul posto seguendo i cicli della permutazione (`idx[k] = -1` = già fatto). Con `sort.SliceStable` il 75% del tempo era lo spostamento delle voci (~120 byte, O(n log² n) spostamenti, via reflection). Stesso ordine (`TestSortPointersSameOrder`, `TestSortKeysSameOrder`).
- **`escapeName`** per il testo delle righe di pannelli e albero: `tview.Escape` (espressione regolare) solo se il testo contiene `[`.
- Benchmark su Windows 11 (Ryzen 9 9900X), v1.19 → v1.20: ordinamento di 200 000 voci per nome 145 → 62 ms, per dimensione 126 → 47 ms (memoria invariata); render di 20 000 righe 27 → 22 ms, 400 k → 340 k allocazioni; fotogramma e preparazione della copia invariati.

##### 5.23 Novità della v1.21
- **Albero fino alla cartella**: cartelle nascoste sul percorso elencate e nomi corti 8.3 convertiti nei nomi lunghi (§5.15).
- **CI verde** (commit `f237c54`, prima della versione): `.gitattributes` con `* text=auto eol=lf` (build riproducibile anche da un clone su Windows), `visibleTempDir` nei test che aprono l'albero, attese e sotto-test che tolgono una corsa e una data race.
##### 5.24 Novità della v1.22
- **Cartelle per dimensione**: `measuresAll()` = ordinamento per dimensione su una cartella su disco o in un archivio (non unità, share, vista piatta). `measureFolders()` (da `load` e `setMarks`) avvia `ensureSize` per **ogni** cartella (misura ricorsiva in background, 3 alla volta, come le marcate); altrimenti annulla e dimentica le misure delle non marcate. `sortEntries` imposta `dsize` = totale o −1; `entryCmp` per dimensione confronta `dsize` fra cartelle (cartelle sempre prima dei file). All'arrivo di un totale `resortSoon` → `resort()`: riordino senza rileggere, cursore sullo stesso nome, scorrimento conservato. Colonna `…` poi il totale per ogni cartella; smarcare non annulla. Dentro un archivio totali immediati e riordino subito in `load`. Scelta dell'utente: misurare **tutte** le cartelle (anche in rete).
- **Ctrl+L** (`fullRefresh`), intercettato in `FM.keys` prima di riquadro e albero: `reloadSettings`, `tree.refresh()` se aperto, `resetSizes` e `diskAt` azzerato nei due pannelli, rilettura (con l'albero solo il pannello destro), `recolor`, avviso `Refreshed: folders, settings and screen` (salvo un errore di `gofm.ini`), `Application.Sync()` (ridisegno completo). Con una finestra aperta solo `Sync`. Barra `C+l Refresh` dopo Alt+I; riepilogo nella sezione *View*. Alt+R invariato.
##### 5.25 Novità della v1.23
- **Storico delle cartelle** (`history.go`): per pannello, solo sessione, massimo 100 voci (`histMax`). Voce `histLoc{dir, arch, inner, sel}`; `noteLocation(prevSel)` alla fine di ogni `load` riuscito: stesso luogo della voce corrente → niente (riletture, vista piatta, filtro); altrimenti `sel` della voce lasciata = elemento che aveva il cursore, voci in avanti scartate, nuovo luogo in fondo. **Alt+←/→** (`goHistory(∓1)`, prima di Ctrl+frecce in `FM.keys`): estremi → avviso `History: no previous folder` / `no next folder`; altrimenti `histNav` = vero e `openLoc` (cartella con `tryChdir(dir, sel)`; archivio: stat, `openArchive`, cartella interna esistente, `tryChdir` alla cartella che lo contiene, archivio aperto su `inner` con il cursore su `sel`). Errore → voce tolta, pannello fermo, finestra ` History ` `It no longer exists:` / `It cannot be opened:` + luogo + errore + `It has been removed from the history.` Albero: avviso dell'albero. Scelte dell'utente: per pannello, solo sessione, luogo sparito tolto e pannello fermo. Windows Terminal lega Alt+frecce a *moveFocus*: da verificare.
- **Piccole ottimizzazioni (F)**: ricerca digitando in vista piatta con `filepath.Base` del nome minuscolo già tenuto (200 000 file: 31 → 7 ms per tasto); `copyFileGo` con buffer da `sync.Pool` e `writerOnly` (il buffer prima era ignorato da `io.CopyBuffer` per via di `ReadFrom`: 1 MB allocato per file per nulla; solo fuori da Windows); `entryStyle`, `iconFor`, `iconColor`, `entryKind` con `*entry` (nessun guadagno misurabile).
##### 5.26 Novità della v1.24
- **Tabella virtuale** (`vtable.go`): `panelContent` (`tview.TableContent` + `TableContentReadOnly`) installato con `Table.SetContent`; `GetCell` costruisce le 5 celle di una riga alla prima richiesta (`buildRow`, stesso testo e colori di prima) e le tiene in una mappa svuotata da `render` e oltre 2 000 righe; stile selezionato dell'icona impostato a ogni `GetCell` (tolta `styleCursorIcon`). `render` registra solo l'impaginazione (`nameW`, simboli, `measureAll`, `now`). Marcatura + fotogramma su 200 000 voci: ~390 → **~8,5 ms**, 357 → 0,2 MB (Linux, `BenchmarkMarkAndDraw200k`). Nessun cambiamento visibile.
##### 5.27 Novità della v1.25
- **Ricerca di un testo** (`search`): `WalkDir` in sequenza, candidati numerati letti da 4 goroutine (`searchWorkers`) con buffer propri riusati (`containsBufs`, `fileContainsBuf`; `lowerInto` senza allocazioni per l'ASCII, altrimenti `bytes.ToLower`); stop a ≥ 2000 corrispondenze, ordinamento per indice e taglio: stessi risultati e stesso ordine di prima. 10 000 file: ~800 → ~41 ms, 2,7 GB → 9 MB.
- **Vista piatta** (`flatDir`) e **preparazione delle copie** (`scanNode` + `collectPlan`): fino a 8 cartelle lette insieme (`fanout`: goroutine se c'è un posto, altrimenti nel chiamante); parti riunite nell'ordine di `WalkDir`; totale e conflitti raccolti dopo in ordine di sorgente. Al limite di 200 000 file della vista piatta quali file entrano può variare.
- **Albero**: → su un ramo mai letto lo legge in background (`readTreeChildren`, `loadInBackground`): `…`, gofm risponde, poi il ramo si apre con il cursore fermo; → durante la lettura ignorato. `treeReadAsync` falso nei test senza interfaccia.
##### 5.28 Novità della v1.26
- **Archivi grandi** (misurati prima: ZIP di 200 000 file): `archView.folderTotal` (totali di tutte le cartelle in una passata, alla prima richiesta: ordinamento per dimensione della radice ~1,2 s → ~20 ms; usato da `ensureSize` e da F3), `archView.find` (indice dei nomi), `selectionPicker` (filtro dell'estrazione della selezione con un insieme: ~290 → ~21 ms), cartelle create una volta in `extractFiltered`, `archiveRoots` (Alt+U legge l'archivio una volta). Apertura (~80 ms, libreria `archive/zip`) e navigazione (~3 ms) non toccate: già abbastanza veloci.
##### 5.29 Novità della v1.27
- **Clic sul percorso** (`title.go`): clic sinistro sulla riga del bordo superiore → `titleClick(x)`: colonna → runa del titolo mostrato (`titleShown`, `titleCut`); `…` di un percorso tagliato → Go to (Alt+L) con la cartella del pannello (scelta dell'utente); altrimenti la parte del percorso (`diskParts`: unità, `\\server` = elenco share, `/` su Unix; separatore alla cartella prima; dentro un archivio anche radice dell'archivio e cartelle interne) → `chdir(cartella, cartella successiva)`; cartella corrente e parentesi: nulla.
- **Separatore mobile** (`split.go`): `panelsBox` è uno `splitFlex`; maniglia = bordo sinistro del lato destro, e bordo destro del lato sinistro se non mostra la barra di scorrimento; trascinamento con il mouse (proporzione in millesimi, arrotondata per eccesso), minimo 34 colonne per lato, doppio clic = metà e metà, solo per la sessione (scelte dell'utente: solo mouse, sessione, doppio clic); `fillPanels` all'avvio, con Ctrl+U e con l'albero.
##### 5.32 Novità della v1.30
- **Testo nei campi delle finestre** (`fieldClipboardKey`, su segnalazione dell'utente dopo la 1.29): con il focus su un `InputField`, Ctrl+C/X/V agiscono sul testo selezionato (Shift+frecce o mouse) con gli appunti di Windows (`setText`/`text`, `CF_UNICODETEXT`): il `TextArea` interno del campo (campo non esportato di tview v0.42, letto con reflect+unsafe; un test lo controlla) riceve `SetClipboard(fm.copyText, fm.pasteText)` e il tasto diventa `KeyCtrlQ` / `KeyCtrlX` / `KeyCtrlV` (in Windows Terminal arrivano come lettera con Ctrl, che tview non riconosce); incolla solo la prima riga; senza appunti di Windows `FM.textClip`.
##### 5.31 Novità della v1.29
- **Ctrl+C/X/V** = Ctrl+O/I/P (che restano); barra `Ctrl+C Copy · Ctrl+X Cut · Ctrl+V Paste`. **Appunti di Windows** (`osClipboard`, `sysClip`; `winClipboard` in `sys_windows.go`, `nil` altrove, `memClipboard` nei test da `TestMain`): `CF_HDROP` (DROPFILES di 20 byte, `fWide` = 1) + `Preferred DropEffect` (5 copia, 2 taglio), nessun testo; `OpenClipboard` con 20 tentativi da 10 ms, blocchi `GlobalAlloc` copiati con `RtlMoveMemory`. Avvisi `… copied — Ctrl+V pastes them into the folder of the active panel (or in Explorer)`, `… cut — Ctrl+V moves them …`, `Nothing to paste: copy with Ctrl+C or cut with Ctrl+X first`. Ctrl+V: file degli appunti di Windows (anche da Esplora); altrimenti copia interna, salvo che il numero di sequenza degli appunti sia cambiato dopo la copia di gofm; dopo un taglio dagli appunti `clear` se la sequenza non è cambiata. **Incolla del terminale**: `EnablePaste(true)`, radice `pasteRoot` (incorpora `*tview.Pages`): sulla pagina `main` = Ctrl+V, altrimenti testo al campo. **Ctrl+C con una finestra aperta**: copia dell'evento (tview si ferma solo sull'originale). Scelte dell'utente: versione 1.29, appunti di Windows, Ctrl+O/I/P mantenuti.
##### 5.30 Novità della v1.28
- **Ordine della coda**: pulsanti **Up**, **Down**, **Run now** dopo Remove; nella lista Shift+↑/↓ (`queueMove`, scambio fra le attese) e Ctrl+Enter (`queueRunNow`). Run now: rifiutato se la prima è in `jobAsking`; altrimenti `opCtx.suspended` sulla prima (`waitIfPaused` attende con `paused` o `suspended`: anche a metà file), la scelta in testa e la sospesa subito dopo; `startNext` fa riprendere una prima sospesa (campioni azzerati). Più sospese insieme. Una sospesa fa la domanda sui file presenti solo quando riprende. Lista `— queued` / `— suspended at NN%` / `— cancelling…`. Remove su una sospesa la annulla; l'uscita annulla tutte le partite (5 s in tutto). Scelte dell'utente: pulsanti e tasti, sospensione immediata, subito dopo, più sospese.

### 6. Codice

| File | Contenuto |
|---|---|
| main.go | FM, tasti, finestre, runTask/avanzamento, azioni, confronto, expandPath |
| panel.go | Panel: luoghi, caricamento, rendering, bordi, navigazione, selezione, nextSurvivor, spazio su disco |
| theme.go | tre schemi di colori, `applyScheme`, famiglie per estensione (colore + tipo di icona) |
| icons.go | icone: tipi, glifi Nerd Font, simboli semplici, colore |
| help.go | riepilogo di tutti i tasti (Ctrl+F2) |
| keybar.go | barra dei tasti: priorità, larghezza, clic del mouse |
| editor.go | editor esterno (F4) |
| drives.go | tipi di unità, `isNetworkLocation` |
| statusbar.go | barra di stato |
| copy.go | motore di copia parallelo |
| ops.go | opCtx, percorsi, zip, ricerca |
| archive.go | ZIP/7z, estrazione, albero degli archivi |
| preview.go | anteprima |
| unc.go | percorsi Windows/UNC |
| flat.go | vista piatta |
| state.go | memoria delle cartelle |
| config.go | file accanto all'eseguibile, scrivibilità, `gofm.ini` (v1.13) |
| tree.go | vista ad albero (v1.14) |
| prefix.go | prefisso ai nomi (v1.14); `afterRename` |
| capitalize.go | iniziali maiuscole, Ctrl+R (v1.18) |
| title.go | clic sul percorso (v1.27) |
| split.go | separatore mobile (v1.27) |
| vtable.go | tabella virtuale dei pannelli (v1.24) |
| history.go | storico delle cartelle per pannello, Alt+←/→ (v1.23) |
| queue.go | coda di copia/spostamento/incolla, riquadro delle operazioni, F8, uscita con conferma (v1.19) |
| scrollbar.go | barra di scorrimento e Shift+movimento (v1.15) |
| clipboard.go | appunti (v1.16; appunti di Windows, formato CF_HDROP e incolla del terminale dalla v1.29) e clic destro |
| scan.go | preparazione di copia/spostamento in un solo percorso (v1.17) |
| bench_test.go | benchmark (v1.17) |
| watch.go | aggiornamento automatico |
| sys_windows.go | Win32: unità, attributi, ShellExecute, Cestino, OEM CP, NetShareEnum, CopyFileExW, spazio su disco |
| sys_other.go | equivalenti per Linux/macOS |
| test | `*_test.go` (`v19_test.go` icone, `v110_test.go` confronto, F8, riepilogo, focus), fixture in `testdata/*.7z` |
| scripts/build-release.sh | pacchetto scaricabile: risorse Windows, zip, `.sha256`, note dal CHANGELOG |
| winres/ | `winres.json`, `icon.png` (256), `icon48.png`, `icon32.png` (v1.13), `icon16.png` (metadati Windows) |
| scripts/make-small-icons.py | icone a 32 e 48 px disegnate a pixel (Pillow) |
| v111_test.go | compilatore fissato, risorse Windows |
| v112_test.go | schemi, unità, ordinamento, tasti, barra e clic, editor, conflitti, cancellazione definitiva |
| v129_test.go | formato CF_HDROP, Ctrl+C/X/V con appunti finti, file di Esplora (copia e taglio), riserve, incolla del terminale, Ctrl+C in una finestra, barra; appunti reali solo con `GOFM_TEST_CLIPBOARD=1` |
| v128_test.go | Run now con sospensione e ripresa (copie reali), Up/Down e Shift+↑/↓, Run now rifiutato durante le domande, Remove e uscita con sospese |
| v127_test.go | parti del percorso, clic sul percorso (anche tagliato e negli archivi), trascinamento e doppio clic del separatore, maniglia e barra di scorrimento |
| v126_test.go | totali delle cartelle, indice dei nomi, filtro della selezione uguali a prima; Alt+U ed estrazione della selezione |
| v125_test.go | ricerca, vista piatta e preparazione delle copie in parallelo uguali al riferimento sequenziale; albero in background; `lowerInto` e testo fra due blocchi |
| v124_test.go | tabella virtuale (righe costruite, marcatura dopo render, cache limitata, fuori intervallo, nome troncato) |
| v123_test.go | storico (avanti/indietro con cursore, estremi, cartella sparita, archivi, limite di 100, Ctrl+U, albero), ricerca in vista piatta |
| v122_test.go | cartelle per dimensione (misura, ordine, colonna, Alt+D, smarcatura, uscita dall'ordinamento, archivio, riordino con il cursore), Ctrl+L (pannelli, finestra aperta, albero, riquadro), barra e riepilogo |
| v121_test.go | albero con cartelle nascoste sul percorso (Ctrl+T e ritorno, ramo già letto riletto, Alt+R, cartella mancante) |
| v121_windows_test.go | (solo Windows) albero e pannello destro da un percorso con nomi corti 8.3 |
| v120_test.go | ordinamento per indici uguale al precedente (5 000 voci con chiavi uguali), `escapeName` uguale a `tview.Escape` |
| v119_test.go | colori scambiati, versione nel riepilogo, niente ARM, coda in sequenza, domande alla partenza, riquadro (F8, Pause, Cancel, Remove), uscita con coda, tasti globali dal riquadro |
| v118_test.go | cursore sul primo elemento, doppio clic, Ctrl+R, nomi doppi, Ctrl+U, pausa del motore |
| v117_test.go | scan, copia/spostamento con l'albero, stesso ordinamento, cache delle voci, totali, misura limitata, barra abbreviata |
| v116_test.go | applicazione in esecuzione su schermo simulato (`runUI`, `waitUI`): uscita, appunti, incolla nell'albero, Shift+Canc, ultimo prefisso, clic destro |
| v115_test.go | barra (calcolo, schermo simulato, clic/trascinamento, albero), Shift+movimento, copia su sé stessi |
| v114_test.go | albero (apertura, chiusura, nascosti, rifiuti, F5/F6/F12, albero che segue, uscita, ritardo), prefisso (anteprima, nomi saltati, vista piatta, caratteri non digitabili) |
| v113_test.go | `gofm.ini`, file accanto all'eseguibile, sola lettura, pulsanti di Canc, Merge/Cancel, icone 16/32/48/256 (`TestMain` imposta `GOFM_CONFIG` temporaneo) |

`third_party/go4`: `syncutil` e `readerutil` copiati da go4.org (Apache 2.0), con `replace go4.org => ./third_party/go4`.

### 7. Repository e compilazione

- Repository <https://github.com/rives1/goFm_src> (ramo `main`): `LICENSE`, `README.md`, `CHANGELOG.md`, `THIRD_PARTY_NOTICES.md`, `.gitignore`, `docs/`, `scripts/build-release.sh` e due workflow:
  - `.github/workflows/ci.yml`: sui rami e le pull request; verify, vet e test su Windows e Linux, race detector su Linux, pacchetto come artifact;
  - `.github/workflows/release.yml`: al push di un tag `v<versione>`; verifiche, `bash scripts/build-release.sh "$GITHUB_REF_NAME"` (si ferma se il tag non corrisponde a `main.go` o manca la sezione nel CHANGELOG), `gh release create` con `gofm-<v>-windows.zip` e `.sha256`.
- Pacchetto: cartella `gofm-<v>/` con `gofm.exe` (x64; `gofm-arm64.exe` fino alla v1.18), README, CHANGELOG, LICENSE, THIRD_PARTY_NOTICES, `windows-terminal/`.
- Il repository è nato su Windows (`core.filemode=false`): gli script si lanciano con `bash`.
- **Compilatore (v1.11)**: Go 1.27.3 in `GO_VERSION` dei due workflow (con `GOTOOLCHAIN=local`) e nella riga `toolchain` di `go.mod`; lo script si ferma se `go env GOVERSION` è diverso; un test verifica che workflow e `go.mod` coincidano. Fino alla 1.10 `setup-go` leggeva la riga `go 1.24.0` e usava Go 1.24.0.
- **Metadati Windows (v1.11)**: `go tool go-winres make --arch amd64 --product-version <v> --file-version <v>` da `winres/winres.json` (go-winres v0.3.3, 0BSD, registrato come `tool` in `go.mod`). Versione (ProductName gofm, CompanyName rives, FileDescription, LegalCopyright, OriginalFilename gofm.exe, Comments con il link), manifest `asInvoker` + `longPathAware`, icona originale a due pannelli (256, 48, 32 e 16 px; 32 e 48 dalla v1.13). I `.syso` sono generati dallo script e ignorati da git. Build deterministica (verificato).
- **Note di rilascio**: compilatore, commit e SHA-256 dell'eseguibile. **Build riproducibile**: per la 1.10 verificato che la ricompilazione del commit dia gli stessi byte della Release; per la 1.13 due compilazioni dal tag danno gli stessi byte.
- **Antivirus**: (07/12/2026) le versioni recenti non vengono più segnalate; nessuna segnalazione a Microsoft e nessuna firma del codice (decisione dell'utente). La 1.10 era stata segnalata da Defender come `Trojan:Win32/Bearfoos.B!ml` (euristica ML, falso positivo tipico dei binari Go non firmati). Testo per Microsoft in `microsoft-false-positive-submission.md`. Soluzione stabile non ancora attiva: **firma del codice** (SignPath Foundation o Azure Trusted Signing, serve un account dell'utente).
- `go.mod` è standard. Il `go.sum` è stato costruito da mirror GitHub con un metodo verificato, perché `golang.org` e `sum.golang.org` non erano raggiungibili.
- Compilazione: `GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w"` (nessuna build ARM64 dalla v1.19).
- In un ambiente senza accesso a `golang.org` servono i `replace` verso `github.com/golang/*` oppure un proxy locale (`GOPROXY=file://…`, `GONOPROXY=github.com`).
- Il nome del modulo è `gofm`; per permettere `go install` va cambiato in `github.com/<utente>/gofm`.

### 8. Limiti e parti non verificate

**Limiti**
- F4: solo editor con finestra (avviati staccati dalla console).
- Eseguibili non firmati: possibili falsi positivi degli antivirus.
- Icone: senza un Nerd Font i glifi sono quadratini e il programma non può accorgersene (serve Alt+I); un'icona per famiglia, non per estensione.
- Nessun supporto agli archivi con password né alla creazione di 7z.
- Ricerca per contenuto solo testuale.
- Solo Windows a 64 bit x64 (ARM tramite emulazione x64 di Windows 11).
- Coda: le domande sono modali (mentre una è aperta non si mette in coda altro); nessun blocco sui file in coda; le operazioni fuori coda possono girare insieme a una della coda.
- Ricerca digitando solo con le minuscole; Blocco Maiuscole sconsigliato.
- Ctrl+V arriva come incolla del terminale: senza bracketed paste il percorso incollato arriverebbe come tasti (lì Ctrl+P); appunti senza file né testo: il terminale non manda nulla. Solo file su disco (non elementi virtuali di Esplora).
- Ordinamento per dimensione: misura di tutte le cartelle, lenta e pesante su alberi grandi o share lente; le cartelle cambiano posto mentre si naviga (il cursore segue il suo elemento).
- Storico delle cartelle: solo per la sessione, massimo 100 voci per pannello; un luogo che non si apre (anche una share momentaneamente irraggiungibile) viene tolto.
- Vista piatta: modifiche nelle sottocartelle visibili solo con Alt+R.
- Albero: rami letti all'apertura, aggiornati solo con Alt+R o quando il pannello destro rilegge quella cartella; per copiare o spostare si esce dall'albero.
- Albero: con Ctrl+T da una cartella con un antenato illeggibile (permessi) si ferma all'ultimo antenato leggibile (nascoste e nomi corti 8.3 gestiti dalla v1.21).
- Cartella del programma non scrivibile: nulla viene salvato. Con Alt+R, commentare un valore di `gofm.ini` non ripristina il predefinito fino al riavvio.

**Non verificato su Windows reale** (solo compilato e testato su Linux):
- Cestino, NetShareEnum, CopyFileExW;
- spazio su disco UNC;
- codifica dei tasti nei vari terminali, resa nella console classica;
- script PowerShell di installazione;
- icone Nerd Font a schermo (glifi e larghezze verificati sul file del font);
- icona e proprietà del file in Esplora risorse; effetto dei metadati su Defender (prima verifica con la Release 1.11);
- v1.12: tipi di unità e bus USB, cancellazione su unità di rete, F4 con Notepad, clic sulla barra, decodifica di Alt+F7, Ctrl+F7, Ctrl+F2, Ctrl+F9 e Ctrl+A nei terminali Windows (nella console classica Ctrl+A potrebbe essere intercettato dalla selezione del testo).

- v1.30: testo nei campi delle finestre (selezione con Shift+frecce e mouse, Ctrl+C/X/V da e verso altri programmi) nei terminali Windows. Verificati qui: appunti di testo reali (test).
- v1.29: Ctrl+C/X/V in Windows Terminal e nella console classica; scambio con Esplora nei due sensi (copia e taglio, più file, desktop); console senza bracketed paste. Verificati qui su Windows 11: appunti reali (test) e scambio con il formato .NET/Esplora nei due sensi.
- v1.28: Ctrl+Enter e Shift+↑/↓ nella lista del riquadro nei terminali Windows; Run now durante una copia grande verso una share.
- v1.27: clic sul percorso e trascinamento del separatore nei terminali Windows.
- v1.26 (**verificata dall'utente il 07/12/2026**): archivi grandi (ordinamento per dimensione, F5 di molte cartelle marcate, Alt+U), anche su una share.
- v1.25 (**verificata dall'utente il 07/12/2026**): ricerca di un testo, vista piatta e preparazione di una copia su una share e su un disco meccanico; → nell'albero su una share lenta.
- v1.24 (**verificata dall'utente il 07/12/2026**): pannelli con molti file (vista piatta grande: marcature, scorrimento, PgUp/PgDn, Home/End, barra di scorrimento) nei terminali Windows.
- v1.23 (**verificata dall'utente il 07/12/2026**, Alt+←/→ funzionano anche in Windows Terminal): Alt+←/→ in Windows Terminal (che li lega a *moveFocus* tra riquadri divisi: con un solo riquadro il tasto potrebbe non arrivare; rimedio nel README) e nella console classica; storico con archivi e share.
- v1.19: avviso ARM dello script di installazione ed esecuzione in emulazione x64.
- **Verificato dall'utente su Windows il 07/12/2026**: tutte le prove aperte delle versioni 1.12–1.22 (v1.22 Ctrl+L e ordinamento per dimensione su cartelle grandi e share; v1.21 albero sotto `AppData` e da nomi corti; v1.18 doppio clic, Ctrl+R, Ctrl+U, nomi doppi in vista piatta, pausa verso una share; v1.17 F5/F6 verso una share piena, più veloce della 1.16, Ctrl+A su un NAS; v1.16 Ctrl+I/O/P/W, Shift+Canc, clic destro; v1.15 barra di scorrimento e Shift+frecce; v1.14 Ctrl+T, Ctrl+K, albero in rete lenta; v1.12 tipi di unità, Canc in rete, F4, clic sulla barra, Alt+F7, Ctrl+F7, Ctrl+F2, Ctrl+F9, Ctrl+A); il 05/11/2026 il riquadro della v1.19.
- v1.13: cartella in sola lettura reale (`C:\Program Files`), avvio da collegamento o PATH, `gofm.ini` salvato da Notepad, icone a 32/48 px in Esplora risorse (cache delle icone).

La CI di GitHub su `windows-latest` sarà la prima verifica.
