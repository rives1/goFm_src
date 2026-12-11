# gofm — Documentazione di progetto e specifiche

**Versione documentata:** 1.30 · **Data:** 11/12/2026 · **Licenza:** MIT, © 2026 rives
**Linguaggio:** Go (minimo 1.24; release compilate con **Go 1.27.3**) · **Piattaforma bersaglio:** Windows 64 bit x64 (su ARM tramite l'emulazione x64 di Windows 11; build ARM64 fino alla v1.18) · **Interfaccia:** inglese

---

## Indice

0. [Regole di lavoro](#0-regole-di-lavoro)
1. [Panoramica](#1-panoramica)
2. [Decisioni di progetto](#2-decisioni-di-progetto)
3. [Interfaccia](#3-interfaccia)
4. [Luoghi e navigazione](#4-luoghi-e-navigazione)
5. [Mappa dei tasti](#5-mappa-dei-tasti)
6. [Specifiche funzionali](#6-specifiche-funzionali)
7. [Architettura del codice](#7-architettura-del-codice)
8. [Dettagli specifici di Windows](#8-dettagli-specifici-di-windows)
9. [Dipendenze e compilazione](#9-dipendenze-e-compilazione)
10. [Test](#10-test)
11. [Limiti noti e parti non verificate](#11-limiti-noti-e-parti-non-verificate)
12. [Storico versioni](#12-storico-versioni)
13. [Prompt per rigenerare il programma](#13-prompt-per-rigenerare-il-programma)

---

## 0. Regole di lavoro

- Risposte in **italiano**; interfaccia del programma e README in **inglese**.
- Prima di implementare, chiarire con domande i punti ambigui.
- **A ogni nuova versione** (regola fissata dall'utente nella v1.10) si aggiornano **sempre e tutte**:
  1. `const version` in `main.go`;
  2. `CHANGELOG.md` (sezione `## <versione> — <data>` in cima: è anche il testo della Release su GitHub);
  3. `README.md` (inglese);
  4. questa documentazione: intestazione, sezioni toccate, test (§10), limiti (§11), storico (§12) e **prompt di rigenerazione** (§13);
  5. le **specifiche compatte** (`gofm-<versione>-specifiche-compatte.md`) e il **file di contesto** per proseguire in un'altra chat (regola della v1.15): `gofm-<versione>-contesto-chat.md` nella cartella dei pacchetti e la stessa copia in `docs/contesto-chat.md` nel repository (stato del progetto, cose in sospeso, regole, note sull'ambiente di sviluppo, specifiche compatte); a fine lavoro il file viene anche inviato nella chat;
  6. la **pubblicazione su GitHub** (§9.5): commit con **tutti** i file del repository e tag annotato `v<versione>`; il workflow pubblica la Release con il **pacchetto compilato** pronto da scaricare;
  7. il **pacchetto compilato anche in `goFm_src\dist\`** della copia locale (regola dell'utente del 07/12/2026): cartella `gofm-<versione>\` completa, `gofm-<versione>-windows.zip`, `.sha256` e `release-notes.md`, cioè l'uscita di `scripts/build-release.sh` da un clone pulito del tag; le versioni precedenti già presenti in `dist` restano.
- Licenza **MIT**, "Copyright (c) 2026 rives".

---

## 1. Panoramica

`gofm` è un file manager a doppio pannello per il terminale di Windows (Windows Terminal, `cmd.exe`, PowerShell), nello stile di Midnight Commander / Total Commander. È un singolo eseguibile senza dipendenze esterne (`gofm.exe`, circa 7 MB).

Funzioni principali:

- navigazione con frecce (→ entra, ← risale), ricerca digitando, Shift+lettera per cambiare unità;
- copia, spostamento, rinomina, nuova cartella, eliminazione nel **Cestino di Windows**;
- creazione ed estrazione di **ZIP**, anteprima ed estrazione di **7z**;
- **navigazione dentro gli archivi** come se fossero cartelle, con estrazione dei soli elementi selezionati;
- **percorsi UNC** (`\\server\share`) ed **elenco delle share** di un server;
- **barra di avanzamento** con velocità e tempo residuo stimato;
- copia e spostamento **immediati** verso la cartella dell'altro pannello (senza campo destinazione);
- **totale cumulativo della selezione** sul bordo superiore del pannello, con le cartelle misurate ricorsivamente;
- **Ctrl+→ / Ctrl+←** per portare il percorso del pannello corrente in quello opposto;
- **confronto delle due cartelle (F12)** per nome, dimensione e data: seleziona da entrambi i lati i file mancanti nell'altra cartella e la copia più recente dei file presenti in entrambe;
- **copia ottimizzata per la rete**: ogni file è copiato con il motore di Windows (`CopyFileEx`), i file piccoli fino a 4 alla volta, quelli grandi uno alla volta;
- **tema blu scuro** con **colori per tipo di file**, totale della selezione sul bordo del pannello e dimensione ricorsiva delle cartelle selezionate;
- **aggiornamento automatico** dei due pannelli con le notifiche di modifica del sistema;
- **riepilogo di tutti i tasti (Ctrl+F2)** e **barra dei tasti cliccabile** che mostra quante scorciatoie entrano nella larghezza;
- **tre schemi di colori** (navy, scuro, chiaro) con **Ctrl+F9**; **editor esterno** con **F4**; ordinamento **invertibile** (Alt+D) con freccia nel titolo;
- **conflitti file per file** in copia e spostamento (*Skip*, *Skip all*, *Overwrite*, *Overwrite all*, *Cancel*);
- **cancellazione definitiva** sulle unità di rete (niente Cestino), Cestino sulle unità locali;
- **icone delle unità** per tipo: locale, di rete, rimovibile/USB, CD/DVD;
- **pacchetto scaricabile** pubblicato come Release su GitHub a ogni tag di versione, compilato con un compilatore fissato e **riproducibile byte per byte**;
- **metadati di Windows** negli eseguibili: informazioni di versione, manifest (*asInvoker*) e icona;
- **icone per tipo di file** davanti ai nomi (glifi Nerd Font, oppure simboli semplici con Alt+I);
- **profilo per Windows Terminal** (Cascadia Mono NF, schema "gofm Navy", cursore a trattino basso) con script di installazione;
- **vista piatta (Ctrl+B)**: tutti i file di una cartella e delle sue sottocartelle in un'unica lista, con tutte le operazioni;
- **spazio libero** del disco o della share sul bordo inferiore di ogni pannello;
- **memoria delle cartelle**: alla riapertura i pannelli tornano dove erano;
- **pronto per GitHub** con licenza MIT (sezione 9.4).
- ricerca ricorsiva per nome e contenuto, filtro del pannello, anteprima di testo/binari/archivi;
- colonna del nome che si adatta alla larghezza della finestra, date in formato compatto.

Avvio:

```
gofm.exe                        :: entrambi i pannelli nella cartella corrente
gofm.exe C:\Progetti D:\Backup  :: pannello sinistro e destro
gofm.exe \\nas                  :: un pannello sull'elenco delle share di \\nas
gofm.exe -h | --help | /?       :: stampa "gofm 1.30 — usage: gofm [left_folder] [right_folder]"
```

Un argomento non valido (inesistente o non cartella) viene sostituito dalla cartella corrente.

---

## 2. Decisioni di progetto

Ogni scelta è stata presa con l'utente o motivata esplicitamente.

| Tema | Scelta | Motivo |
|---|---|---|
| Linguaggio | **Go** + `rivo/tview` / `gdamore/tcell` | Un solo `.exe` senza CGO, cross-compilabile, librerie TUI mature. Rust era l'alternativa. |
| Layout | **Doppio pannello** | Richiesta dell'utente (stile MC/TC). |
| Eliminazione | **Cestino** con `SHFileOperationW` + `FOF_ALLOWUNDO` | Recuperabile. `FOF_WANTNUKEWARNING` fa avvisare Windows se un file verrebbe distrutto invece che cestinato (share di rete, file troppo grandi). |
| Lingua UI | **Inglese** | Richiesta dell'utente (v1.1). |
| Frecce | → entra / ← risale; → su un file normale **non fa nulla** | Evita di lanciare programmi per errore. Tab resta il cambio pannello. |
| 7z | **Solo lettura** (anteprima, estrazione) | Non esiste un'implementazione Go pura affidabile in scrittura; crearli richiederebbe 7-Zip installato. |
| Tasti | Le lettere **minuscole** servono alla **ricerca digitando**; **Shift+lettera (maiuscola) = unità** (fino alla v1.7 Ctrl+lettera); i comandi stanno su **F2–F10, F12 e Alt+lettera** | L'utente ha scelto Ctrl+lettera per le unità, quindi i comandi non potevano usare Ctrl. |
| Date | `22/10 16:37` se dell'anno corrente, altrimenti `22/10/2024` | Stile `ls`, 11 caratteri. |
| Share di rete | Percorsi UNC digitabili **e** elenco share con `NetShareEnum` | Richiesta dell'utente. |
| Destinazione di F5/F6 | **Sempre la cartella dell'altro pannello, senza campo da confermare** (anche per l'estrazione con F5 dentro un archivio). Resta la domanda sui file omonimi | Richiesta dell'utente (v1.3). La domanda sui conflitti resta perché è l'unica protezione contro la sovrascrittura. |
| Specchio del percorso | **Ctrl+→ nel pannello sinistro, Ctrl+← nel destro**: la freccia indica il pannello che cambia; nella direzione opposta non succede nulla | Richiesta dell'utente (v1.3); gesto direzionale, Alt+E resta come equivalente non direzionale. |
| Confronto cartelle | **F12**, **solo file** (le cartelle sono ignorate). Dalla v1.10 per **nome, dimensione e data**: seleziona i mancanti dall'altro lato e, per i file presenti in entrambi, **solo la copia più recente**; stessa data e dimensione diversa → entrambe. **Tolleranza 2 s** sulla data | Scelte dell'utente (v1.4: solo nome e mancanti; v1.10: nome+data+dimensione, la più recente, 2 s). Selezionare la sola copia più recente rende sicuro F5 subito dopo (come la sincronizzazione di Total Commander). 2 s è la risoluzione delle date su FAT/exFAT e su molti NAS; uno scarto di **1 ora esatta** (ora legale su FAT) resta una differenza: ignorarlo nasconderebbe anche modifiche reali. |
| Aiuto | F1 non fa nulla (dalla v1.4). Riepilogo dei tasti: **Alt+F1** nella v1.10–1.11 (escludeva i tasti della barra), **Ctrl+F2** dalla v1.12, con **tutti** i tasti | Scelte dell'utente (v1.4, v1.10, v1.12). Dalla v1.12 la barra cambia con la larghezza della finestra, quindi escludere i suoi tasti non avrebbe più senso; un test verifica che ogni voce della barra sia nel riepilogo. |
| Barra dei tasti (v1.12) | Voci per **priorità** (operazioni prima: F4 Edit, F6 Move, Del Delete, F9 Zip, F12 Compare, F8 Queue (v1.19), Ctrl+A Select, Ctrl+C Copy, Ctrl+X Cut, Ctrl+V Paste (v1.29; Ctrl+O/I/P dalla v1.16 alla v1.28), Ctrl+T Tree, Ctrl+K Prefix (v1.14), Ctrl+B Flat, Alt+F7 Find, Ctrl+F7 Filter, Alt+U Extract, Alt+V Drives, Ctrl+F2 Keys, Alt+O Sort, Alt+D Reverse, Alt+H Hidden, Ctrl+F9 Colours, Alt+I Icons, Shift+X Drive X:, Alt+L Go to), **quante ne entrano**; F2, F3, F5, F7, F10 **mai**; **clic del mouse** su una voce = pressione del tasto | Scelte dell'utente (v1.12). Le voci si fermano alla prima che non entra, così l'ordine resta prevedibile. Shift+X è solo un'indicazione (26 tasti): il clic non fa nulla. |
| Tasti cambiati (v1.12) | Ricerca **Alt+S → Alt+F7**; filtro **Alt+F → Ctrl+F7**; seleziona tutto/inverti **Ctrl+A** (tolti `*` e Alt+A); F8 non cancella più (solo **Canc**; dalla v1.19 apre il riquadro delle operazioni); **F4** editor; **Alt+D** inverte l'ordinamento; **Ctrl+F9** schemi di colori | Richieste dell'utente (v1.12). Le combinazioni Ctrl/Alt di un tasto funzione non assegnate non fanno nulla, così Ctrl+F7 non ricade mai su F7. `*` ora va alla ricerca digitando come ogni altro carattere (e non trova nulla). |
| Ctrl+A | Nessuna selezione → **seleziona file e cartelle**; selezione presente → **inverte** | Scelta dell'utente (v1.12): come il vecchio `*` per la selezione completa, con l'inversione di Alt+A al posto della deselezione. |
| Editor (F4) | **Notepad**, oppure `editor` in **`gofm.ini`** (v1.13), oppure il comando nella variabile **`GOFM_EDITOR`**, che prevale (percorso, eventualmente tra virgolette, più argomenti); avviato **staccato** dalla console (`DETACHED_PROCESS`), senza attenderlo | Scelta dell'utente (v1.12). Staccarlo impedisce che un programma da console (es. `code.cmd`) scriva sullo schermo di gofm; per lo stesso motivo gli editor da terminale non sono supportati. Le modifiche salvate compaiono con l'aggiornamento automatico. |
| Ordinamento (v1.12) | **Alt+O** cambia tipo e riparte dal senso naturale (nome A→Z, dimensione e data dal più grande/recente); **Alt+D** inverte; titolo sempre con `sort: <tipo> ↑|↓` (↑ crescente, ↓ decrescente); cartelle sempre prima, `..` in cima; le cartelle seguono lo stesso criterio (per dimensione con le misure ricorsive, v1.22, §6.42) | Scelta dell'utente (v1.12). La freccia indica il senso dei valori, non la posizione: ↑ = dal più piccolo/vecchio/A al più grande/recente/Z. |
| Schemi di colori (v1.12) | Tre schemi: **navy** (principale, quello di sempre), **dark** (grigio neutro), **light** (chiaro); **Ctrl+F9** a rotazione; ricordato in `state.json` | Scelte dell'utente (v1.12). Ogni schema ha il proprio colore di selezione riservato (giallo `#FFE14D` nei due scuri, oro scuro `#986800` nel chiaro, perché il giallo su bianco è illeggibile) e rispetta le soglie WCAG: 4,5:1 per il testo, 3:1 per bordi e icone. Nel chiaro il rosso dell'audio/video è `#D80838` invece di `#CF222E`, per restare ad almeno 120 dal colore di selezione: valori trovati con una ricerca numerica sui vincoli. |
| Conflitti in copia/spostamento (v1.12) | Dopo il conteggio, **una domanda per ogni file esistente**, anche dentro le cartelle unite, con dimensione e data delle due copie: **Skip** (predefinito), **Skip all**, **Overwrite**, **Overwrite all**, **Cancel**; gli altri file procedono comunque. Negli spostamenti i file saltati restano nella sorgente | Scelta dell'utente (v1.12). Le domande arrivano tutte **prima** di iniziare a copiare, così i lavoratori paralleli non vanno messi in pausa e un *Cancel* non lascia copie a metà. Il pulsante predefinito non sovrascrive mai. Fino alla v1.11 la domanda era unica e riguardava solo gli elementi di primo livello: dentro le cartelle unite i file venivano sovrascritti senza chiedere. L'estrazione dagli archivi mantiene la domanda unica. |
| Cancellazione sulle unità di rete (v1.12) | Percorsi UNC e unità mappate: **cancellazione definitiva** (`removeTree`), con conferma esplicita (`PERMANENTLY`; pulsante predefinito `Cancel` nella v1.12, `Delete` dalla v1.13, impostabile); unità locali: Cestino | Richiesta dell'utente (v1.12). Le cartelle di rete non hanno Cestino: Windows le cancellerebbe comunque in modo definitivo, ma con un proprio avviso dopo la conferma di gofm; ora la conferma di gofm dice la verità prima. |
| Programma portatile (v1.13) | `gofm.ini` e `state.json` **nella cartella dell'eseguibile** (`os.Executable` + `EvalSymlinks`), non più in `%APPDATA%\gofm`. Se la cartella **non è scrivibile** non si salva nulla (né stato né impostazioni): i file già presenti si leggono, nessuno viene creato o aggiornato, avviso all'avvio. Nessuna migrazione dal vecchio `state.json`. `GOFM_STATE` e `GOFM_CONFIG` sostituiscono i due percorsi | Richiesta dell'utente (v1.13), con le scelte sul ripiego e sulla migrazione. La scrivibilità si verifica **creando un file di prova**: su Windows i permessi (ACL) non si vedono nei bit del file, e con il manifest *asInvoker* la virtualizzazione di UAC è disattivata, quindi una scrittura in `C:\Program Files` fallisce davvero invece di finire nel VirtualStore. Il profilo di Windows Terminal resta nella cartella `Fragments`: Windows Terminal lo legge solo lì. Interpretazione da confermare: un `gofm.ini` messo a mano in una cartella di sola lettura viene letto. |
| File di impostazioni `gofm.ini` (v1.13) | Testo `chiave = valore`, commenti `#`/`;`, sezioni ignorate, chiavi e valori senza maiuscole, virgolette facoltative; **creato commentato** se manca (righe CRLF, molti commenti per ogni parametro), **mai riscritto** da gofm; separato da `state.json`. Chiavi: `editor`, `colorScheme`, `icons`, `showHidden`, `sortBy`, `deleteDefault`, `networkDelete`, `networkDeleteDefault`. Letto all'avvio e con **Alt+R**, che applica **solo i valori cambiati nel file**. `GOFM_EDITOR` prevale su `editor` | Scelte dell'utente (v1.13). Formato INI perché ammette commenti ed è facile da modificare in Notepad (JSON non ha commenti); nessuna libreria aggiuntiva. File separato da `state.json` perché gofm scrive lo stato a ogni cambio di cartella e cancellerebbe i commenti dell'utente. Con Alt+R si applica solo ciò che è cambiato nel file, altrimenti un semplice aggiornamento annullerebbe Alt+H, Alt+O, Ctrl+F9 o Alt+I. `colorScheme` e `icons` non impostati = ultima scelta salvata in `state.json`; impostati = valgono a ogni avvio. Valori sbagliati e chiavi sconosciute: avviso nella barra di stato con il numero di riga, le altre righe valgono. |
| Ctrl+C/X/V e appunti di Windows (v1.29) | **Ctrl+C** copia, **Ctrl+X** taglia, **Ctrl+V** incolla (Ctrl+O/I/P restano, identici). Gli elementi vanno negli **appunti di Windows** come li mette Esplora risorse: `CF_HDROP` + `Preferred DropEffect` (5 copia, 2 taglia), **nessun testo**; Ctrl+V legge `CF_HDROP` (anche file copiati o tagliati in Esplora; taglio = spostamento, poi appunti svuotati se non sono cambiati). La copia interna di gofm resta come riserva se gli appunti non si possono usare (occupati) e fuori da Windows; se dopo la copia di gofm negli appunti è entrato altro, nulla da incollare. **Incolla del terminale** (bracketed paste, `EnablePaste`): sui pannelli = Ctrl+V, qualunque sia il testo; nelle finestre il testo va al campo. Ctrl+C in una finestra non chiude più il programma. Dalla **v1.30**, **testo nei campi delle finestre**: Ctrl+C/X copiano/tagliano la parte selezionata (Shift+frecce o mouse) negli appunti di Windows come testo, Ctrl+V incolla il testo degli appunti (prima riga) | Richiesta dell'utente (v1.29); il testo nei campi è stato aggiunto nella v1.30, su segnalazione dell'utente dopo la 1.29 (la selezione nel campo si copiava solo negli appunti interni di tview, con Ctrl+Q). appunti di Windows (contro tasti solo interni) e Ctrl+O/I/P mantenuti scelti dall'utente; numero di versione 1.29 confermato (la richiesta diceva 1.28.0, già usata). Nella v1.16 Ctrl+V era stato scartato perché i terminali lo usano per incollare e tcell su Windows non segnalava l'incolla; dalla tcell 2.13 su Windows si usano le sequenze VT (`tscreen`), con il bracketed paste, e Windows Terminal e la console, con dei file negli appunti, incollano un percorso: l'incolla arriva quindi a gofm, che lo tratta come Ctrl+V. Niente testo negli appunti per comportarsi come Esplora (che lo ha tolto per problemi di compatibilità) e perché non serve al terminale. Lettura e scrittura con le API Win32 (§8.1) senza librerie nuove; i test usano appunti finti (`memClipboard`) per non toccare quelli dell'utente. tview chiude il programma con Ctrl+C se la cattura restituisce l'evento originale: con una finestra aperta ora ne passa una copia. |
| Ordine della coda (v1.28) | Nel riquadro delle operazioni: **Up**/**Down** (anche Shift+↑/↓ nella lista) spostano l'operazione scelta fra quelle in attesa; **Run now** (anche Ctrl+Enter) la porta in cima e la avvia: quella in corso viene **sospesa subito**, anche a metà di un file, e messa **subito dopo**; riprende da dove si era fermata quando torna il suo turno. **Più operazioni sospese** insieme. Una sospesa fa le sue domande solo quando riprende. Run now non è possibile mentre l'operazione in corso controlla le cartelle o fa le sue domande | Richiesta dell'utente (v1.28); pulsanti e tasti, sospensione immediata, posizione subito dopo e più sospese insieme scelti dall'utente fra le alternative (solo pulsanti / solo tasti; a fine file; in fondo alla coda; una alla volta). La sospensione è un secondo stato accanto alla pausa (`opCtx.suspended`), così una sospesa che l'utente aveva messo in pausa resta in pausa quando riprende. |
| Clic sul percorso (v1.27) | Un clic su una cartella del percorso nel bordo superiore porta il pannello lì, con il cursore sulla cartella da cui si viene; anche dentro gli archivi (cartelle interne, radice dell'archivio, cartelle sopra). Cartella corrente e parte tra parentesi: nulla. Clic su `…` di un percorso tagliato: **Go to (Alt+L)** con il percorso completo | Richiesta dell'utente (v1.27); comportamento su `…` scelto dall'utente fra Go to, salire di un livello oltre la parte visibile, nulla. Il separatore che segue una cartella appartiene a quella cartella. |
| Separatore mobile (v1.27) | Il bordo fra i pannelli si **trascina con il mouse**; **doppio clic** = metà e metà; larghezza **solo per la sessione**, tenuta come proporzione (segue la finestra); minimo 34 colonne per lato; vale anche con l'albero e dopo Ctrl+U. Maniglia: bordo sinistro del pannello destro, e bordo destro del pannello sinistro solo se quel pannello non mostra la barra di scorrimento | Richiesta dell'utente (v1.27); solo mouse (nessun tasto), solo sessione e doppio clic scelti dall'utente. 34 colonne = bordi + marca e icona + nome di 6 celle + dimensione + data: sotto, le colonne venivano tagliate (visto nella prova dal vivo). Il bordo destro del pannello sinistro è anche la barra di scorrimento (v1.15): lì vince la barra. |
| Archivi grandi (v1.26) | Totali delle cartelle di un archivio calcolati **una volta**, in una passata, alla prima richiesta (`archView.folderTotal`); indice dei nomi (`archView.find`); filtro dell'estrazione della selezione con un insieme (`selectionPicker`); cartelle create una volta durante l'estrazione; Alt+U legge l'archivio una volta per destinazione e cartelle esistenti (`archiveRoots`). Apertura e navigazione **non toccate** | Punto D della valutazione dell'11/11/2026, scelto dall'utente per la 1.26. Le misure su uno ZIP di 200 000 file hanno mostrato che il costo era nella misura delle cartelle (ordinamento per dimensione della radice: ~1,2 s, quadratico) e nel filtro della selezione (~290 ms), non nell'apertura (~80 ms, quasi tutto nella libreria `archive/zip`) né nella navigazione (~3 ms per cartella, nessuna allocazione: i nomi sono già puliti). |
| Letture in parallelo (v1.25) | **Ricerca di un testo**: visita delle cartelle in sequenza, lettura dei file candidati da **4** goroutine, risultati rimessi nell'ordine della visita (stessi risultati di prima, anche con il limite di 2000). **Vista piatta e preparazione delle copie**: fino a **8** cartelle lette insieme (`fanout`), parti riunite nell'ordine di una visita per nome (stessi elenchi e stessi conflitti, nello stesso ordine). **Albero**: → su un ramo mai letto lo legge in background (`…` intanto) | Punti B, C, E della valutazione dell'11/11/2026, scelti dall'utente per la 1.25. 4 lettori come la copia dei file piccoli (v1.17); 8 lettori di cartelle come i thread predefiniti di robocopy: su una share ogni elenco è un giro di rete. L'ordine identico rende i risultati indipendenti da quale lettura finisce prima. Su un disco meccanico le letture parallele possono non convenire (non misurato). |
| Tabella virtuale (v1.24) | La tabella di un pannello legge le celle da `panelContent` (`tview.TableContent`), che le costruisce **solo per le righe che tview disegna** e le tiene in una cache svuotata a ogni `render`; `render` registra solo l'impaginazione | Ottimizzazione A della valutazione dell'11/11/2026, scelta dall'utente per la 1.24. Fino alla 1.23 ogni `render` ricostruiva 5 celle per ogni voce: con 200 000 voci circa 400 ms e 357 MB allocati a ogni marcatura; ora circa 8 ms e 0,2 MB. Nessun cambiamento visibile. |
| Prestazioni (v1.20) | **Ordinamento per indici** (`[]int32` con `slices.SortStableFunc` ed `entryCmp` a tre vie, poi permutazione sul posto) invece di `sort.SliceStable` sulle voci; **`escapeName`**: `tview.Escape` solo per il testo delle righe che contiene `[` | Valutazione richiesta dall'utente (11/11/2026), punti scelti: 2 e 3 (rapidi e misurati). Rimandati: tabella "virtuale" con le sole righe visibili (1, il guadagno maggiore), piccoli interventi (4: nome base in minuscolo per la ricerca digitando in vista piatta, voci passate per puntatore, buffer della copia Go riusato), lettura parallela delle cartelle su share (5). |
| Albero fino alla cartella (v1.21) | Le **cartelle nascoste sul percorso** della cartella aperta sono sempre elencate (attenuate), le altre seguono Alt+H; i percorsi con **nomi corti 8.3** sono convertiti nei nomi lunghi (`GetLongPathName`) prima di aprire l'albero, e il pannello destro li mostra con i nomi lunghi | Scelte dell'utente (11/11/2026): prima gli antenati nascosti, poi i nomi corti. Così l'albero arriva sempre alla cartella senza cambiare Alt+H; prima si fermava all'ultimo antenato visibile e il pannello destro, seguendo il cursore, cambiava cartella. |
| Prestazioni (v1.17) | **Preparazione di copia/spostamento in un solo percorso** (`scan`): ogni cartella sorgente letta una volta e, se esiste la cartella omonima nella destinazione, anche questa letta una volta con confronto dei nomi in memoria; il motore riusa l'albero letto; spostamento verso un nome libero sulla stessa unità non letto affatto. **Misura delle cartelle selezionate** al massimo 3 alla volta e ridisegni raggruppati. **Chiavi di ordinamento** in minuscolo calcolate una volta per voce; **totali** di bordi e barra di stato calcolati una volta per modifica; **famiglia** del file calcolata una volta per voce | Valutazione richiesta dall'utente (02/11/2026), punti scelti: 1, 2, 3, 5, 7, 8. Misure prima/dopo con `bench_test.go` (§10). Esclusi per ora: ricerca per contenuto in parallelo (4), tabella "virtuale" che costruisce solo le righe visibili (6, il guadagno maggiore sugli elenchi enormi ma invasivo), archivi grandi (9), lettura asincrona dei rami dell'albero (10). |
| Barra dei tasti abbreviata (v1.17) | `Ctrl+` scritto **`C+`**, lettera minuscola (`C+a`, `C+F7`); il riepilogo Ctrl+F2 mantiene i nomi completi | Richiesta dell'utente (v1.17): più voci nella stessa larghezza. |
| Appunti di gofm (v1.16) | **Ctrl+O** copia e **Ctrl+I** taglia i selezionati (o l'elemento sotto il cursore) in appunti **interni**; **Ctrl+P** li incolla nella cartella del **pannello attivo**, con tutti i controlli e le domande di F5/F6; dopo un taglio incollato gli appunti si svuotano; avviso nella barra di stato; persi all'uscita | Richiesta e scelte dell'utente (v1.16). Ctrl+C/X/V, chiesti inizialmente, sono stati scartati: **Windows Terminal e la console classica usano Ctrl+V per incollare testo**, quindi il tasto non arriverebbe a gofm, e la libreria del terminale su Windows non segnala l'incolla all'applicazione (`EnablePaste` vuoto in `console_win.go`). Appunti interni e non di Windows (scelta dell'utente): verificabili qui e senza interazioni con Esplora risorse. Ctrl+I in molti terminali vale Tab; su Windows gofm lo distingue, ma nella console classica Ctrl+Tab arriva come Ctrl+I. |
| Uscita (v1.16) | **Ctrl+W** e Alt+Q chiudono subito; **F10 non fa più nulla** | Richiesta dell'utente (v1.16). |
| Shift+Canc (v1.16) | Cancella **senza la prima conferma**: Cestino sulle unità locali, cancellazione definitiva su quelle di rete (anche lì senza conferma); **resta** l'avviso per le cartelle con sottocartelle; `networkDelete = off` resta rispettato | Scelte dell'utente (v1.16). Diverso da Esplora risorse, dove Shift+Canc significa "senza Cestino": qui significa "senza domanda". |
| Clic destro (v1.16) | **Inverte** la marcatura dell'elemento sotto il puntatore e vi porta il cursore; nessun menu | Scelta dell'utente (v1.16). |
| Cursore entrando (v1.18) | Entrando in una cartella, un'unità, un archivio o una sua sottocartella, chiudendo la vista piatta o l'albero: cursore sul **primo elemento dopo `..`** (su `..` se la cartella è vuota). Risalendo (← / Backspace / `..`) resta sulla cartella da cui si esce | Scelte dell'utente (v1.18). Regola unica in `firstRow`, usata da `Panel.load` quando non c'è un nome da selezionare o non viene trovato; le riletture (`reload`) mantengono la posizione come prima (§6.24). |
| Doppio clic (v1.18) | Doppio clic su una riga = **Invio** (cartella, file con il programma associato, anteprima nell'archivio) | Richiesta dell'utente. Il primo clic della coppia ha già portato il cursore sulla riga; se il secondo cade su un'altra riga (due clic veloci su righe diverse) il cursore si sposta soltanto. |
| Iniziali maiuscole (Ctrl+R, v1.18) | Prima lettera di ogni parola maiuscola, parole separate da **spazio, `_`, `-`**; **le altre lettere restano come sono**; **estensione invariata**; selezionati o elemento sotto il cursore, file e cartelle; finestra con **anteprima** (Rename predefinito); nomi esistenti saltati | Scelte dell'utente (v1.18). Lasciare le altre lettere com'erano non rovina sigle (`IVA`) e maiuscole volute. Su Windows un cambio di sole maiuscole è una rinomina normale: `os.SameFile` distingue "il nome esiste già" da "è lo stesso file". |
| Nomi doppi in vista piatta (v1.18) | Al posto del rifiuto, **una domanda per ogni file in più** con lo stesso nome di destinazione: il primo nell'elenco è "scelto"; Skip (predefinito) lo tiene, Overwrite prende questo al suo posto, Skip all / Overwrite all decidono il resto, Cancel annulla tutto | Scelta dell'utente (v1.18): stessa logica e stessi pulsanti dei conflitti con i file già presenti. Il file scartato non viene copiato né spostato. |
| Scambio dei pannelli (Ctrl+U, v1.18) | I due pannelli si scambiano di lato con tutto il loro stato; l'**evidenziazione resta sullo stesso lato** (come Total Commander) | Scelta dell'utente (v1.18). Si scambiano gli oggetti `Panel` (puntatori `fm.left`/`fm.right` e posizione nel layout), non il loro contenuto: le misure delle cartelle e le riletture della vista piatta in background restano legate al pannello giusto. Rifiutato durante l'albero. |
| Pausa (v1.18) | Pulsante **Pause** (diventa **Resume**) per **copia, spostamento e incolla** (nella finestra di avanzamento fino alla v1.18, nel riquadro delle operazioni dalla v1.19); la pausa ferma anche a metà di un file; velocità e tempo residuo ripartono da zero alla ripresa | Scelta dell'utente (v1.18). Attesa in `opCtx.waitIfPaused` (controllo ogni 100 ms, esce subito con Cancel) nei lavoratori prima di ogni file, nel lettore della copia Go, nella callback di `CopyFileExW` (tra un blocco e l'altro), nelle rinomine dello spostamento e nella lettura delle cartelle. Con la copia lato server di SMB Windows può chiamare la callback solo a fine file: la pausa scatta allora con il file successivo. |
| Ultimo prefisso (v1.16) | Ctrl+K ripropone l'ultimo prefisso usato nella sessione; non salvato all'uscita | Richiesta dell'utente (v1.16). |
| Barra di scorrimento (v1.15) | Sul **bordo destro** di pannelli e albero, **solo se l'elenco non entra** nel riquadro: cursore `█` nel colore del bordo, lungo quanto la parte visibile (almeno 1 riga), nella posizione della parte visibile; **clic** o **trascinamento** sul bordo destro portano il cursore al punto corrispondente dell'elenco | Richiesta e scelte dell'utente (v1.15). Il binario è il bordo stesso, così non si perde una colonna. Il clic sposta il cursore (non solo la vista), così la barra di stato e le operazioni seguono il punto scelto. |
| Copia su sé stessi (v1.15) | Elementi che finirebbero su sé stessi (stessa cartella nei due pannelli) o cartelle che finirebbero dentro sé stesse: **una domanda per elemento**, `Skip` (predefinito) / `Skip all` / `Cancel`; gli altri elementi procedono; se sono tutti saltati, solo un avviso. Vale per F5 e F6 | Richiesta e scelte dell'utente (v1.15). Fino alla v1.14 un solo elemento del genere bloccava l'intera operazione con un errore. Non c'è *Overwrite*: copiare un elemento su sé stesso non ha senso. |
| Selezione con Shift (v1.15) | **Shift+↑/↓** invertono la marcatura dell'elemento sotto il cursore e poi si spostano (stile Total Commander: tornando indietro si smarca); **Shift+PgUp/PgDn/Home/End** invertono ogni riga attraversata, esclusa quella d'arrivo, salvo che sia la prima o l'ultima dell'elenco; `..`, unità e share mai | Scelta dell'utente (v1.15). Stesso modello di Spazio/Ins (inversione), quindi nessuna "ancora" da ricordare. L'inclusione della riga d'arrivo agli estremi fa sì che Shift+End selezioni fino all'ultimo elemento compreso. |
| Vista ad albero (Ctrl+T, v1.14) | Il pannello sinistro diventa l'**albero delle cartelle** dell'unità della cartella corrente, aperto fino a quella cartella; il destro mostra la cartella sotto il cursore dell'albero **150 ms dopo** che il cursore si ferma. → apre, ← chiude o sale, Invio/Tab al pannello destro. Ctrl+T di nuovo: due pannelli, **entrambi sulla cartella evidenziata**. Copia, spostamento e confronto rifiutati durante l'albero; Ctrl+T rifiutato da elenco unità, elenco share, archivio e vista piatta; non ricordato all'uscita | Richiesta e scelte dell'utente (v1.14: radice dell'unità, ritardo di 150 ms, F5/F6 disattivati con messaggio, uscita sulla cartella evidenziata, nascosti con Alt+H, rifiuti). Il ritardo evita di leggere ogni cartella attraversata scorrendo (costoso in rete). F5/F6 sono rifiutati perché la destinazione abituale, l'altro pannello, durante l'albero è la cartella da cui si copia. Scelte di Claude, da confermare: rifiuto anche dall'elenco share, nessuna memoria della modalità, sull'albero le operazioni sui file mostrano solo un avviso. L'albero è una tabella propria (non `tview.TreeView`) per avere colori, cursore, bordi e icone uguali ai pannelli. |
| Prefisso ai nomi (Ctrl+K, v1.14) | Testo anteposto ai nomi di **file e cartelle** selezionati (o dell'elemento sotto il cursore), con **anteprima** dei nuovi nomi; testo vuoto = annulla; caratteri non validi rifiutati già alla digitazione; nomi già esistenti **saltati** ed elencati alla fine; nessuna selezione dopo | Richiesta e scelte dell'utente (v1.14). Ctrl+M, chiesto inizialmente, è stato scartato perché nei terminali VT vale CR, cioè Invio: l'utente ha scelto **Ctrl+K**. Le rinomine avvengono in background (finestra ` Working `), come le altre operazioni, così una cartella di rete lenta non blocca l'interfaccia. |
| Cartelle omonime nella destinazione (v1.13) | Copia, spostamento ed estrazione: se nella destinazione esistono già **cartelle con lo stesso nome** di quelle copiate, **una sola domanda** con il loro elenco (max 8, poi `… and N more`): **`Merge`** (predefinito) / **`Cancel`**. *Cancel* o Esc **annullano l'intera operazione** prima che cominci. Dopo *Merge* restano le domande file per file (copia/spostamento) o quella unica dell'estrazione | Richiesta dell'utente (v1.13). Basta controllare il primo livello: le cartelle annidate esistono solo dentro una cartella omonima già segnalata. Predefinito *Merge* perché unire non sovrascrive nulla: ogni file esistente viene comunque chiesto dopo. |
| Pulsante predefinito nelle cancellazioni (v1.13) | Il pulsante selezionato (quello di **Invio**) è quello che **cancella** (`Yes`, `Delete`, `Move to Recycle Bin`, `Delete permanently`), anche per la cancellazione definitiva in rete e per l'avviso sulle sottocartelle; `gofm.ini` può scegliere `cancel`, separatamente per unità locali (`deleteDefault`) e di rete (`networkDeleteDefault`); `networkDelete = off` disattiva Canc sulle unità di rete | Richiesta dell'utente (v1.13). **Rischio segnalato**: con *Delete* predefinito sulla cancellazione definitiva in rete, un Invio di troppo cancella senza rimedio; per questo l'impostazione per la rete è separata. Fino alla v1.12 il predefinito era *Cancel* per la rete e per l'avviso sulle sottocartelle. "Modalità di cancellazione sui dischi di rete" è stata interpretata come `networkDelete` (`permanent`/`off`) più il pulsante predefinito separato. |
| Unità per tipo (v1.12) | Elenco unità con icona ed etichetta per **locale** (`LOCAL`), **di rete** (`NETWORK`), **rimovibile** (`REMOVABLE`: chiavette e dischi USB, schede di memoria) e **CD/DVD** | Richiesta dell'utente (v1.12). `GetDriveType` riconosce rete, rimovibili e ottiche, ma i **dischi USB** risultano "fissi": per questi si interroga il tipo di bus (`IOCTL_STORAGE_QUERY_PROPERTY`, USB, 1394, SD, MMC), senza diritti di amministratore. |
| Cancellazione di cartelle con sottocartelle | Dopo la conferma normale di Canc (F8 fino alla v1.11), una **seconda conferma** con l'**elenco dei nomi** (al massimo 8, poi `… and N more`); pulsante predefinito **Cancel** | Scelta dell'utente (v1.10): solo i nomi, nessun conteggio, così la risposta è immediata anche su share lente. Il controllo legge ogni cartella solo fino alla prima sottocartella, in background. |
| Compilatore | **Go 1.27.3** fissato in `go.mod` (`toolchain go1.27.3`) e in `GO_VERSION` dei due workflow, con `GOTOOLCHAIN=local`; lo script di build rifiuta un altro compilatore e un test controlla che `go.mod` e workflow coincidano. La riga `go 1.24.0` resta come versione **minima** del linguaggio | Richiesta dell'utente (v1.11). Fino alla 1.10 `setup-go` leggeva `go-version-file: go.mod`, cioè la riga `go 1.24.0`, e installava **esattamente Go 1.24.0**, la prima versione della serie, senza le correzioni di sicurezza successive; la serie 1.24 non è più supportata (Go supporta le due ultime versioni maggiori, ora 1.26 e 1.27). Un compilatore esatto rende anche la build **riproducibile**: chiunque può ricompilare gli stessi byte. Scelta la 1.27.3 (ultima stabile) dopo vet, test e race detector superati. |
| Metadati di Windows | Informazioni di versione (`ProductName gofm`, `CompanyName rives`, `FileDescription`, `LegalCopyright`, `OriginalFilename gofm.exe`, `Comments` con il link ai sorgenti, versione `1.11` / `1.11.0.0`), **manifest** (`asInvoker`, nessuna elevazione, `longPathAware`, Windows 10 come sistema supportato) e **icona** (due pannelli nei colori del tema, 256 px e 16 px disegnata a pixel; dalla v1.13 anche **32 e 48 px**, disegnate a pixel da `scripts/make-small-icons.py`). Generati da **go-winres** v0.3.3 (licenza 0BSD), registrato come `tool` in `go.mod`, da `winres/winres.json`; i `.syso` sono creati dallo script di build e non stanno nel repository | Richiesta dell'utente (v1.11) dopo che Defender ha segnalato la 1.10 come `Trojan:Win32/Bearfoos.B!ml`. Gli eseguibili senza firma e senza metadati sono più spesso colpiti dalle euristiche ML degli antivirus: i metadati riducono la probabilità, **non la azzerano**. La soluzione stabile è la **firma del codice** (es. SignPath Foundation, gratuita per l'open source, o Azure Trusted Signing), che richiede un account dell'utente: non ancora attivata. go-winres è uno strumento di build: non finisce nell'eseguibile, quindi non serve in `THIRD_PARTY_NOTICES.md`. |
| Pubblicazione | **Release su GitHub** con lo zip compilato e il suo SHA-256, creata dal workflow `release.yml` al push di un tag `v<versione>`. Commit e tag li prepara Claude nella copia locale, il push lo fa l'utente | Scelta dell'utente (v1.10). Lo zip è compilato da GitHub dai sorgenti pubblicati, quindi verificabile; lo stesso script (`scripts/build-release.sh`) produce il pacchetto in locale e nella CI. |
| Totale della selezione | Cumulativo (in barra di stato fino alla v1.5, sul bordo del pannello dalla v1.6); le cartelle sono misurate **ricorsivamente in background** | Richiesta dell'utente (v1.3); il calcolo asincrono non blocca l'interfaccia su cartelle grandi o di rete. |
| Spostamento tra unità | Copia + eliminazione dell'origine **solo se la copia è riuscita al 100%** | Nessuna perdita di dati possibile. |
| Collegamenti | Symlink e junction **non vengono attraversati** | Evita cicli infiniti (es. "Application Data"). |
| Copia dei file (Windows) | **`CopyFileExW`** invece di un ciclo lettura/scrittura | v1.5, uso principale dell'utente: file grandi tra PC e server e tra server in LAN, a volte in VPN. È il motore di Esplora risorse e robocopy: sceglie l'I/O migliore e, dove server e protocollo lo supportano, delega la copia (copia lato server SMB tra cartelle dello stesso server, ODX sugli storage che lo offrono), così i dati non passano dal PC. Copia anche attributi e date in un solo passaggio. |
| I/O senza cache | `COPY_FILE_NO_BUFFERING` per file **≥ 256 MB** | Raccomandato da Microsoft per trasferimenti molto grandi (equivale a `robocopy /J`): evita di riempire la cache di sistema con dati che non verranno riletti. |
| Parallelismo | **4 file insieme**, ma **un solo file ≥ 64 MB alla volta** | Con molti file piccoli il tempo va nelle attese di rete per ogni file, e il parallelo le sovrappone (come `robocopy /MT`). Più flussi grandi in parallelo non aumentano la banda di un singolo collegamento o disco e su un disco meccanico peggiorano per i salti della testina. |
| Tema | Sfondo **blu scuro `#0A1946`** su tutta l'interfaccia, colori **RGB** (uguali in ogni profilo di terminale; le console a 16 colori usano il colore più vicino) | Richiesta dell'utente (v1.6). |
| Colori dei file | 7 famiglie per estensione; il **giallo `#FFE14D` è riservato** alla selezione e nessuna famiglia gli si avvicina (verificato da un test sulla distanza dei colori) | Richiesta dell'utente (v1.6): il colore di un file non deve mai confondersi con quello di un file selezionato. |
| Totale selezione | Spostato dalla barra di stato al **bordo superiore del pannello**, a destra, sulla stessa riga del percorso | Richiesta dell'utente (v1.6). |
| Tasto `*` | v1.6–1.11: nessuna selezione → seleziona tutto, altrimenti deseleziona tutto. **Tolto nella v1.12**, sostituito da Ctrl+A | Scelte dell'utente (v1.6, v1.12). |
| Cursore | **Trattino basso lampeggiante** (DECSCUSR 3) al posto della barra verticale di Windows Terminal | Scelta dell'utente (v1.6). |
| Font | **Cascadia Mono NF** (dalla v1.9; Cascadia Mono nella v1.6–1.8) tramite un profilo di Windows Terminal: un programma da terminale non può scegliere il font | Scelta dell'utente. La variante **NF** contiene i glifi Nerd Font delle icone; l'utente la installa **a mano** (README, *Font with icons*). Lo script di installazione si limita a segnalarne l'assenza. |
| Icone dei file | Un **carattere** per famiglia di colori (+ cartella, file generico, `..`, unità, share). Insieme predefinito: **glifi Nerd Font**; con **Alt+I** **simboli semplici** della codepage 437, ricordati in `state.json` | Scelta dell'utente (v1.9) fra tre opzioni. Le icone di Esplora risorse sono bitmap e in una cella del terminale non si possono disegnare. Le **emoji** sono state scartate: occupano 2 celle con resa diversa da terminale a terminale e nella console classica diventano `??`, disallineando le colonne. Il Nerd Font dà vere icone ma senza il font mostra quadratini, e un programma da terminale **non può accorgersene**: da qui il tasto esplicito e il ripiego. |
| Colore delle icone | Sempre il **colore della famiglia**, anche sugli elementi selezionati (solo il nome diventa giallo); **sulla riga del cursore del pannello attivo** l'icona prende il colore del testo del cursore `#06122E`; i nascosti hanno l'icona attenuata | Scelta dell'utente (v1.9). Eccezione del cursore: sul ciano `#2AB3C8` **tutte** le famiglie hanno un contrasto fra 1,0:1 e 1,8:1 (illeggibili), mentre `#06122E` arriva a 7,4:1. Sul cursore del pannello inattivo (`#2B3F6E`) le famiglie restano ≥ 3:1 e mantengono il loro colore. |
| Aggiornamento automatico | **Notifiche del sistema** (`ReadDirectoryChangesW` via `fsnotify`) su **entrambi i pannelli**, raggruppate; nessun polling. Alt+R resta per il refresh manuale | Scelta dell'utente (v1.6): costo quasi nullo a cartella ferma; il ritmo si adatta alla lentezza della cartella. |
| Vista piatta | **Ctrl+B** dalla v1.8 (Alt+D nella v1.7); l'elenco delle unità è su **Alt+V** | Scelta dell'utente. |
| Unità su Shift+lettera | La lettera **maiuscola** cambia unità. Il terminale consegna Shift+D come il carattere `D`, senza poterlo distinguere dal Blocco Maiuscole | Scelta dell'utente (v1.8), presa **sapendo le conseguenze**: la ricerca digitando funziona solo con le minuscole (trova comunque i nomi in maiuscolo, perché non distingue maiuscole e minuscole); con il **Blocco Maiuscole attivo** ogni lettera digitata cambia unità. Alternative scartate: Ctrl+lettera (com'era) e Alt+Shift+lettera. |
| Bordo inferiore | Formato compatto ` 12 files 3.4 MB │ 28.5G free (11%) ` | Scelta dell'utente (v1.8) fra tre formati. |
| Copia dalla vista piatta | **Tutti i file nella stessa cartella** di destinazione (`sub\a.txt` → `dest\a.txt`, come Total Commander); nomi doppi nella selezione → **rifiuto** con elenco dei nomi | Scelta dell'utente (v1.7). Il rifiuto evita che due file omonimi si sovrascrivano a vicenda: con la copia parallela l'esito sarebbe casuale. |
| Memoria delle cartelle | Salvataggio a **ogni cambio di cartella** (non solo all'uscita) in `state.json`: in `%APPDATA%\gofm` fino alla v1.12, accanto all'eseguibile dalla v1.13 | Chiudere la finestra del terminale con la X termina il processo senza un'uscita ordinata: salvando subito non si perde nulla. La scrittura avviene solo se qualcosa è cambiato. |
| Avvio con cartelle irraggiungibili | Controllo con **timeout di 3 s** per cartella; poi cartella corrente | Una share su VPN non connessa può bloccare `os.Stat` per decine di secondi. |
| Spazio libero | `GetDiskFreeSpaceExW` (spazio **disponibile all'utente**, rispetta le quote) in background, al massimo ogni 2 s per cartella | Una chiamata su share remota è un giro di rete: non deve bloccare l'interfaccia. |
| Licenza | **MIT**, titolare **rives** | Scelta dell'utente (v1.7). Compatibile con tutte le dipendenze (MIT, BSD-3, Apache-2.0, MPL-2.0). |
| Riquadro delle operazioni e coda (v1.19) | Copia, spostamento e incolla (F5, F6, Ctrl+P) girano in un **riquadro in basso**, sotto i pannelli che si accorciano, invece che in una finestra modale; i pannelli restano utilizzabili. Le nuove operazioni vanno in **coda** e partono una alla volta, nell'ordine; le **domande** di un'operazione (conflitti, cartelle da fondere, copia su sé stessi, nomi doppi) arrivano **quando parte**. Le altre operazioni (estrazione anche con F5 in un archivio, ZIP, cancellazione, vista piatta, ricerca, rinomine) restano modali e non sono in coda | Scelte dell'utente (v1.19). Domande alla partenza: chiedere all'inserimento userebbe uno stato della destinazione che le operazioni precedenti cambiano (es. due copie dello stesso file: la seconda trova il file scritto dalla prima). In sequenza e non in parallelo: due copie verso lo stesso disco si rallentano a vicenda e le loro domande si mescolerebbero. Nessun blocco sui file coinvolti (scelta dell'utente): cancellare o modificare durante una copia ciò che è in coda dà gli errori normali al momento della copia. |
| F8 (v1.19) | **Focus sul riquadro**: ↑↓ nella lista delle operazioni in attesa, Tab ai pulsanti **Pause/Resume**, **Cancel** (l'operazione in corso), **Remove** (quella in attesa selezionata); F8 o Esc tornano ai pannelli; il mouse funziona sui pulsanti. Ctrl+F2, Ctrl+W e Alt+Q funzionano anche dal riquadro; una finestra aperta dal riquadro, chiudendosi, gli restituisce il focus | Scelta dell'utente (v1.19). F8 era libero dalla v1.12. |
| Uscita con operazioni (v1.19) | Ctrl+W/Alt+Q con operazioni in corso o in coda chiedono conferma (**Cancel** predefinito); **Quit** annulla quella in corso (il file a metà viene rimosso), scarta le altre ed esce quando la prima si è fermata (al massimo 5 s) | Scelta dell'utente (v1.19). |
| Colori programmi/multimediali (v1.19) | **Scambiati**: audio e video **verdi**, programmi **rossi** (navy e dark `#5AF78E` / `#FF6B6B`, light `#1A7F37` / `#D80838`) | Richiesta dell'utente: multimediali verdi. Un secondo verde distinto per i programmi non rispetta i vincoli (distanza ≥ 60 tra famiglie, contrasto ≥ 4,5:1): nello schema chiaro servirebbe un verde quasi nero (`#003000`). Lo scambio mantiene tutti i controlli dei test; scelta dell'utente fra le alternative. |
| Versione nel riepilogo (v1.19) | Titolo ` gofm <versione> — Keys — Esc to close ` e prima riga `gofm <versione>` + indirizzo del repository; letta dalla costante `version`, quindi sempre aggiornata | Richiesta dell'utente (v1.19). Un test verifica che il CHANGELOG abbia la sezione della versione. |
| Niente ARM64 (v1.19) | Si compila solo `gofm.exe` x64. Sui PC ARM Windows 11 lo esegue con l'emulazione x64 (Windows 10 su ARM no); lo script di installazione lo segnala | Richiesta dell'utente (v1.19). |
| Cartelle per dimensione (v1.22) | Con l'ordinamento per dimensione **tutte le cartelle** dell'elenco vengono misurate in background (ricorsivamente, al massimo 3 alla volta) e si ordinano per totale, sempre prima dei file; si riposizionano man mano che arrivano le misure, con il cursore che resta sul suo elemento. Una cartella ancora in misura conta come la più piccola | Richiesta dell'utente (v1.22): l'ordinamento deve comprendere anche le cartelle, secondo il criterio attivo. Per nome e per data valeva già; per dimensione Windows dà 0 a ogni cartella, quindi serve la misura. Fra le alternative (misurare tutto, solo i dischi locali, solo le cartelle già misurate, lasciare per nome) l'utente ha scelto **misurare tutto**, sapendo che su alberi grandi o share lente il lavoro è pesante: lasciare l'ordinamento per dimensione lo interrompe. |
| Storico delle cartelle (v1.23) | **Alt+←/Alt+→** indietro/avanti tra i luoghi mostrati dal pannello, come un browser; **uno per pannello**; **solo per la sessione** (al massimo 100 voci); il cursore torna sull'elemento su cui era; un nuovo spostamento dopo essere tornati indietro scarta i luoghi in avanti; sono compresi elenco unità, elenco share e cartelle dentro gli archivi. Luogo che non esiste più o non si apre: **messaggio, tolto dallo storico, il pannello resta dov'è** | Richiesta dell'utente (v1.23, file dei punti aperti); per pannello, solo sessione e comportamento con il luogo sparito scelti dall'utente fra le alternative (storico condiviso; salvato in `state.json`; prosegue alla prima cartella esistente; voce lasciata nello storico). Windows Terminal usa Alt+frecce per spostarsi tra i riquadri divisi (*moveFocus*): da verificare che con un solo riquadro il tasto arrivi a gofm (§11). |
| Ctrl+L (v1.22) | **Aggiornamento completo**: rilegge `gofm.ini`, entrambi i pannelli (o albero e pannello destro), i totali delle cartelle e lo spazio libero, poi **ridisegna tutto lo schermo** (`Application.Sync`). Alt+R resta com'era | Richiesta dell'utente (v1.22) di una funzione che aggiorni i dati e ridisegni la maschera; tasto scelto dall'utente fra Ctrl+L nuovo, Alt+R esteso o entrambi. Ctrl+L è il tasto tradizionale dei terminali per ridisegnare lo schermo ed era libero. |
| Compressione SMB | **Non attivata** | `COPY_FILE_REQUEST_COMPRESSED_TRAFFIC` richiede Windows 11 / Server 2022 e un server che la supporti; su LAN veloce può rallentare. Possibile opzione futura per la VPN. |

---

## 3. Interfaccia

```
╔ C:\Users\me\Documents ═══ 2 selected · 3.8 MB · 3 files ═╗┌ D:\Backup ──────────────────────────────────┐
║  ↑ ..                                    UP              ║│  ↑ ..                               UP       │
║* ► Progetti                          3.8 MB 22/10 16:37  ║│  ► 2025                    <DIR> 05/03/2025  │
║* ¶ relazione f….pdf                  1.2 MB 21/10 09:12  ║│  ▒ archivio.zip          412.0 KB 22/10 10:01 │
║  ♦ setup.exe                        85.3 MB 02/01/2024  ║│                                              │
╚══════════════════════════════════════════════════════════╝└──────────────────────────────────────────────┘
 Search: rel  relazione finale.pdf                         1.2 MB │ 21/10/2026 09:12 │ ---A │     3 items
 F4Edit F6Move DelDelete F9Zip F12Compare Ctrl+ASelect Ctrl+BFlat Alt+F7Find Ctrl+F7Filter Alt+UExtract
```

Schema navy: sfondo blu scuro su tutto; icona e nome colorati per tipo (§3.5, §3.9); selezione in giallo. Il titolo di ogni pannello finisce con `[sort: name ↑]` (omesso nello schema per brevità). Nello schema le icone sono i simboli semplici (Alt+I): i glifi Nerd Font predefiniti non si vedono senza il font. Una schermata reale (v1.8, senza icone) è nel file `screenshot.png`.

### 3.1 Pannelli

- Titolo (bordo superiore, a sinistra): il percorso del luogo, tagliato a sinistra con `…` se troppo lungo; tra parentesi quadre eventuali `filter: …`, **sempre** `sort: name|size|date ↑|↓` (dalla v1.12; prima solo `sort: size|date` se diverso dal nome), `hidden shown`.
- **Bordo inferiore, a destra** (§6.26): ` 12 files 3.4 MB │ 28.5G free (11%) `, cioè numero e dimensione dei file elencati nel pannello, poi lo spazio libero del disco in forma compatta e la percentuale libera. Se lo spazio manca si toglie prima la parte del disco, poi quella dei file. Negli elenchi unità/share non c'è la parte dei file.
- **Vista piatta**: nel titolo `[flat view]`, con `, first 200000` se l'elenco è troncato e `, updating…` durante una rilettura.
- **Totale della selezione** (bordo superiore, a destra, in giallo): ` N selected · <dimensione> · M files ` più ` · counting…` finché una cartella è in misurazione (§6.18). Il percorso viene accorciato per lasciargli spazio; se il pannello è troppo stretto il totale non viene mostrato.
- Pannello attivo (schema navy; gli altri schemi in §3.6): bordo **giallo** `#FFE14D` (doppio), riga del cursore **sfondo `#2AB3C8`, testo `#06122E`**. Pannello inattivo: bordo `#5A6E9A`, riga del cursore **sfondo `#2B3F6E`, testo bianco**. Sotto il cursore il colore del tipo di file è sostituito da quello del cursore; un elemento selezionato resta riconoscibile dall'asterisco `*`. Eccezione: sul cursore del pannello **inattivo** l'icona conserva il colore della famiglia (§3.9).
- Cinque colonne, separate da uno spazio (comportamento di tview):

| Colonna | Larghezza | Contenuto |
|---|---|---|
| Marca | 1 | `*` se marcato, altrimenti spazio |
| Icona | 1 | icona del tipo (§3.9) |
| Nome | `larghezza_interna − 4 − 9 − 11 − 2` (minimo 6), si espande | il nome, senza prefissi (fino alla v1.8 le cartelle erano precedute da `\`); link seguiti da ` ~` |
| Dimensione | 9, allineata a destra | `UP` per `..`; per le unità il tipo (`LOCAL`, `NETWORK`, `REMOVABLE`, `CD/DVD`, dalla v1.12; prima `DRIVE`); `SHARE`; per una cartella `<DIR>`, ma se è **selezionata** il **totale ricorsivo** del suo contenuto (`…` durante la misurazione); per un file la dimensione leggibile |
| Data | 11 | vedi §6.13; vuota se la data è sconosciuta |

- Colori del nome: vedi §3.5. Nascosti `#7F8FB4`; marcati **giallo grassetto** (prevale su tutto). Marca, nome, dimensione e data usano lo stesso colore; l'icona ha il colore della famiglia (§3.9).
- Ordinamento: cartelle sempre prima; poi per nome (senza distinzione maiuscole), dimensione decrescente o data decrescente. La riga `..` è sempre in cima.

### 3.2 Barra di stato (penultima riga)

Stesse regole delle colonne dei pannelli: **colonne a larghezza fissa a destra**, **colonna del nome che occupa lo spazio rimanente** (accorciata con `…` mantenendo l'estensione). Sfondo `#06122E`, un carattere di margine per lato.

| Colonna | Larghezza | Contenuto |
|---|---|---|
| (ricerca) | variabile | durante la ricerca digitando: badge ` Search: <testo> ` (testo scuro su giallo) ed eventualmente `no match` in rosso; riduce la colonna del nome |
| Nome | resto della riga | nome dell'elemento sotto il cursore; per una share ` — <commento>`; vuoto su `..` |
| Dimensione | 9, a destra | dimensione del file; per una cartella `<DIR>` o, se selezionata e misurata, il totale ricorsivo |
| Data | 16 | `gg/mm/aaaa hh:mm` |
| Attributi | 4 | `RHSA` (Windows) |
| Elementi | 11, a destra | `N items` (escluso `..`) |

Le colonne fisse sono separate da ` │ ` e scritte in `#7F8FB4`; il nome in `#D5DEEE`. Dopo F12, Ctrl+B, Alt+I, Ctrl+F9 o F4 un avviso (testo scuro su `#56D4DD`) **sostituisce l'intera riga** fino al tasto successivo (§6.20). Il totale della selezione non è più qui ma sul bordo del pannello (§3.1).

### 3.3 Barra dei tasti (ultima riga)

Primitiva propria (`keyBar`, `keybar.go`, v1.12). Sfondo della barra dello schema; per ogni voce il tasto (testo `keyFg` su `keyBg`, nello schema navy `#06122E` su `#2AB3C8`) seguito dall'etichetta, poi uno spazio; un carattere di margine a sinistra.

- **Voci in ordine di priorità** (`keybarItems`, v1.18): `F4 Edit · F6 Move · Del Delete · F9 Zip · F12 Compare · Ctrl+A Select · Ctrl+C Copy · Ctrl+X Cut · Ctrl+V Paste (v1.29; prima Ctrl+O/I/P) · Ctrl+T Tree · Ctrl+K Prefix · Ctrl+R Caps · Ctrl+U Swap · Ctrl+B Flat · Alt+F7 Find · Ctrl+F7 Filter · Alt+U Extract · Alt+V Drives · Ctrl+F2 Keys · Alt+O Sort · Alt+D Reverse · Alt+H Hidden · Ctrl+F9 Colours · Alt+I Icons · Ctrl+L Refresh (v1.22) · Shift+X Drive X: · Alt+L Go to`; dalla v1.17 nella barra `Ctrl+` è scritto `C+` con la lettera minuscola.
- **Adattamento alla larghezza** (`keybarLayout`): si aggiungono voci finché entrano; alla prima che non entra ci si ferma (niente voci successive più corte "infilate" dopo, per non cambiare l'ordine). Con le 28 voci della v1.22 (F8 Queue dopo F12 Compare dalla v1.19, Ctrl+L Refresh dopo Alt+I Icons dalla v1.22): a 80 colonne entrano le prime 9 (fino a Ctrl+I Cut), a 120 le prime 14 (fino a Ctrl+U Swap), a 200 le prime 21 (fino ad Alt+O Sort); per tutte servono 277 colonne.
- **Mai mostrati**: F2, F3, F5, F7 (scelta dell'utente); dalla v1.16 F10 non ha più funzioni (F8 è tornato in uso nella v1.19: riquadro delle operazioni). Restano nel riepilogo Ctrl+F2.
- **Clic del mouse** (`MouseHandler`): il clic sinistro su una voce costruisce l'evento del tasto (`tcell.NewEventKey`) e lo passa a `FM.keys`, esattamente come una pressione reale; il focus resta sul pannello. Shift+X è solo un'indicazione: il clic non fa nulla. Con una finestra di dialogo aperta il clic arriva alla finestra, non alla barra.

### 3.4 Finestre di dialogo

- **Messaggio**: `tview.Modal` con pulsante `OK`.
- **Conferma**: `tview.Modal` con pulsanti personalizzati (es. `Overwrite` / `Skip existing` / `Cancel`; `Yes` / `No`; `Replace` / `Cancel`). `confirmDefault` (v1.13) sceglie il pulsante selezionato all'apertura (`Modal.SetFocus`), cioè quello che preme Invio.
- **Prefisso (Ctrl+K, v1.14)**: riquadro 76×14 con bordo, titolo ` Add a prefix to "<nome>" ` / ` Add a prefix to N items `, campo `Prefix: ` (i caratteri non validi non si possono digitare: `SetAcceptanceFunc`), pulsanti `OK` / `Cancel` e sotto l'**anteprima** in colore attenuato, aggiornata a ogni tasto: `<nome> → <prefisso><nome>` per i primi 6, poi `… and N more`; a campo vuoto `Type the text to put before the names.` + `An empty text cancels.`. Invio come in §3.4 (azione rimandata con `QueueUpdateDraw`), Esc annulla.
- **Cartelle omonime (v1.13)**: `A folder with the same name already exists in` / `N folders with the same name already exist in` + destinazione + elenco dei nomi (max 8, `… and N more`) + `Merge the contents? <seguito>` + `Cancel stops the whole operation.`; seguito `Files that exist in both are asked about one by one.` (copia/spostamento) oppure `You will then be asked about existing files.` (estrazione); pulsanti **`Merge`** (predefinito) / `Cancel`; Esc = Cancel.
- **Richiesta di testo**: Form 76×7 con un campo e i pulsanti `OK` / `Cancel`; Invio conferma, Esc annulla.
- **Avanzamento**: riquadro 72×12 intitolato ` Working ` con testo e pulsante `Cancel` (anche Esc). Copia, spostamento e incolla non lo usano dalla v1.19: hanno il riquadro delle operazioni (§6.40).
- Tutto il testo derivato da nomi di file passa per `tview.Escape`, altrimenti `[x].txt` verrebbe interpretato come tag di colore.
- Le finestre sono una pila: chiudendo una finestra il focus torna a quella sotto, o al pannello attivo. **Dettaglio tecnico** (bug corretto nella v1.10): `Pages.RemovePage` restituisce il focus alla pagina principale, il cui `Flex` lo passa al primo elemento, cioè al pannello **sinistro**, e il gestore del focus di quel pannello lo rende attivo. `closeModal` memorizza quindi il pannello attivo **prima** di `RemovePage` e poi lo riattiva con `setActive(active, true)`. Dalla v1.19, se la prima finestra della pila è stata aperta con il focus nel riquadro delle operazioni (`backToPane`), chiudendo l'ultima il focus torna al riquadro, se ha ancora operazioni. Fino alla v1.9 la chiusura di qualsiasi finestra aperta dal pannello destro (avanzamento di Ctrl+B, F5, F8, conferme, F3) spostava il focus a sinistra.
- **Riepilogo dei tasti (Ctrl+F2, v1.12; Alt+F1 nella v1.10–1.11)**: TextView con bordo, titolo ` gofm <versione> — Keys — Esc to close ` (dalla v1.19; prima riga `gofm <versione>  https://github.com/rives1/goFm_src`), sezioni *Navigation*, *Search and selection*, *Files*, *View*, *Program*; larghezza adattata al testo (righe ≤ 76 celle, quindi entra in 80 colonne), altezza limitata allo schermo con scorrimento (titolo ` gofm <versione> — Keys — ↑↓ to scroll, Esc to close `). Si chiude con Esc, Invio, F2 o `q`. Dalla v1.12 elenca **tutti** i tasti, compresi quelli della barra (che cambia con la larghezza); un test verifica che ogni voce della barra vi compaia e che i tasti tolti (Alt+F1, Alt+S, Alt+F, `*`, Alt+A) non ci siano. Titoli delle sezioni nel colore di selezione, tasti nel colore delle etichette dello schema.
- **Conflitti in copia/spostamento (v1.12)**: Modal con `A file with this name already exists (i of n):`, il percorso relativo alla destinazione, `New: <dimensione> · <data>` e `Existing: <dimensione> · <data>` (con ` (newer)` sulla copia più recente di oltre 2 s), pulsanti **`Skip`** (primo, quindi predefinito), `Skip all`, `Overwrite`, `Overwrite all`, `Cancel`; Esc = Cancel. La domanda parte dal lavoro in background con `askSync` (`QueueUpdateDraw` + canale) mentre la finestra di avanzamento resta sotto.
- Colori dal tema (§3.6): riquadro dei messaggi `#1E3A78` con pulsanti su `#0A1946`; moduli su `#0A1946` con campi e pulsanti `#1E3A78`; etichette `#8FD3FF`; pulsante attivo invertito.
- **Cursore di testo** nei campi: trattino basso lampeggiante (§3.7).

### 3.5 Colori per tipo di file

Il colore dipende dall'estensione (senza distinzione di maiuscole). In **ogni schema** le famiglie distano almeno 60 tra loro e almeno 120 dal colore di selezione nello spazio RGB, e hanno contrasto ≥ 4,5:1 sullo sfondo e ≥ 3:1 sul cursore del pannello inattivo (controllato dai test per tutti e tre gli schemi). La tabella riporta lo schema **navy**; gli altri in §3.6.

| Famiglia | Colore | Estensioni |
|---|---|---|
| Cartelle | bianco grassetto `#FFFFFF` | — |
| Archivi | rosa `#FF79C6` | `.zip .7z .rar .tar .gz .tgz .bz2 .xz .zst .cab .iso .lz .lzma` |
| Programmi e script | rosso `#FF6B6B` (verde fino alla v1.18) | `.exe .msi .bat .cmd .ps1 .com .vbs .scr .appx .msix .reg` |
| Immagini | orchidea `#C792EA` | `.jpg .jpeg .png .gif .bmp .tif .tiff .svg .webp .ico .heic .raw .cr2 .nef .psd .ai` |
| Documenti | azzurro `#79C0FF` | `.pdf .doc .docx .odt .rtf .txt .md .xls .xlsx .xlsm .ods .csv .ppt .pptx .odp .msg .eml .one` |
| Audio e video | verde `#5AF78E` (rosso fino alla v1.18) | `.mp3 .wav .flac .aac .ogg .m4a .wma .mp4 .mkv .avi .mov .wmv .webm .m4v .mpg .mpeg` |
| Codice, configurazione, log | acquamarina `#4EE6C8` | `.go .py .js .ts .c .cpp .h .hpp .cs .java .rs .json .xml .yaml .yml .ini .cfg .conf .toml .html .htm .css .sql .sh .log` |
| File di sistema e di supporto | grigio-blu `#9AA3B5` | `.dll .sys .bak .tmp .old .dat .db .lnk` |
| Altri file | `#D5DEEE` | — |
| Nascosti/di sistema (attributi) | `#7F8FB4` | prevale sul tipo |
| **Selezionati** | **giallo `#FFE14D` grassetto** | prevale su tutto; riservato |

### 3.6 Schemi di colori (v1.12)

Tre schemi (`schemes` in `theme.go`), scelti con **Ctrl+F9** a rotazione navy → dark → light → navy, con l'avviso `Colours: <nome> — Ctrl+F9 for the next scheme`; la scelta è salvata in `state.json` (`colorScheme`, assente per navy). `applyScheme(i)` imposta le variabili dei colori, i colori delle famiglie e i valori predefiniti di tview (letti quando si crea un elemento: valgono per le finestre aperte dopo); `FM.recolor()` ricolora gli elementi già esistenti (pagine, layout, pannelli con il colore del titolo, barra di stato, barra dei tasti) e ridisegna i pannelli.

| Ruolo | navy (principale) | dark | light |
|---|---|---|---|
| Sfondo | `#0A1946` | `#1E1E1E` | `#F6F8FA` |
| Campi, pulsanti, messaggi | `#1E3A78` | `#333333` | `#E6EAEF` |
| Testo | `#D5DEEE` | `#D4D4D4` | `#1F2328` |
| Secondario / nascosti | `#7F8FB4` | `#8C8C8C` | `#636C76` |
| Cartelle | `#FFFFFF` | `#FFFFFF` | `#000000` |
| Titoli dei pannelli | `#FFFFFF` | `#FFFFFF` | `#1F2328` |
| Bordo inattivo / attivo | `#5A6E9A` / `#FFE14D` | `#707070` / `#FFE14D` | `#808994` / `#0969DA` |
| **Selezione (riservato)** | `#FFE14D` | `#FFE14D` | `#986800` |
| Cursore attivo (sfondo / testo) | `#2AB3C8` / `#06122E` | `#5FA8E8` / `#111111` | `#0969DA` / `#FFFFFF` |
| Cursore inattivo (sfondo / testo) | `#2B3F6E` / `#FFFFFF` | `#3C3C3C` / `#FFFFFF` | `#D8DEE4` / `#1F2328` |
| Barre in basso | `#06122E` | `#121212` | `#E6EAEF` |
| Tasti nella barra (testo / sfondo) | `#06122E` / `#2AB3C8` | `#111111` / `#5FA8E8` | `#FFFFFF` / `#0969DA` |
| Avvisi (testo / sfondo) | `#06122E` / `#56D4DD` | `#111111` / `#7FD1C7` | `#FFFFFF` / `#0969DA` |
| Etichette dei moduli | `#8FD3FF` | `#9CDCFE` | `#0550AE` |
| Errori | `#FF7B72` | `#F48771` | `#B42318` |
| Archivi | `#FF79C6` | come navy | `#BF3989` |
| Programmi e script | `#FF6B6B` | come navy | `#D80838` |
| Immagini | `#C792EA` | come navy | `#8250DF` |
| Documenti | `#79C0FF` | come navy | `#0550AE` |
| Audio e video | `#5AF78E` | come navy | `#1A7F37` |
| Codice, configurazione, log | `#4EE6C8` | come navy | `#0E7C86` |
| Sistema e supporto | `#9AA3B5` | come navy | `#57606A` |

**Soglie verificate dai test per ogni schema** (rapporto di contrasto WCAG): testo, titoli, cartelle, selezione, etichette, testo dei cursori, delle barre, dei tasti, degli avvisi, delle finestre e degli errori ≥ 4,5:1; colonne secondarie della barra di stato, bordi, selezione sul cursore inattivo e icone sul cursore inattivo ≥ 3:1. I colori codificati nei testi con tag di tview (riepilogo dei tasti, avvisi) sono generati dallo schema corrente (`tagColor`).

Tutti i colori sono RGB: in Windows Terminal appaiono esattamente; nella console classica a 16 colori tcell sceglie il colore di tavolozza più vicino (lo sfondo navy diventa il blu scuro standard, e alcune famiglie possono coincidere). Il profilo di Windows Terminal resta con lo schema "gofm Navy": gofm dipinge ogni cella, quindi lo schema del terminale si vede solo nel bordo di 2 pixel.

### 3.7 Cursore

Prima di ogni ridisegno gofm imposta lo stile **trattino basso lampeggiante** (`CursorStyleBlinkingUnderline`, sequenza `ESC [3 q`). Il cursore è visibile solo nei campi di testo. All'uscita tcell ripristina lo stile predefinito del terminale.

### 3.8 Font e profilo di Windows Terminal

Il font è una scelta del terminale. In `windows-terminal/` ci sono:
- `gofm-terminal-profile.json`, un *fragment* di Windows Terminal che aggiunge il profilo **gofm**: avvia `%LOCALAPPDATA%\Programs\gofm\gofm.exe`, font **Cascadia Mono NF 11**, schema **gofm Navy** (sfondo `#0A1946` e 16 colori coerenti con il tema), cursore `underscore`, niente acrilico;
- `install-gofm.ps1`, che copia l'eseguibile giusto (x64 o ARM64) in `%LOCALAPPDATA%\Programs\gofm`, mette il fragment in `%LOCALAPPDATA%\Microsoft\Windows Terminal\Fragments\gofm\gofm.json` e, con `-AddToPath`, aggiunge la cartella al PATH dell'utente. Controlla anche che **Cascadia Mono NF** sia installato (file `CascadiaMonoNF*` in `%WINDIR%\Fonts` o `%LOCALAPPDATA%\Microsoft\Windows\Fonts`) e, se manca, stampa in giallo dove scaricarlo e il suggerimento di Alt+I; **non installa font**. Non servono diritti di amministratore.

Uso: `powershell -ExecutionPolicy Bypass -File install-gofm.ps1 [-AddToPath]`, poi riavviare Windows Terminal e scegliere il profilo **gofm**. File scaricati da Internet possono essere bloccati da Windows: "Proprietà → Sblocca" sullo zip prima di estrarlo, oppure `-ExecutionPolicy Bypass` come sopra.

**Installazione del font (a mano, una volta).** Da <https://github.com/microsoft/cascadia-code/releases> scaricare `CascadiaCode-<versione>.zip`, aprire la cartella `ttf`, clic destro su **`CascadiaMonoNF.ttf`** → **Installa** (o *Installa per tutti gli utenti*). Verificato sulla release 2407.24: il file contiene tutti i 12 glifi usati da gofm, ciascuno largo esattamente una cella (avanzamento 1200 unità come la lettera `M`); il normale `CascadiaMono.ttf` non ne contiene nessuno. Se il profilo indica un font non installato, Windows Terminal lo segnala e usa il font predefinito: le icone appaiono come quadratini finché non si installa il font o si preme Alt+I.

### 3.9 Icone dei file

Davanti a ogni nome c'è un'icona di **una cella**, nella colonna *Icona* (§3.1). Il tipo è quello dei colori (§3.5): stessa tabella di estensioni, senza distinzione di maiuscole.

| Tipo | Nerd Font (predefinito) | Simbolo semplice (Alt+I) | Colore dell'icona |
|---|---|---|---|
| Cartella | `U+F07B` nf-fa-folder | `►` | bianco |
| `..` | `U+F062` nf-fa-arrow_up | `↑` | bianco |
| Unità locale | `U+F0A0` nf-fa-hdd_o | `■` | colore delle cartelle |
| Unità di rete (v1.12) | `U+F0E8` nf-fa-sitemap | `≈` | colore delle cartelle |
| Unità rimovibile / USB (v1.12) | `U+F287` nf-fa-usb | `▬` | colore delle cartelle |
| Unità CD/DVD (v1.12) | `U+F192` nf-fa-dot_circle_o | `○` | colore delle cartelle |
| Share | `U+F233` nf-fa-server | `≡` | bianco (attenuato per `C$`, `ADMIN$`) |
| Archivi | `U+F1C6` nf-fa-file_archive_o | `▒` | `#FF79C6` |
| Programmi e script | `U+F120` nf-fa-terminal | `♦` | `#FF6B6B` |
| Immagini | `U+F1C5` nf-fa-file_image_o | `☼` | `#C792EA` |
| Documenti | `U+F0F6` nf-fa-file_text_o | `¶` | `#79C0FF` |
| Audio e video | `U+F144` nf-fa-play_circle | `♫` | `#5AF78E` |
| Codice, configurazione, log | `U+F1C9` nf-fa-file_code_o | `§` | `#4EE6C8` |
| Sistema e supporto | `U+F013` nf-fa-cog | `◘` | `#9AA3B5` |
| Altri file | `U+F016` nf-fa-file_o | `·` | `#D5DEEE` |

- **Glifi Nerd Font**: dall'intervallo Font Awesome (`U+F000`–`U+F2E0`), che i Nerd Font mantengono invariato dalla v2; sono nell'area a uso privato di Unicode, quindi esistono **solo** nei font patchati. Nella variante *Mono* di un Nerd Font sono larghi una cella; la colonna *Icona* è comunque seguita da uno spazio, così anche un glifo che sborda leggermente non copre il nome.
- **Simboli semplici**: tutti della codepage 437 (presenti in Cascadia Mono, Consolas, Lucida Console), quindi funzionano anche nella **console classica**. Nessuno ha una forma emoji predefinita.
- **Larghezza**: entrambi gli insiemi misurano 1 cella con `uniseg` (verificato dai test), la stessa misura usata da tview per allineare le colonne.
- **Colore**: quello della famiglia anche quando l'elemento è **selezionato** (solo marca e nome diventano gialli); icona **attenuata** (`#7F8FB4`) per gli elementi nascosti, come il loro nome; sulla **riga del cursore del pannello attivo** colore del testo del cursore `#06122E`, perché sul ciano tutte le famiglie scendono sotto 2:1 di contrasto; sulla riga del cursore del pannello **inattivo** colore della famiglia su `#2B3F6E` (contrasto ≥ 3:1, verificato dai test).
- **Alt+I** passa da un insieme all'altro, ridisegna i due pannelli, mostra l'avviso `Icons: basic symbols — Alt+I for Nerd Font icons` (o `Icons: Nerd Font (needs e.g. Cascadia Mono NF) — Alt+I for basic symbols`) e salva subito la scelta in `state.json` (§6.27).
- **Implementazione**: tview colora tutta la riga del cursore con il colore di primo piano della tabella, a meno che la cella abbia un proprio `SelectedStyle`. Prima di ogni disegno `Panel.styleCursorIcon()` imposta lo `SelectedStyle` della sola cella icona della riga del cursore in base al pannello attivo: costo costante, nessuna ricostruzione delle righe al cambio di pannello.

---

## 4. Luoghi e navigazione

Un pannello si trova sempre in uno di quattro tipi di luogo:

```mermaid
stateDiagram-v2
    direction LR
    Unita: Elenco unità ("")
    Share: Elenco share (\\server)
    Cartella: Cartella su disco
    Archivio: Dentro .zip / .7z

    Unita --> Cartella: → / Invio su C:\
    Cartella --> Unita: ← dalla radice C:\
    Share --> Cartella: → / Invio su una share
    Cartella --> Share: ← dalla radice \\server\share
    Share --> Unita: ←
    Cartella --> Archivio: → su .zip/.7z
    Archivio --> Archivio: → / ← nelle sottocartelle
    Archivio --> Cartella: ← dalla radice dell'archivio
```

| Luogo | Campo `dir` | Operazioni su file |
|---|---|---|
| Elenco unità | `""` (solo Windows) | no |
| Elenco share | `\\server` (solo Windows) | no |
| Cartella | percorso assoluto, anche `\\server\share\…` | sì |
| Archivio | cartella che contiene l'archivio + stato `arch` (percorso, voci, cartella interna) | sola lettura: anteprima ed estrazione |

### 4.1 Regole del "padre"

Calcolate con pura manipolazione di stringhe (testabili ovunque):

| Da | A | Selezione dopo il salto |
|---|---|---|
| `C:\Users\me` | `C:\Users` | `me` |
| `C:\Users` | `C:\` | `Users` |
| `C:\` | elenco unità | `C:\` |
| `\\nas\docs\a\b` | `\\nas\docs\a` | `b` |
| `\\nas\docs\a` | `\\nas\docs\` | `a` |
| `\\nas\docs\` | `\\nas` (share) | `docs` |
| `\\nas` | elenco unità | — |
| dentro archivio `sub/x` | `sub` | `x` |
| radice dell'archivio | cartella che lo contiene | il nome dell'archivio |

Su Linux/macOS (solo per sviluppo e test) il padre è `filepath.Dir` e la radice `/` non ha padre.

### 4.2 Memoria per unità

A ogni cambio di cartella riuscito su un percorso con lettera di unità, `lastDir[lettera] = cartella`. Shift+lettera porta all'ultima cartella visitata su quell'unità se esiste ancora, altrimenti alla radice. All'avvio vengono registrate le cartelle iniziali dei due pannelli.

### 4.3 Cambio cartella sicuro

`chdir` salva lo stato (cartella, filtro, archivio, marcati), prova a caricare e, se fallisce, ripristina e mostra `Cannot open folder:` (o `Cannot open share list:`) con l'errore. Entrando in una nuova cartella filtro e marcati si azzerano. Se un `reload` fallisce (cartella eliminata da fuori), il pannello risale finché trova un luogo caricabile.

---

## 5. Mappa dei tasti

> Le lettere semplici servono alla ricerca digitando: per questo nessun comando usa una lettera da sola.

### 5.1 Navigazione

| Tasto | Azione |
|---|---|
| ↑ ↓ PgUp PgDn Home End | muovono il cursore (gestiti da `tview.Table`) |
| → | entra in cartella / unità / share / `..`; su `.zip`/`.7z` (solo su disco) apre l'archivio; su altri file nulla |
| ← | padre (o esce dall'archivio) |
| Backspace | se la ricerca digitando è attiva cancella un carattere, altrimenti padre |
| Invio / doppio clic | cartelle come →; file dentro un archivio → anteprima; altri file → apertura con il programma associato (doppio clic dalla v1.18) |
| Tab / Shift+Tab | cambia pannello attivo |
| Shift+*lettera* (lettera maiuscola) | va a quell'unità (vedi §4.2); messaggio se non esiste; fuori da Windows `Shift+<letter> switches drive on Windows only.` + `Type lower-case letters to search by name.`. Con il Blocco Maiuscole attivo ogni lettera è un cambio di unità |
| Ctrl+B | **vista piatta** on/off (§6.25) |
| Ctrl+T | **vista ad albero** on/off (§6.34, v1.14) |
| Ctrl+U | **scambia i due pannelli**; l'evidenziazione resta sullo stesso lato (§6.39, v1.18) |
| Ctrl+altre lettere | nessuna funzione, tranne Ctrl+A (§5.2) (fino alla v1.7 cambiavano unità) |
| Alt+L | `Go to`: digita un percorso (vedi §6.12) |
| Alt+V | elenco unità, con il cursore sull'unità corrente; icona ed etichetta per tipo di unità (§6.30) |
| Ctrl+→ | **solo nel pannello sinistro**: il pannello destro mostra lo stesso luogo (vedi §6.19); nel pannello destro non fa nulla |
| Ctrl+← | **solo nel pannello destro**: il pannello sinistro mostra lo stesso luogo; nel pannello sinistro non fa nulla |
| Alt+E | come sopra, verso l'altro pannello in qualunque direzione |
| Alt+← / Alt+→ | **indietro / avanti** nello storico delle cartelle del pannello (§6.43, v1.23) |
| Alt+R | aggiorna entrambi i pannelli, rimisura le cartelle selezionate e **rilegge `gofm.ini`** (v1.13, §6.33; l'aggiornamento dei pannelli è comunque automatico, §6.22) |
| Ctrl+L | **aggiorna tutto e ridisegna lo schermo** (§6.42, v1.22): come Alt+R più spazio libero e ridisegno completo; funziona anche dall'albero e dal riquadro delle operazioni; con una finestra aperta ridisegna soltanto |
| Alt+I | icone: glifi Nerd Font ↔ simboli semplici (§3.9); la scelta è ricordata |
| Mouse | clic per selezionare e attivare un pannello; **doppio clic = Invio** (v1.18); clic su una voce della barra dei tasti = quel tasto (§3.3); **clic su una cartella del percorso** nel bordo superiore = andare lì, su `…` = Go to; **trascinamento del separatore** fra i pannelli, doppio clic = metà e metà (§6.47, v1.27) |

### 5.2 Selezione

| Tasto | Azione |
|---|---|
| Spazio | marca/smarca e scende; aggiorna il totale cumulativo sul bordo del pannello (§6.18); durante una ricerca digitando inserisce uno spazio nel testo |
| Ins | marca/smarca e scende (sempre) |
| Shift+↑ / Shift+↓ | inverte la marcatura dell'elemento sotto il cursore e si sposta (v1.15, §6.36) |
| Shift+PgUp / PgDn / Home / End | inverte ogni riga attraversata (v1.15, §6.36) |
| Ctrl+A | nessuna selezione → seleziona **tutti** i file e le cartelle; altrimenti **inverte** la marcatura (§6.23). Sostituisce `*` e Alt+A (tolti nella v1.12) |
| Esc | nell'ordine: termina la ricerca digitando → toglie il filtro → toglie le marcature |

### 5.3 Operazioni

Agiscono sugli elementi marcati; se non ce ne sono, sull'elemento sotto il cursore.

| Tasto | Su disco | Dentro un archivio |
|---|---|---|
| F2 | Rinomina | messaggio sola lettura |
| F3 | Anteprima / proprietà | Anteprima della voce |
| F5 | Copia **subito** nella cartella dell'altro pannello | **Estrae subito** la selezione nella cartella dell'altro pannello |
| F6 | Sposta **subito** nella cartella dell'altro pannello | rifiutato: `Archives are read-only here: use F5 to extract instead of moving.` |
| F7 | Nuova cartella (accetta `a\b\c`) | messaggio sola lettura |
| Ctrl+K | **Prefisso** ai nomi dei selezionati o dell'elemento sotto il cursore (§6.35, v1.14) | messaggio sola lettura |
| Ctrl+R | **Iniziali maiuscole** nelle parole dei nomi (§6.39, v1.18) | messaggio sola lettura |
| F4 | **Modifica** il file sotto il cursore con l'editor esterno (§6.28) | `Files inside an archive cannot be edited.` |
| Canc | Cestino sulle unità locali, **cancellazione definitiva** sulle unità di rete; seconda conferma se ci sono cartelle con sottocartelle (§6.6) | messaggio sola lettura |
| F8 | **riquadro delle operazioni**: focus, Pause/Resume, Cancel, Remove, **Up, Down, Run now** (v1.28: anche Shift+↑/↓ e Ctrl+Enter nella lista, §6.48); F8/Esc tornano ai pannelli (§6.40, v1.19; nessuna funzione nella v1.12–1.18, cancellava fino alla v1.11) | come nelle cartelle |
| F9 | Comprimi in ZIP | messaggio sola lettura |
| Ctrl+W / Alt+Q | Esci (F10 fino alla v1.15); con operazioni in corso o in coda chiede conferma (v1.19) | Esci |
| F10 | nessuna funzione dalla v1.16 | — |
| Ctrl+C / Ctrl+X | Copia / taglia i selezionati negli appunti di Windows, come Esplora (§6.37, §6.49; v1.29); anche **Ctrl+O / Ctrl+I** | messaggio sola lettura |
| Ctrl+V | Incolla nella cartella del pannello attivo, anche i file copiati in Esplora (§6.49); anche **Ctrl+P** e l'incolla del terminale | messaggio sola lettura |
| Shift+Canc | Cancella senza la prima conferma (§6.6) | messaggio sola lettura |
| F12 | Confronta le due cartelle (§6.20) | Confronta (funziona anche dentro gli archivi) |
| F1 | nessuna funzione (l'aiuto è stato eliminato in v1.4) | — |
| Ctrl+F2 | Riepilogo di tutti i tasti (§3.4; Alt+F1 nella v1.10–1.11) | uguale |
| Alt+U | Estrae tutto l'archivio sotto il cursore | Estrae la selezione |

Messaggio di sola lettura: `Archives are read-only here.\nUse F5 or Alt+U to extract the selected items.` In elenco share: `Open a share first (→ or Enter).`; in elenco unità: `Open a drive first (→ or Enter).`

### 5.4 Vista e ricerca

| Tasto | Azione |
|---|---|
| Alt+F7 | Ricerca ricorsiva (solo su disco; Alt+S fino alla v1.11) |
| Ctrl+F7 | Filtro del pannello (anche dentro archivi ed elenco share; Alt+F fino alla v1.11) |
| Alt+O | Ordina: nome → dimensione → data, ripartendo dal senso naturale (nome ↑, dimensione e data ↓); le cartelle, sempre prima dei file, seguono lo stesso criterio (per dimensione vengono misurate, §6.42) |
| Alt+D | Inverte il senso dell'ordinamento (v1.12); il titolo mostra `sort: <tipo> ↑` o `↓` |
| Ctrl+F9 | Schema di colori successivo: navy → dark → light (§3.6) |
| Alt+H | Mostra/nasconde file nascosti e di sistema e le share amministrative (`C$`, `ADMIN$`) |

### 5.5 Decodifica dei tasti (dettaglio tecnico)

- **Shift+lettera** arriva come il carattere maiuscolo (`KeyRune` `'A'…'Z'`, senza modificatori: tcell toglie `ModShift` dai caratteri stampabili), identico a una lettera digitata con il Blocco Maiuscole. Si riconosce solo `A`–`Z` ASCII; le lettere accentate maiuscole (`À`) restano alla ricerca digitando.
- **Ctrl+lettera** (usato per Ctrl+B) arriva da tcell in due forme e vanno gestite entrambe:
  1. console classiche / VT: `KeyCtrlA…KeyCtrlZ` con `ModCtrl`;
  2. Windows Terminal (*win32-input-mode*): `Key('A'…'Z')` con `ModCtrl`. Solo questa forma distingue Ctrl+H, Ctrl+I, Ctrl+M da Backspace, Tab e Invio.
  Va scartato Ctrl+Alt, che è AltGr sulle tastiere europee.
- **Alt+lettera**: `KeyRune` con `ModAlt` e senza `ModCtrl`; la lettera viene portata in minuscolo.
- **Tasti funzione con Ctrl o Alt** (v1.12): `KeyF1…KeyF64` con `ModCtrl` e/o `ModAlt`, controllati **prima** dei tasti funzione semplici: Alt+F7 ricerca, Ctrl+F7 filtro, Ctrl+F2 riepilogo, Ctrl+F9 schemi; ogni altra combinazione viene consumata senza effetto, così Ctrl+F7 non apre mai la richiesta di F7.
- I caratteri AltGr (`@ # [ ]` sulla tastiera italiana) arrivano come rune semplici e finiscono nella ricerca digitando.
- La cattura dei tasti avviene a livello di applicazione e solo quando la pagina in primo piano è `main`; con una finestra di dialogo aperta i tasti vanno alla finestra.
- Ctrl+C sui pannelli è la copia (v1.29; prima consumato senza effetto) e non chiude il programma. Con una finestra aperta la cattura restituisce una **copia** dell'evento (v1.29): tview chiude il programma con Ctrl+C solo se riceve l'evento originale (nella console classica Ctrl+C arriva come `KeyCtrlC`; in Windows Terminal come `'C'` con `ModCtrl`).
- L'incolla del terminale (v1.29, `EnablePaste`): tview raccoglie il testo fra inizio e fine e lo passa al `PasteHandler` della radice, `pasteRoot` (le pagine di gofm): sulla pagina `main` diventa Ctrl+V, altrimenti va alla finestra.

---

## 6. Specifiche funzionali

### 6.1 Elenco dei file

- Lettura con `os.ReadDir`; per ogni voce `Info()`. Le voci sparite nel frattempo vengono saltate.
- Un elemento con `ModeSymlink` o `ModeIrregular` (le junction in Go ≥ 1.23) è un collegamento; con `os.Stat` si verifica se punta a una cartella.
- **Nascosto** = attributo Windows H o S, oppure nome che inizia con `.`. I nascosti sono esclusi salvo Alt+H.
- Il filtro si applica a tutti i luoghi tranne l'elenco unità.
- I marcati che non compaiono più dopo un ricaricamento vengono dimenticati.
- Dopo il caricamento il cursore va sull'elemento richiesto: corrispondenza esatta, altrimenti senza distinzione di maiuscole; se non c'è, sulla prima riga.

### 6.2 Ricerca digitando

- Ogni rune stampabile senza Ctrl/Alt si aggiunge al testo di ricerca. Se sono passati più di **1,5 s** dall'ultimo tasto, la ricerca riparte da capo.
- Salto: prima voce (esclusa `..`) il cui nome **inizia** con il testo, senza distinzione di maiuscole; se non c'è, la prima che lo **contiene**.
- Se non c'è corrispondenza il carattere viene ignorato e la barra mostra `no match`; il cursore resta sull'ultima corrispondenza valida.
- Backspace toglie l'ultimo carattere e risalta; con il testo vuoto torna a essere "padre".
- Esc e qualunque altro tasto di comando o navigazione chiudono la ricerca. Anche cambiare pannello la azzera.

### 6.3 Copia e spostamento (F5 / F6)

1. **Nessuna richiesta di destinazione** (da v1.3): la destinazione è sempre la cartella mostrata dall'altro pannello. Se l'altro pannello non mostra una cartella su disco (elenco unità, elenco share, interno di un archivio) l'operazione non parte e appare `The destination is the other panel:\nopen a folder on disk there first.` (titolo `Copy` o `Move`).
2. Ogni elemento va dentro la destinazione con lo stesso nome. Copiare con un nome nuovo non è più possibile da F5/F6: si copia e poi si rinomina con F2.
3. Se nel frattempo la cartella dell'altro pannello è stata eliminata: `Destination folder does not exist:` e l'altro pannello viene ricaricato.
4. Controlli preventivi, ciascuno bloccante:
   - esiste già un elemento di tipo diverso con lo stesso nome → `An item of a different type with the same name already exists:`.
4b. **Copia su sé stessi (v1.15)**, non più bloccante: per ogni elemento che coincide con la destinazione (`The source and the destination are the same:`) o cartella che finirebbe dentro sé stessa (`This folder would go inside itself:`) una domanda (`selfCopyText`): motivo, ` (i of n)`, percorso, `It cannot be copied onto itself.` (`moved` per F6), `Skip it and go on with the others?`, pulsanti **`Skip`** (predefinito) / `Skip all` / `Cancel` (anche Esc: annulla tutto). Gli elementi saltati vengono tolti; se non resta nulla, avviso `Copy: nothing to do, every item was skipped` (o `Move: …`). Fino alla v1.14 erano errori bloccanti (`Source and destination are the same:`, `Cannot copy a folder into itself:`).
5. **Cartelle omonime (v1.13)**: `sameNameFolders` elenca le destinazioni che esistono già come cartelle per gli elementi che sono cartelle (`Lstat`: i collegamenti non contano). Se ce ne sono, `askMerge` mostra la domanda di §3.4 **prima** di avviare il lavoro: *Merge* prosegue, *Cancel*/Esc annullano tutto (nulla viene copiato o spostato). Vale per F5 e F6.
6. Esecuzione in background (§6.10). Fase `Reading the folders…` (v1.17; fino alla v1.16 due fasi separate, `Counting files…` e `Checking the destination…`, più una terza lettura durante la copia): `scan` (§6.38) legge l'albero una volta sola, calcola la dimensione di ogni elemento (solo file regolari, senza seguire link) e il totale, e trova i file già presenti.
7. **Conflitti, file per file (v1.12)**. `scan` trova ogni **file** che esiste già nella destinazione, al primo livello e **dentro le cartelle con lo stesso nome** (che vengono unite). Per ciascuno, in ordine, una domanda (§3.4) con dimensione e data delle due copie: **`Skip`** (predefinito), `Skip all`, `Overwrite`, `Overwrite all`, `Cancel`/Esc (annulla l'intera operazione prima che inizi la copia). Le domande arrivano **tutte prima** della copia: i lavoratori paralleli non vanno fermati e un annullamento non lascia nulla a metà. Fino alla v1.11 c'era una sola domanda (`Overwrite` / `Skip existing` / `Cancel`) per gli elementi di primo livello, e dentro le cartelle unite i file venivano sovrascritti senza chiedere.
8. I file da saltare finiscono in `opCtx.skip`: il motore non li copia e aggiunge la loro dimensione all'avanzamento. Tutto il resto passa a **un unico motore di copia** condiviso dall'intera selezione (§6.21), così il parallelismo vale anche tra file marcati singolarmente.
9. **Copia** (`copyPlan`, con l'albero di `scan`; `copyAll` senza albero), visita in ordine di ogni elemento:
   - cartella: se esiste già nella destinazione nulla, altrimenti `Mkdir` (v1.17; `MkdirAll` solo se fallisce) con permessi originali più `0700`, poi visita del contenuto, letto da `scan` o, se `scan` non l'ha letto, dal disco; la data delle cartelle viene impostata alla fine, dalla più interna;
   - file: messo in coda ai lavoratori, copiato con `copyFileNative` (§8.4 su Windows; altrove buffer da 1 MB, permessi più `0200`, `Chtimes`); in caso di errore o annullamento il file parziale viene rimosso;
   - symlink: viene ricreato; se non è possibile (tipico di Windows senza privilegi) e punta a un file, si copia il contenuto, altrimenti errore `link not copied`;
   - junction / reparse point verso cartelle: saltati con `folder link (junction) skipped`.
10. **Spostamento** (`moveAll`): un file di primo livello saltato non si muove. Per ogni altro elemento che non sia una fusione cartella→cartella esistente si prova `os.Rename` (che sostituisce un file esistente scelto con *Overwrite*), istantaneo sulla stessa unità; la sua dimensione si aggiunge subito all'avanzamento. Gli elementi che non si possono rinominare (unità diverse, fusioni) passano al motore di copia condiviso. Dopo la copia, l'origine di **ciascun elemento** viene eliminata **solo se tutti i suoi file sono stati copiati senza errori e senza annullamento**; altrimenti `source NOT deleted because the copy is incomplete`. L'errore su un elemento non blocca l'eliminazione degli altri, completi. Se in un elemento sono stati **saltati** dei file (v1.12), dalla sorgente si cancella tutto **tranne** quei file e le cartelle che li contengono (`removeExcept`): i file saltati restano dove sono.
11. Al termine: marcati azzerati, entrambi i pannelli ricaricati, eventuali errori mostrati (§6.11).

### 6.4 Rinomina (F2)

Richiesta `New name:` con il nome attuale. Rifiuta `\` e `/` (`use F6 to move`), `.` e `..`. Su Windows rifiuta anche `: * ? " < > |`. Rifiuta un nome già esistente, tranne un cambio solo di maiuscole sullo stesso file. Dopo la rinomina il cursore va sul nuovo nome.

### 6.5 Nuova cartella (F7)

Richiesta `Name:`. Usa `MkdirAll`, quindi accetta percorsi annidati e assoluti; il cursore va sul primo segmento creato.

### 6.6 Cancellazione (Canc)

F8 non cancella più (v1.12): resta solo **Canc**. Il comportamento dipende dal luogo (`isNetworkLocation`: percorso UNC, oppure lettera di un'unità di tipo rete, §6.30).

**Unità locali → Cestino.** Conferma `Move "<nome>" to the Recycle Bin?` con `Yes` / `No` (`Move N items …` per più elementi).

**Shift+Canc (v1.16)**: salta la prima conferma (`trash(noConfirm)`: la funzione di conferma viene sostituita da una che risponde subito con il pulsante di cancellazione), anche sulle unità di rete; il controllo delle sottocartelle e la seconda conferma restano; con `networkDelete = off` resta il messaggio.

**Pulsante predefinito (v1.13)**: in tutte le conferme di Canc il pulsante che cancella viene **prima** e il secondo è `No`/`Cancel`; quello selezionato all'apertura (Invio) dipende da `gofm.ini`: `deleteDefault` per le unità locali, `networkDeleteDefault` per quelle di rete, `delete` (predefinito) o `cancel` (`deleteDefaultIndex`). Vale anche per la seconda conferma. Con `networkDelete = off` Canc su un'unità di rete mostra solo `Deleting on network drives is turned off` + `(networkDelete = off in gofm.ini).`

**Unità di rete → cancellazione definitiva** (v1.12). Conferma `Delete "<nome>" PERMANENTLY?` + `This is a network drive: the Recycle Bin is not used,` + `the deleted items cannot be restored.`, con `Delete` e `Cancel` (fino alla v1.12 `Cancel` era il primo e predefinito). Poi `deleteAll` in background (` Working `, `Deleting N items permanently`): per ogni elemento `removeTree`, cioè `os.RemoveAll`; se fallisce (file o cartelle di sola lettura) toglie la sola lettura a tutto l'albero (`Chmod`, senza seguire collegamenti) e riprova. Collegamenti e junction vengono rimossi, mai seguiti. Errori raccolti come le altre operazioni.

**Seconda conferma (v1.10)** se fra gli elementi ci sono **cartelle che contengono almeno una sottocartella**:
- il controllo (`foldersWithSubfolders`) gira in una goroutine, così una share lenta non blocca l'interfaccia; per ogni elemento che è una cartella vera (`os.Lstat`: collegamenti e junction esclusi, il Cestino sposta il collegamento e non il contenuto) legge le voci a blocchi di 256 e si ferma alla prima sottocartella;
- se nessuna cartella ha sottocartelle si procede subito, senza altre domande (anche cartelle con soli file);
- altrimenti appare `WARNING: this folder contains subfolders:` (oppure `WARNING: N folders contain subfolders:`), l'elenco dei nomi (al massimo 8, poi `… and N more`) e `They will go to the Recycle Bin with everything inside them.` (in rete: `They will be deleted PERMANENTLY with everything inside them.`), con i pulsanti `Move to Recycle Bin` (in rete `Delete permanently`) e `Cancel`, predefinito secondo `gofm.ini` (fino alla v1.12 sempre `Cancel`); Esc annulla.

Cestino: un'unica chiamata di sistema con tutti i percorsi (§8.2), nella fase `Waiting for Windows…`. Su Linux/macOS segue in forma semplificata la specifica freedesktop (`~/.local/share/Trash/files` + `.trashinfo`).

### 6.7 Compressione ZIP (F9)

- Richiesta `Archive:` con `<cartella altro pannello>\<nome>.zip`. Il nome è il file senza estensione se l'elemento è uno solo, altrimenti il nome della cartella corrente. Se manca, viene aggiunta l'estensione `.zip`.
- Se l'archivio esiste: `The archive already exists:\n<percorso>\nReplace it?` con `Replace` / `Cancel`.
- Nomi interni relativi alla cartella corrente, con `/`. File in **Deflate**, cartelle in **Store** con `/` finale. Il flag UTF-8 viene impostato automaticamente da `archive/zip`: compatibile con Esplora risorse.
- L'archivio non include sé stesso. Symlink e junction vengono saltati con `link not added to the archive`.
- In caso di errore o annullamento lo ZIP parziale viene eliminato.

### 6.8 Archivi: lettura comune ZIP / 7z

- Un'interfaccia unica (`openArchive`) restituisce le voci: nome, cartella sì/no, link sì/no, dimensione, data, permessi, funzione di apertura.
- **ZIP**: `archive/zip`. I nomi non UTF-8 (`NonUTF8` e non validi) vengono decodificati con la **codepage OEM** di sistema (`GetOEMCP`: 850, 852, 858, 866, altrimenti 437; su Linux 437). Gli ZIP creati da vecchie versioni di Windows in italiano usano CP850.
- **7z**: `github.com/bodgit/sevenzip`, sola lettura; supporta LZMA, LZMA2, BZip2, Deflate, Brotli, Zstandard e LZ4, anche *solid*. Gli archivi cifrati producono `archive is password-protected (not supported)`, riconosciuto da `ReadError.Encrypted` o dalla parola "password" nell'errore.
- `cleanArchName`: barre convertite in `/`, nessuna barra iniziale o finale.

### 6.9 Estrazione

**Archivio intero (Alt+U su un file su disco):**
- Destinazione predefinita: se tutte le voci stanno sotto **un'unica cartella radice**, la cartella dell'altro pannello; altrimenti `<altro pannello>\<nome archivio senza estensione>`. Si evita così `progetto\progetto`.
- **Cartelle omonime (v1.13)**: prima di tutto la domanda *Merge*/*Cancel* (§3.4) se esistono già la destinazione stessa (quando non è la cartella dell'altro pannello, cioè una sottocartella `<nome archivio>` già presente e non vuota) oppure, dentro la destinazione, cartelle con il nome delle **cartelle di primo livello dell'archivio** (`archiveTopFolders`: voci cartella o primo componente di un percorso; nomi senza maiuscole). *Cancel* annulla l'estrazione.
- Poi, se la destinazione esiste e non è vuota: `The destination folder is not empty.\nWhat about files that already exist?` con `Overwrite` / `Skip existing` / `Cancel`.

**Selezione dentro un archivio (F5 / Alt+U):**
- **Nessuna richiesta di destinazione** (da v1.3): si estrae subito nella cartella dell'altro pannello, con lo stesso messaggio di §6.3 se l'altro pannello non mostra una cartella su disco (titolo `Extract`). L'estrazione dell'archivio intero (Alt+U su un file) mantiene invece il suo campo `Extract to:`, perché propone una sottocartella.
- Ogni elemento selezionato finisce nella destinazione **con il proprio nome base**, come in una copia: estraendo `progetto/sub` si ottiene `dest\sub\…`.
- Cartelle omonime (v1.13): per le cartelle della selezione che esistono già nella destinazione, prima la domanda *Merge*/*Cancel*; poi, se ci sono elementi esistenti (sui nomi base), `N items already exist at the destination.\nWhat about files that already exist?` con `Overwrite` / `Skip existing` / `Cancel`.

**Regole comuni:**
- **Protezione Zip Slip**: una voce che risulterebbe assoluta, con lettera di unità o fuori dalla destinazione viene saltata con `unsafe path, skipped`.
- Cartelle create con `MkdirAll`; le cartelle implicite (presenti solo come prefisso) si creano dai percorsi dei file.
- Symlink nell'archivio: saltati con `symbolic link in archive skipped`.
- File esistenti senza `Overwrite`: saltati, ma i loro byte contano nell'avanzamento.
- File scritti con permessi dell'archivio (o `0644`) più `0200`; data impostata a quella della voce; i file parziali vengono rimossi.
- Il totale per la barra è la somma delle dimensioni non compresse delle voci scelte.
- Su un archivio cifrato, dopo il primo errore di password l'estrazione si interrompe.

### 6.10 Avanzamento e stima del tempo

- `runTask` apre il riquadro ` Working ` ed esegue il lavoro in una goroutine. Su Windows il thread di sistema viene bloccato (`LockOSThread`) perché `SHFileOperation` può mostrare finestre.
- Contatori atomici: `total` (byte attesi), `bytes` (byte elaborati: incrementati dal lettore che controlla anche l'annullamento oppure, su Windows, dal callback di avanzamento di `CopyFileEx`), `files`, `cur` (ultimo file iniziato; con la copia parallela possono esserne in corso fino a 4), `phase` (es. `Counting files…`).
- Un ticker ogni **250 ms** aggiorna il testo:
  - con `phase` impostata: titolo + fase;
  - con `total = 0`: `N files processed` + file corrente;
  - altrimenti:

```
Copy "huge.bin"

█████████████████████████████████████░░░░░░░░░░░░░░░░░░░░░░░  61%
1.7 GB of 2.8 GB · 742.0 MB/s · 0:01 left

…\scratchpad\t3\big\huge.bin
```

- Barra: larghezza 60 (`█` pieni, `░` vuoti); percentuale intera.
- **Velocità**: campioni (istante, byte) negli ultimi **5 s**, velocità = Δbyte/Δt tra il primo e l'ultimo campione. Serve un intervallo di almeno 0,75 s, altrimenti appare `estimating time left…`. Con il 100% e nessuna stima appare `finishing…`.
- **Tempo residuo** = (totale − fatto) / velocità, formato `m:ss` oppure `h:mm:ss`.
- Il file corrente è troncato a sinistra con `…` a 66 caratteri.
- `Cancel` o Esc impostano l'annullamento e il testo diventa `Cancelling…`. Le operazioni lo controllano tra un file e l'altro e durante ogni lettura.
- **Pausa (v1.18; dalla v1.19 nel riquadro delle operazioni, §6.40, e `runTaskEx` è stato tolto)**: nella v1.18 `runTaskEx(titolo, pausable, …)`; con `pausable` (F5, F6, Ctrl+P) il riquadro aveva i pulsanti **`Pause`** (primo, con il focus) e `Cancel`. Pause imposta `opCtx.paused` e diventa **`Resume`**; Esc annulla anche durante la pausa. In pausa la riga di velocità diventa `<fatto> of <totale> · PAUSED — press Resume to go on` (con una fase in corso la riga `PAUSED …` si aggiunge sotto la fase); i campioni della velocità vengono scartati e non se ne raccolgono, così alla ripresa velocità e tempo residuo si ricalcolano senza contare la pausa. Le altre operazioni (estrazione, ZIP, cancellazione, vista piatta…) hanno solo Cancel.
- Alla fine: chiusura del riquadro, ricaricamento dei pannelli, callback dell'operazione, poi resoconto (§6.11).

### 6.11 Errori

Le operazioni proseguono e raccolgono gli errori come `percorso: messaggio`; l'annullamento non conta come errore. Al termine:
- nessun errore e annullato → `Cancelled` / `Operation cancelled.`;
- altrimenti `Errors` / `N errors:` con al massimo 12 righe, più `… and N more errors`.

### 6.12 Percorsi digitati (`expandPath`)

Usato da Alt+L e da tutti i campi di destinazione:
1. rimuove spazi e virgolette esterne;
2. `~`, `~\…`, `~/…` → cartella home;
3. `%VARIABILE%` → variabile d'ambiente (se esiste);
4. non Windows: `$VARIABILE` e `filepath.Clean`;
5. Windows, percorso UNC (`\\` o `//`): normalizzato a mano, **senza** `filepath.Clean`, che rovinerebbe un `\\server` isolato:
   - `\\server` → `\\server`;
   - `\\server\share` → `\\server\share\`;
   - il resto rimane con `\`;
   - `\\?\` e `\\.\` non sono considerati UNC;
6. Windows: `D:` → `D:\` (altrimenti significherebbe "cartella corrente dell'unità D"); poi `filepath.Clean`.

**Alt+L (`Go to`)**: etichetta `Path (also \\server or \\server\share):`, precompilata con la cartella corrente.
- `\\server` apre l'elenco delle share.
- Un percorso relativo viene risolto rispetto alla cartella corrente.
- Una cartella viene aperta; un file apre la sua cartella con il cursore sul file.
- Se un percorso UNC dà errore, al messaggio si aggiunge il suggerimento di collegarlo una volta con `net use \\server\share` o da Esplora risorse.

### 6.13 Date e nomi

- **Data in colonna**: `02/01 15:04` se l'anno coincide con l'anno corrente, altrimenti `02/01/2006` (ora locale).
- **Data in barra di stato e anteprima**: completa (`02/01/2006 15:04` in barra, `2006-01-02 15:04:05` in anteprima).
- **Troncamento del nome**, misurando in celle con `uniseg`, quindi corretto anche per caratteri larghi CJK:
  - se il testo sta nella larghezza, resta invariato;
  - altrimenti, se l'estensione occupa al massimo 6 celle e la larghezza è almeno estensione + 4, si tiene l'estensione: `testa….ext`;
  - altrimenti si tronca con `…` finale.
- Il ridisegno avviene da solo quando cambia la larghezza interna del pannello: un `Draw` personalizzato confronta la larghezza con quella dell'ultimo disegno.

### 6.14 Ricerca ricorsiva (Alt+F7; Alt+S fino alla v1.11)

- Form ` Find files in <cartella> ` con i campi `Name (text or *.ext):`, `Containing text (optional):`, `Include hidden:` e i pulsanti `Find` / `Cancel`. Invio in un campo di testo avvia subito la ricerca.
- Corrispondenza del nome come il filtro (§6.15). Il contenuto è cercato a blocchi da 256 KB con sovrapposizione, senza distinzione di maiuscole (ASCII).
- I nascosti (e le loro sottocartelle) vengono saltati se non richiesti; le cartelle senza permessi sono ignorate in silenzio.
- Limite di 2000 risultati. Durante la ricerca: `N found — <cartella>`.
- Risultati in una lista ` N results — Enter to go there, Esc to close `; Invio porta il pannello alla cartella del risultato con il cursore sul file, attivando la visualizzazione dei nascosti se necessario. Nessun risultato: `No results.`
- Non disponibile fuori dalle cartelle su disco: `Search works in folders on disk.\nUse Ctrl+F7 to filter the current list.`

### 6.15 Filtro (Ctrl+F7; Alt+F fino alla v1.11)

Richiesta `Show only (text or *.ext, empty = all):`; vuoto = nessun filtro. Se il testo contiene `* ? [` si usa `filepath.Match` in minuscolo, altrimenti la ricerca "contiene" senza distinzione di maiuscole.

### 6.16 Anteprima (F3)

Riquadro a tutto schermo, scorrevole, intitolato ` <nome> — Esc/F3 to close ` (si chiude con Esc, F3 o q).

- **File su disco**: intestazione `Path / Type (File|Folder|Link → destinazione) / Size / Modified / Created (Windows) / Attributes (R=read-only H=hidden S=system A=archive)`, una riga di 60 `─`, poi il contenuto:
  - `.zip`/`.7z` → elenco con intestazione `<ZIP|7z> archive: N entries, <dimensione> uncompressed`; per ogni voce dimensione, data `2006-01-02 15:04` e nome; massimo 1000 voci;
  - si leggono al massimo **512 KB**: BOM UTF-16 LE/BE → decodifica; un byte NUL nei primi 8 KB → binario, mostrato come dump esadecimale dei primi 512 byte; UTF-8 valido → testo (BOM rimosso, CRLF→LF, un carattere multibyte tagliato a metà dal limite viene scartato); altrimenti **Windows-1252**;
  - file vuoto → `(empty file)`; file troncato → `… preview truncated at X of Y`.
- **Cartella su disco**: `Calculating contents…`, poi in modo asincrono e annullabile `Contains: N files, N folders\nTotal size: …`.
- **Voce di un archivio**: `Archive / Entry / Size / Modified`, quindi il contenuto con le stesse regole. Per una cartella dell'archivio: numero di file e dimensione totale.

### 6.17 Share di rete

- L'elenco usa `NetShareEnum` (livello 1). Mostra solo le share di tipo disco (`STYPE_DISKTREE`); stampanti e IPC sono esclusi.
- Le share speciali (`STYPE_SPECIAL`: `C$`, `ADMIN$`) sono nascoste salvo Alt+H.
- Colonna dimensione `SHARE`; il commento della share appare in barra di stato.
- Credenziali: si usa il login di Windows; le share con altre credenziali vanno collegate prima.

### 6.18 Totale cumulativo della selezione

- Ogni volta che la marcatura cambia (Spazio, Ins, Ctrl+A) il **bordo superiore del pannello**, a destra e sulla stessa riga del percorso, mostra ` N selected · <dimensione> · M files ` in giallo.
- Una **cartella selezionata** mostra nella colonna dimensione il proprio **totale ricorsivo** (`…` durante la misurazione); smarcata torna `<DIR>`.
- **File**: contano 1 e la loro dimensione.
- **Cartelle**: alla marcatura parte una misurazione **ricorsiva in background**, al massimo **3 alla volta** (`sizeWorkers`, v1.17: le altre aspettano il loro turno; il posto si libera prima di avvisare l'interfaccia); i risultati che arrivano insieme causano **un solo** ridisegno (`renderSoon`) (`treeStats`: solo file regolari, i collegamenti non vengono seguiti, gli errori di permesso vengono ignorati). Finché non termina, la cartella non contribuisce al totale, che mostra ` · counting…`; all'arrivo del risultato riga e totale si aggiornano da soli.
- Smarcando una cartella la sua misurazione viene **annullata** (non con l'ordinamento per dimensione, dove ogni cartella resta misurata: §6.42). Una cartella rimarcata riusa il risultato se è ancora in memoria.
- Dentro un archivio la misura delle cartelle è immediata, calcolata dall'elenco delle voci in memoria (dimensioni non compresse); dalla v1.26 i totali di tutte le cartelle si calcolano una volta per archivio (§6.46).
- Le misure in memoria vengono azzerate (e quelle in corso annullate) quando il pannello **cambia luogo** e con **Alt+R**; i ricaricamenti nello stesso luogo, compresi quelli automatici (§6.22), **le conservano** per non rimisurare di continuo. Dopo una copia o uno spostamento le marcature vengono comunque tolte.
- Il risultato viene accettato solo se nel frattempo la misura non è stata sostituita: il controllo è sull'identità dell'oggetto `dirSize` nella mappa. Le misure di un elenco ormai abbandonato vengono quindi scartate.
- Le unità `UP`, `DRIVE` e `SHARE` non si possono marcare.

### 6.19 Specchio del percorso (Ctrl+→ / Ctrl+←, Alt+E)

- La freccia indica il pannello che cambia: Ctrl+→ funziona solo dal pannello sinistro, Ctrl+← solo dal destro. Nella direzione opposta il tasto viene consumato senza effetto, così non arriva alla tabella. Alt+E fa lo stesso in entrambe le direzioni.
- L'altro pannello va nello stesso luogo (cartella, elenco unità o elenco share) e posiziona il cursore sull'elemento con lo stesso nome di quello corrente, se esiste.
- Se il pannello di partenza è dentro un archivio, l'altro apre lo stesso archivio alla stessa cartella interna.
- Il focus resta sul pannello di partenza.
- Decodifica: tcell riporta Ctrl+freccia come `KeyRight`/`KeyLeft` con `ModCtrl`, sia dalla console Windows sia dalle sequenze VT (`ESC [1;5C`/`ESC [1;5D`). Il controllo avviene prima di Ctrl+lettera.

### 6.20 Confronto delle cartelle (F12)

- Confronta i **file** elencati nei due pannelli per **nome, dimensione e data di modifica** (v1.10; fino alla v1.9 solo per nome) e **sostituisce la selezione** di ciascun pannello con ciò che conviene copiare nell'altro:

| Il file è… | Selezionato |
|---|---|
| solo da questo lato | qui |
| in entrambi, modificato **più di 2 s dopo** qui | qui (la copia **più recente**) |
| in entrambi, stessa data (±2 s) ma **dimensione diversa** | in **entrambi** i pannelli (non si sa quale sia giusta) |
| in entrambi, stessa dimensione e data (±2 s) | in nessuno |

- **Tolleranza di 2 s** (`dateTolerance`): FAT/exFAT e molti NAS salvano le date con risoluzione di 2 secondi. Uno scarto di **1 ora esatta** (ora legale su FAT) è considerato una differenza. Una data sconosciuta (zero, possibile in alcuni archivi) non rende mai un file "più recente": conta solo la dimensione.
- La data più recente vince **anche se la dimensione è diversa** (es. un file rimpicciolito ma modificato dopo).
- Il contenuto non viene letto.
- **Solo file**: cartelle, `..`, unità e share vengono ignorate e non vengono mai selezionate.
- Su Windows il confronto **non distingue maiuscole e minuscole** (`Report.PDF` = `report.pdf`), come il file system; altrove le distingue.
- Si confronta **ciò che è elencato**: il filtro (Ctrl+F7) e l'impostazione dei nascosti (Alt+H) di ciascun pannello contano. In vista piatta si confrontano i percorsi relativi.
- Le selezioni precedenti dei due pannelli vengono **sostituite**, e le misure delle cartelle in corso annullate.
- Funziona con cartelle su disco, share UNC aperte e interno di archivi, anche misti (es. cartella contro contenuto di uno zip). Con un elenco unità o un elenco share appare `Both panels must show a folder (or the inside of an archive).`
- Esito in barra di stato, fino al tasto successivo: `Compare: left N only here, M newer · right P only here, Q newer`, più ` · K same date, different size` se ce ne sono; se non c'è nulla da selezionare `Compare: same files on both sides (name, size, date ±2 s)`.
- Uso tipico: F12, poi F5 in ciascun pannello: ogni lato riceve i file che gli mancano e le versioni più recenti, senza che un file nuovo venga sovrascritto da uno vecchio. F5 chiede comunque conferma prima di sovrascrivere.
- Implementazione: `compareSides(left, right, foldCase) compareResult` (pura, testata) con `markL`, `markR` e i contatori `onlyL`, `onlyR`, `newerL`, `newerR`, `sizeOnly`; `newer(a, b)` = entrambe le date note e `a − b > 2 s`.

### 6.21 Motore di copia parallelo

- Un **visitatore** percorre gli elementi in ordine (nel goroutine dell'operazione): crea le cartelle e mette i file in una coda (capacità 64).
- **4 lavoratori** (`copyWorkers`) prendono i file dalla coda e li copiano. Un **gettone unico** fa sì che un solo file **≥ 64 MB** (`bigFileLimit`) sia in copia in ogni momento; i file piccoli continuano a scorrere sugli altri lavoratori.
- Effetto: con molti file piccoli le attese di rete di ciascun file (apertura, creazione, chiusura, attributi) si sovrappongono; con file grandi c'è un solo flusso, che `CopyFileEx` gestisce già con letture e scritture ottimizzate.
- Errori: raccolti in modo concorrente (mutex in `opCtx.fail`). Ogni file è associato all'elemento di primo livello da cui proviene, così uno spostamento sa quali origini sono state copiate per intero.
- Annullamento: il visitatore smette di accodare; i lavoratori scartano i file in coda; la copia in corso si interrompe (su Windows il callback restituisce `PROGRESS_CANCEL` e Windows elimina il file parziale).
- Dalla v1.17 il visitatore usa l'albero letto dalla fase `Reading the folders…` (§6.38): nessuna cartella viene letta due volte.

### 6.22 Aggiornamento automatico

- Le cartelle mostrate nei **due pannelli** sono osservate con le notifiche del sistema (`github.com/fsnotify/fsnotify`: `ReadDirectoryChangesW` su Windows, che funziona anche sulle share SMB; inotify su Linux). Elenchi unità e share e l'interno degli archivi non sono osservati.
- Nessun polling: una cartella ferma non costa nulla.
- **Raggruppamento**: il primo evento avvia un timer; gli eventi successivi vengono accumulati; allo scadere ogni pannello la cui cartella ha avuto modifiche viene riletto **una volta**. Il ritardo è `max(400 ms, 2 × durata dell'ultima lettura)`: una cartella di rete lenta viene riletta meno spesso, e durante una copia di centinaia di file la cartella di destinazione si aggiorna circa 2 volte al secondo invece che a ogni file.
- Un errore delle notifiche (es. buffer saturo, eventi persi) fa rileggere entrambi i pannelli.
- La rilettura conserva **cursore** (regola di §6.24), **scorrimento**, **marcature** ancora presenti e **totali** delle cartelle selezionate.
- L'insieme delle cartelle osservate viene riallineato dopo ogni lettura (`syncWatches`): si aggiunge la nuova cartella e si rimuove quella abbandonata; una cartella mostrata da entrambi i pannelli è osservata una volta sola.
- Se le notifiche non sono disponibili (es. NAS che non le supporta) non compare alcun errore: resta **Alt+R**.

### 6.23 Seleziona tutto / inverti (Ctrl+A, v1.12)

- Se nel pannello non c'è nessuna selezione, Ctrl+A seleziona **tutti gli elementi elencati** (file e cartelle; mai `..`, unità, share) e avvia la misurazione delle cartelle.
- Se c'è almeno una selezione, Ctrl+A la **inverte** (`invertMarks`): i selezionati si deselezionano, gli altri si selezionano, con misurazioni avviate e annullate di conseguenza. Con tutto selezionato, quindi, Ctrl+A deseleziona tutto.
- Interrompe una ricerca digitando in corso. Funziona anche dentro un archivio.
- Fino alla v1.11: `*` selezionava tutto o deselezionava tutto, Alt+A invertiva; entrambi tolti. `*` ora finisce nella ricerca digitando come qualunque carattere.

### 6.24 Posizione del cursore dopo una rilettura

Dopo ogni rilettura (fine di una copia, spostamento, cestino, aggiornamento automatico, Alt+R):
1. se l'elemento sotto il cursore esiste ancora, il cursore resta lì;
2. altrimenti va sul **primo elemento che lo seguiva** e che esiste ancora;
3. se non ce ne sono (era in fondo all'elenco), sul **primo elemento precedente** ancora presente;
4. lo scorrimento della lista viene mantenuto.

Esempio: cursore su `photo.jpg`, Canc → il cursore passa a `plain`, il file che seguiva. Con più file selezionati e cancellati insieme vale la stessa regola: si salta al primo superstite dopo la posizione del cursore.

### 6.25 Vista piatta (Ctrl+B)

- **Attivazione**: Ctrl+B (Alt+D nella v1.7) in una cartella su disco (anche UNC). Negli elenchi unità/share e negli archivi: `The flat view works in folders on disk.`
- **Costruzione**: in una finestra di avanzamento annullabile (` Working `, `Flat view of <cartella>`, contatore dei file). Visita ricorsiva (`flatScan`):
  - elenca solo i **file**, con nome **relativo** alla cartella (`src\deep\util.go`);
  - le cartelle sono attraversate ma non elencate;
  - **collegamenti e junction non vengono seguiti**, e un collegamento verso una cartella non è elencato;
  - file e cartelle nascosti sono esclusi (con tutto il loro contenuto) salvo Alt+H;
  - le cartelle illeggibili vengono saltate in silenzio;
  - limite di **200 000 file** (`maxFlatEntries`): oltre, l'elenco si ferma e il titolo lo segnala.
- **Avviso** in barra di stato: `Flat view: N files in <cartella> and its subfolders — Ctrl+B to go back`.
- **Uscita**: Ctrl+B di nuovo, cursore sul **primo elemento** della cartella (v1.18; prima sull'elemento di primo livello che conteneva il file corrente). Ogni **cambio di luogo** (←, Backspace, `..`, Shift+lettera, Alt+L, Alt+V, Ctrl+→/←, Alt+E sull'altro pannello, apertura di un archivio) chiude la vista piatta; se il cambio fallisce, la vista piatta viene ripristinata.
- **Operazioni**: il percorso completo di ogni voce è cartella + nome relativo, quindi funzionano tutte:
  - **F5/F6** (e Ctrl+P): ogni file va **direttamente** nella cartella di destinazione (`dest\util.go`). Se più file selezionati hanno lo stesso nome (v1.18; fino alla 1.17 l'operazione veniva rifiutata): una domanda per ogni file in più, vedi §6.39.
  - **Canc**, **F3**, **F4**, Invio: come per un file normale.
  - **F2**: il campo mostra solo il nome del file; il file resta nella sua sottocartella e la voce viene aggiornata subito.
  - **F9** (ZIP): l'archivio conserva i percorsi relativi.
  - **F7**: crea la cartella sotto la cartella radice (non compare nell'elenco, che mostra solo file).
  - **F12**: confronta i **percorsi relativi**; con due viste piatte confronta due alberi.
  - Selezione, Ctrl+A, filtro (sul percorso relativo), ordinamento (sull'intero albero, es. i file più grandi), ricerca digitando (sul **nome del file**, poi sul percorso).
- **Aggiornamento**: dopo un'operazione, con Alt+R, Alt+H o una notifica sulla cartella radice, l'albero viene riletto **in background**. L'elenco precedente resta visibile (`updating…`) e, all'arrivo, il cursore segue la regola di §6.24. Le notifiche osservano solo la cartella radice: le modifiche fatte da altri programmi dentro le sottocartelle compaiono con Alt+R.

### 6.26 Bordo inferiore: file della cartella e spazio libero

- **File della cartella**: numero e dimensione totale dei **file elencati** nel pannello. Le cartelle non contano e non c'è calcolo ricorsivo; il conteggio rispetta filtro e file nascosti. In vista piatta valgono tutti i file dell'albero elencati, dentro un archivio i file della cartella interna (dimensioni non compresse). Formato: `12 files 3.4 MB` (`1 file` al singolare).
- **Spazio libero**: per ogni pannello su una cartella o dentro un archivio (si misura il volume che contiene l'archivio): `GetDiskFreeSpaceExW` su Windows (percorso con `\` finale, obbligatorio per le share UNC), `statfs` altrove. Si mostra lo spazio **disponibile all'utente** (`FreeBytesAvailableToCaller`, che tiene conto delle quote) in **forma compatta** e la percentuale libera: `28.5G free (11%)`. La forma compatta è la dimensione leggibile senza spazio e senza `B` (`512`, `900.0K`, `28.5G`).
- **Composizione**: ` <file> │ <spazio> `, allineata a destra sul bordo inferiore, colore `#D5DEEE`. Se non entra nella larghezza del pannello meno 4 celle si toglie prima lo spazio libero, poi la parte dei file. Se lo spazio libero non è noto (errore, misura in corso) resta solo la parte dei file.
- **Misura dello spazio**: in una goroutine dopo ogni lettura; una sola misura alla volta per pannello; la stessa cartella non viene rimisurata prima di 2 s. Se il pannello si sposta durante la misura, la misura si ripete per la nuova cartella.

### 6.27 Memoria delle cartelle

- **File** (v1.13): `state.json` **nella cartella dell'eseguibile** (§6.32); `GOFM_STATE` lo sostituisce (test). Fino alla v1.12: `%APPDATA%\gofm\state.json`, non importato. Se la cartella non è scrivibile non viene mai scritto.
- **Contenuto** (JSON, `version: 1`): `left`, `right` (cartella del pannello; per un archivio la cartella che lo contiene, per la vista piatta la radice; `""` = elenco unità; `\\server` = elenco share), `active` (`left`/`right`), `driveDirs` (ultima cartella per lettera di unità, usata da Shift+lettera), `basicIcons` (v1.9: `true` = simboli semplici; assente = glifi Nerd Font, quindi i file delle versioni precedenti restano validi senza cambiare `version`), `colorScheme` (v1.12: `dark` o `light`; assente = navy; un nome sconosciuto vale navy).
- **Precedenza** (v1.13): `colorScheme` e `icons` di `gofm.ini`, se impostati, prevalgono su quelli di `state.json` all'avvio.
- **Salvataggio**: alla fine di ogni lettura di un pannello, a ogni Alt+I e Ctrl+F9 e all'uscita, **solo se qualcosa è cambiato**, in modo atomico (file temporaneo + rinomina). Durante la costruzione iniziale dei pannelli non si salva nulla. Gli errori di scrittura sono ignorati.
- **Ripristino** all'avvio, prima degli argomenti della riga di comando (che hanno la precedenza):
  - elenco unità ed elenco share: ripristinati così come sono (se l'elenco share non si legge, il pannello ripiega da solo sulla cartella corrente);
  - cartella: controllata con **timeout di 3 s**; se non risponde → cartella corrente; se non esiste più → la **prima cartella padre esistente** (solo per percorsi locali); altrimenti la cartella corrente;
  - pannello attivo e memoria per unità ripristinati.

### 6.28 Editor esterno (F4, v1.12)

- Modifica il **file sotto il cursore** (non la selezione). Su `..`, unità e share non fa nulla; su una cartella `F4 edits files, not folders.`; dentro un archivio `Files inside an archive cannot be edited.\nExtract them first (F5 or Alt+U).`; in vista piatta usa il percorso completo del file.
- Comando: variabile d'ambiente **`GOFM_EDITOR`**, altrimenti `editor` di `gofm.ini` (v1.13), altrimenti `notepad.exe` (fuori da Windows nessun predefinito). `editorCommand` lo divide così: un programma tra virgolette seguito da argomenti (`"C:\Program Files\Microsoft VS Code\Code.exe" --reuse-window`); un percorso senza virgolette che esiste come file anche se contiene spazi (`C:\Program Files\Notepad++\notepad++.exe`); altrimenti il primo campo è il programma e il resto sono argomenti. Il file da modificare è sempre l'ultimo argomento.
- Avvio con `exec.Command`, cartella di lavoro = cartella del file, flag `DETACHED_PROCESS` su Windows (nessuna console condivisa: un programma da console come `code.cmd` non può scrivere sullo schermo di gofm), poi `Process.Release`: gofm **non attende** l'editor. Avviso `Editing <nome> with <programma>`.
- Errore di avvio: `Cannot start the editor <programma>:` + errore + `Set editor in gofm.ini (next to gofm.exe) to the path of a windowed editor.` (fino alla v1.12 il testo indicava `GOFM_EDITOR`). Comando vuoto: `no editor: set editor in gofm.ini to the path of a windowed editor`; virgoletta non chiusa: `editor command: missing closing quote`.
- Gli editor da terminale (vim, micro…) **non sono supportati**: non avrebbero una console.

### 6.29 Conflitti in copia e spostamento (v1.12)

Vedi §6.3, punti 5–8. In sintesi: `findConflicts` elenca i file della selezione che esistono già nella destinazione, anche dentro le cartelle unite (stesso tipo: file contro file; i tipi diversi annidati restano errori della copia); `resolveConflicts` pone una domanda per file finché una risposta "all" decide il resto; il motore salta i file scelti con *Skip*; negli spostamenti `removeExcept` cancella dalla sorgente tutto tranne i file saltati e le cartelle che li contengono.

### 6.30 Tipi di unità (v1.12)

- `driveKind(radice)` (Windows): `GetDriveType` → `DRIVE_REMOTE` = **rete**, `DRIVE_REMOVABLE` = **rimovibile**, `DRIVE_CDROM` = **CD/DVD**; `DRIVE_FIXED` = **locale**, salvo che il disco sia su bus **USB, 1394, SD o MMC** (`busType`): allora **rimovibile** (i dischi USB esterni Windows li dichiara fissi). Gli altri tipi (RAM disk, sconosciuto) = locale.
- `busType`: apre `\\.\X:` con accesso 0 (nessun diritto di amministratore), `DeviceIoControl(IOCTL_STORAGE_QUERY_PROPERTY = 0x002D1400)` con `StorageDeviceProperty` / `PropertyStandardQuery`, legge `BusType` all'offset 28 di `STORAGE_DEVICE_DESCRIPTOR`; in caso di errore 0 (= locale).
- Nell'elenco unità: icona (§3.9) ed etichetta nella colonna dimensione `LOCAL`, `NETWORK`, `REMOVABLE`, `CD/DVD`.
- `isNetworkLocation(cartella)`: `true` per i percorsi UNC e per le cartelle di un'unità di rete; usato da Canc (§6.6). Fuori da Windows sempre `false`.

### 6.31 Ordinamento (v1.12)

- `entryCmp(a, b, tipo, crescente)` (confronto a tre vie, v1.20; `entryLess` = `entryCmp < 0`): `..` prima, poi le cartelle, poi i file; dentro ciascun gruppo per tipo e senso; a parità di chiave per nome A→Z (senza maiuscole), sempre. Per dimensione le cartelle si confrontano con `dsize`, il totale misurato (−1 durante la misura), dalla v1.22 (§6.42); prima con la dimensione del sistema (0 su Windows), quindi restavano per nome.
- Senso iniziale a ogni Alt+O (`defaultAsc`): nome crescente, dimensione e data decrescenti (come fino alla v1.11). Alt+D lo inverte. Il senso è per pannello e non viene salvato.
- Titolo: `sort: name ↑`, `sort: size ↓`, ecc., sempre presente (↑ crescente: A→Z, dal più piccolo, dal più vecchio; ↓ decrescente).

### 6.32 File del programma e portabilità (v1.13)

- `appDir()`: cartella di `os.Executable()` dopo `filepath.EvalSymlinks`. `appDirInfo` (`sync.OnceValues`) la calcola **una volta** insieme alla scrivibilità.
- `dirWritable(dir)`: crea e cancella `.gofm-write-test-*` con `os.CreateTemp`; è l'unica prova affidabile su Windows (ACL, cartelle protette).
- `findStorage()`: `statePath` = `<cartella>\state.json` o `GOFM_STATE`; `configPath` = `<cartella>\gofm.ini` o `GOFM_CONFIG`; i percorsi delle variabili si considerano sempre scrivibili; `readOnlyDir` è la cartella non scrivibile.
- **Cartella non scrivibile**: `saveState` non scrive, `gofm.ini` non viene creato; i file già presenti vengono letti; avviso all'avvio `The gofm folder is read-only: settings and folders are not saved` (dopo l'eventuale avviso sugli errori di `gofm.ini`, che ha la precedenza). Ogni avvio riparte quindi dai valori predefiniti.
- Nessuna migrazione da `%APPDATA%\gofm\state.json`: quella cartella si può cancellare a mano.
- Lo script di installazione copia solo `gofm.exe` in `%LOCALAPPDATA%\Programs\gofm` (scrivibile): reinstallando, `gofm.ini` e `state.json` restano.

### 6.33 Impostazioni: `gofm.ini` (v1.13)

- **Sintassi** (`parseSettings`): una riga `chiave = valore`; righe vuote, `#`, `;` e `[sezione]` ignorate; BOM UTF-8 iniziale e `\r` finali tolti; chiavi senza maiuscole; valori a scelta senza maiuscole (`showHidden` accetta anche `true/false`, `on/off`, `1/0`); un valore interamente tra virgolette (una sola coppia) perde le virgolette, mentre `"programma" argomenti` resta intatto per `editorCommand`; `chiave =` senza valore = non impostata. Problemi: `line N: expected key = value`, `line N: unknown setting "x"`, `line N: <chiave> must be a or b`; la riga viene ignorata, le altre valgono.
- **Chiavi** (valore predefinito per primo; vuoto = non impostata):

| Chiave | Valori | Effetto |
|---|---|---|
| `editor` | testo (predefinito `notepad.exe`) | editor di F4; `GOFM_EDITOR` prevale |
| `colorScheme` | `navy`, `dark`, `light` | schema a ogni avvio; non impostata = ultimo Ctrl+F9 (`state.json`) |
| `icons` | `nerd`, `basic` | icone a ogni avvio; non impostata = ultimo Alt+I (`state.json`) |
| `showHidden` | `no`, `yes` | nascosti nei due pannelli all'avvio |
| `sortBy` | `name`, `size`, `date` | ordinamento dei due pannelli all'avvio, nel senso naturale |
| `deleteDefault` | `delete`, `cancel` | pulsante di Invio nelle conferme di Canc su unità locali |
| `networkDelete` | `permanent`, `off` | Canc sulle unità di rete: cancellazione definitiva dopo conferma, oppure solo un messaggio |
| `networkDeleteDefault` | `delete`, `cancel` | pulsante di Invio nelle conferme di Canc su unità di rete |

- **Creazione** (`loadSettings`): se il file manca e la cartella è scrivibile viene scritto `defaultConfigText()`: intestazione con sintassi, regole di Alt+R e posizione dei file, poi per ogni chiave un blocco di commenti (valori, predefinito, esempi) e la riga `#chiave = <predefinito>`; righe CRLF. Tutte commentate: il file appena creato non cambia nulla. gofm non lo riscrive mai.
- **Avvio** (`newFM`): lettura prima di creare i pannelli; `colorScheme`/`icons` prevalgono su `state.json`; `applyViewSettings` imposta `showHidden` e `sortBy` nei due pannelli; un problema nel file diventa l'avviso della barra di stato (`gofm.ini line N: …: ignored`, con ` (and N more problems)`).
- **Alt+R** (`reloadSettings`, prima della rilettura dei pannelli): rilegge (e ricrea, se manca); applica **solo le chiavi il cui valore è cambiato nel file** rispetto all'ultima lettura e che hanno un valore: schema (`applyScheme` + `recolor`), icone, nascosti e ordinamento nei due pannelli; `editor` e le chiavi della cancellazione valgono subito perché lette al momento dell'uso. Avviso `Settings reloaded from gofm.ini` se qualcosa è cambiato, oppure il problema trovato. Togliere un valore (commentarlo) non cambia lo stato corrente.
- Funzioni di supporto: `settings.deleteDefaultButton(rete)`, `settings.networkDeleteMode()`, `deleteDefaultIndex`, costanti `defDeleteDefault`, `defNetworkDelete`, `defNetworkDeleteDefault`.

### 6.34 Vista ad albero (Ctrl+T, v1.14)

- **Avvio** (`toggleTree`): dal pannello attivo, se è una cartella su disco; altrimenti messaggio (titolo `Tree`): archivio `The tree is not available inside an archive:\nleave it first (←).`, vista piatta `… in the flat view:\nleave it first (Ctrl+B).`, elenco unità `The tree starts from a folder:\nopen a drive first (→ or Enter).`, elenco share `… open a share first …`. La radice (`treeRoot`) è `VolumeName + \` (`C:\`, `\\server\share\`; `/` fuori da Windows); l'albero si apre fino alla cartella (`reveal`) con il cursore su di essa. Nel layout la tabella dell'albero prende il posto del pannello sinistro (`panelsBox.Clear` + `AddItem`); il pannello destro va su quella cartella; il focus va all'albero. Avviso `Tree: → ← open and close folders · Tab or Enter to the files · Ctrl+T back to two panels`.
- **Nodi** (`treeNode`): percorso, nome, profondità, padre, figli letti **alla prima apertura** (`os.ReadDir`, solo cartelle, anche i collegamenti a cartelle con ` ~`, nascosti secondo `showHidden` del pannello sinistro, ordine per nome senza maiuscole). Una cartella illeggibile risulta senza figli.
- **Righe**: una cella per riga, `2 spazi × profondità` + marcatore + icona della cartella + nome, nel colore delle cartelle (attenuato se nascosta). Marcatore: chiuso `U+F054`, aperto `U+F078` (Nerd Font), `+`/`-` con i simboli semplici, spazio se la cartella è stata aperta e non ha sottocartelle. Titolo ` Tree  <radice> ` (+ `  [hidden shown]`). Colori, bordo attivo/inattivo e cursore come i pannelli (`FM.viewOf` restituisce la tabella mostrata per il pannello sinistro).
- **Tasti con il focus sull'albero** (`treeKeys`, prima di ogni altro tasto): ↑ ↓ PgUp PgDn Home End alla tabella; → (`open`): apre un ramo chiuso, su un ramo aperto va alla prima sottocartella; ← (`close`): chiude un ramo aperto, altrimenti va al padre; Backspace padre; Invio/Tab/Shift+Tab: aggiornamento immediato del pannello destro e focus su di esso; Shift+lettera: albero di quell'unità sull'ultima cartella usata (`driveTarget`, la stessa logica di Shift+lettera); Alt+H nascosti e rilettura; Alt+R `gofm.ini` + rilettura dell'albero (mantiene rami aperti e cursore) + rilettura del pannello destro; Alt+I, Ctrl+F9, Ctrl+F2, Ctrl+W, Alt+Q come sempre (F10 nulla dalla v1.16); Ctrl+T esce. Ogni altro tasto (F2…F12, Canc, Ctrl+K, Ctrl+A, Ctrl+B, Alt+F7…) mostra solo l'avviso `Tree: Tab or Enter moves to the files on the right · Ctrl+T back to two panels`; nessuna ricerca digitando.
- **Pannello destro che segue il cursore**: a ogni cambio di riga (`SetSelectionChangedFunc`) `schedule` annulla l'aggiornamento in sospeso (contatore `gen` + `Timer.Stop`) e ne programma uno dopo `treeDelay` = **150 ms**; allo scadere, sul thread dell'interfaccia, se nel frattempo non è arrivato un movimento più recente, `apply` porta il pannello destro sulla cartella (`tryChdir`, che non mostra finestre: un errore va nella barra di stato come `Cannot open <nome>: <errore>`). I movimenti fatti da gofm stesso (apertura, rilettura, `reveal`) usano il flag `quiet` e non spostano il pannello.
- **Albero che segue il pannello destro** (`Panel.followTree`, da `load`): se il pannello destro va in un'altra cartella su disco (non vista piatta), l'albero la rivela (anche su un'altra unità: nuova radice); se rilegge la stessa cartella (operazione, aggiornamento automatico), l'albero rilegge quel ramo, così le cartelle create o cancellate compaiono subito. Alt+E e Ctrl+← dal pannello destro rivelano la sua cartella nell'albero.
- **Con il focus sul pannello destro** tutto funziona come sempre, salvo F5, F6, F12 e l'estrazione della selezione di un archivio, che mostrano `This needs the two panels:\nleave the tree view with Ctrl+T first.`; `destFolder` non restituisce destinazioni (F9 e Alt+U propongono la cartella corrente). Tab torna all'albero.
- **Uscita** (`closeTree`, Ctrl+T da qualunque lato): annulla l'aggiornamento in sospeso, rimette il pannello sinistro nel layout, porta **entrambi i pannelli sulla cartella evidenziata** nell'albero, mantiene attivo il lato che lo era.
- **Stato**: la modalità non viene salvata; durante l'albero `state.json` registra come cartella sinistra quella evidenziata. La barra di stato, con il focus sull'albero, mostra il percorso della cartella evidenziata.
- **Antenati nascosti** (v1.21; scelta dell'utente): `treeView.pin` è la cartella fino a cui l'albero è stato aperto l'ultima volta (`reveal`). `treeNode.load(nascosti, pin)` elenca sempre le cartelle nascoste che stanno sul percorso verso `pin` (`isWithin(cartella, pin)`), attenuate come ogni cartella nascosta; le altre seguono Alt+H. Se un ramo era già stato letto senza la cartella nascosta, `reveal` lo rilegge con `refreshNode` (ciò che era aperto sotto resta aperto). Prima l'albero si fermava al primo antenato nascosto (es. la cartella dell'utente per una cartella sotto `AppData`) e il pannello destro, seguendo il cursore, si spostava lì. Test: `TestTreeHiddenAncestor`, `TestTreeRevealReadsBranchAgain` (`v121_test.go`).
- **Nomi corti 8.3** (v1.21; scelta dell'utente): `reveal` e Ctrl+T convertono il percorso con `longName` (Windows: `GetLongPathName`, solo se il percorso contiene `~`; altrove restituisce il percorso invariato). Così da `C:\PROGRA~1\...` l'albero arriva alla cartella sotto i nomi lunghi, e il pannello destro mostra anch'esso i nomi lunghi. Prima l'albero si fermava all'ultimo antenato con lo stesso nome e il pannello destro, seguendo il cursore, si spostava lì. Se il percorso non esiste resta com'è. Test: `TestTreeShortNames` (`v121_windows_test.go`, saltato se il volume non ha nomi corti).

### 6.35 Prefisso ai nomi (Ctrl+K, v1.14)

- **Elementi** (`selectedNames`): i nomi elencati dei selezionati, altrimenti l'elemento sotto il cursore (mai `..`, unità, share); file e cartelle. Fuori da una cartella su disco i messaggi di `readOnlyHere` (archivio, elenco unità, elenco share).
- **Finestra** (`promptPreview`, §3.4): testo vuoto → nulla; prefisso con `\ /` (su Windows anche `: * ? " < > |`, la regola di F2: `badNameChars`) non digitabile e, se incollato, rifiutato con `The prefix cannot contain …`.
- **Esecuzione** in background (`runTask`, ` Working `, `Adding "<prefisso>" to …`): `opCtx.addPrefix(cartella, nomi, prefisso)` rinomina ciascun elemento in `<prefisso><nome>` **nella sua cartella** (in vista piatta la sottocartella resta); se il nuovo nome esiste già (`Lstat`, quindi senza maiuscole su Windows) l'elemento è **saltato**; altri errori nell'elenco degli errori. Annullabile tra un elemento e l'altro.
- **Dopo**: nessun elemento selezionato; in vista piatta i nomi dell'elenco vengono aggiornati; il cursore resta sull'elemento che aveva (con il nuovo nome). Se qualcosa è stato saltato: messaggio `Add prefix` con `Renamed N of M items.` + `Not renamed, because an item with the new name already exists:` + i nomi (max 8, poi `… and N more`); altrimenti avviso `Renamed N items`.
- **Tasto**: Ctrl+K arriva come `KeyCtrlK` con `ModCtrl` (VT) oppure come `K` con `ModCtrl` (win32-input-mode di Windows Terminal), entrambi gestiti da `ctrlLetter`.

### 6.36 Barra di scorrimento e selezione con Shift (v1.15)

- **Barra** (`scrollbar.go`): dopo il disegno della tabella (`panelView.Draw`, `scrollTable.Draw` per l'albero) `drawScrollbar` calcola con `scrollThumb(righe, altezza interna, prima riga visibile)` inizio e lunghezza del cursore: lunghezza `max(1, round(h²/n))`, inizio `round(offset × (h − lunghezza) / (n − h))`; niente se `n ≤ h`. Disegna `█` nel colore del bordo (attivo o inattivo) sulla colonna del bordo destro.
- **Mouse** (`scrollbarMouse`, nel `MouseHandler` di pannello e albero, prima di quello della tabella): pressione del tasto sinistro sul bordo destro (righe interne) → inizia un trascinamento e il cursore va alla riga `scrollTarget(n, h, y) = round(y × (n−1)/(h−1))`; movimenti con il tasto premuto la aggiornano; il rilascio termina. Il pannello prende il focus. Se l'elenco entra nel riquadro il bordo non reagisce.
- **Shift+movimento** (`isShiftMove`: Shift senza Ctrl/Alt con ↑ ↓ PgUp PgDn Home End; `Panel.shiftMove`): destinazione come i tasti normali (pagina = altezza interna); righe invertite (`shiftRows`): con ↑/↓ quella di partenza (anche al bordo, dove il cursore non si muove); con gli altri quelle dalla partenza esclusa la destinazione, più la destinazione se è la prima o l'ultima riga. `flipMark` salta `..`, unità e share e avvia/annulla la misura delle cartelle come Spazio. Nell'albero Shift+movimento è un movimento normale.

### 6.37 Appunti, uscita, clic destro, ultimo prefisso (v1.16)

> Dalla v1.29 gli appunti sono quelli di Windows e i tasti principali Ctrl+C/X/V (Ctrl+O/I/P restano), con gli avvisi aggiornati: §6.49. Qui la descrizione della v1.16.

- **Appunti** (`clipboard.go`, campo `FM.clip`): Ctrl+O (`clipboardPut(false)`) e Ctrl+I (`clipboardPut(true)`) memorizzano i percorsi completi di `targets()` (fuori da una cartella su disco i messaggi di `readOnlyHere`) e mostrano `<descrizione> copied — Ctrl+P pastes them into the folder of the active panel` oppure `<descrizione> cut — Ctrl+P moves them to the folder of the active panel`. Le marcature restano.
- **Ctrl+P** (`paste`): appunti vuoti → avviso `Nothing to paste: copy with Ctrl+O or cut with Ctrl+I first`; fuori da una cartella su disco i messaggi di sola lettura; gli elementi che non esistono più vengono tolti (se non resta nulla: `The copied items no longer exist.` e appunti svuotati); poi `FM.transfer(elementi, cartella del pannello attivo, taglio, dopo)`, la stessa funzione di F5/F6 (estratta da `copyOrMove` nella v1.16): nomi doppi, tipo diverso, copia su sé stessi, cartelle omonime, file esistenti, motore di copia. Alla fine, dopo un taglio, appunti svuotati; il pannello attivo viene riletto. Funziona anche nel pannello destro della vista ad albero (la destinazione non è l'altro pannello).
- **Uscita** (`FM.quit`): Ctrl+W e Alt+Q (anche con il focus sull'albero); F10 non fa più nulla.
- **Clic destro** (`panelView.rightClick`, nel `MouseHandler` dopo la barra di scorrimento): su una riga (`CellAt`) inverte la marcatura con `flipMark` (`..`, unità e share esclusi), porta il cursore su quella riga e dà il focus al pannello. Nell'albero non fa nulla.
- **Ultimo prefisso** (`FM.lastPrefix`): impostato quando Ctrl+K rinomina con un prefisso valido; `promptPreview` lo propone nel campo (con l'anteprima corrispondente). Non entra in `state.json`.

### 6.38 Prestazioni (v1.17)

- **`scan` (`scan.go`)**: per ogni coppia `Lstat` di origine e destinazione (solo al primo livello); per uno spostamento verso un nome libero sulla stessa unità (`sameVolume`: stesso `VolumeName` su Windows, stesso dispositivo altrove) nulla da leggere: sarà una rinomina. Altrimenti `scanNode` ricorsivo: cartella → `os.ReadDir` della sorgente e, se la cartella esiste nella destinazione, **una** `os.ReadDir` della destinazione in una mappa per nome (`nameKey`: minuscole su Windows); le informazioni dei figli vengono da `DirEntry.Info()` (su Windows già contenute nell'elenco della cartella, nessuna chiamata in più; su Linux una `lstat`). File regolare → somma; file con un file omonimo nella destinazione → conflitto (stesso ordine e stesse regole della vecchia `findConflicts`, che ora è un involucro di `scan`). Risultato `copyPlan{roots, conflicts, total}`; `pairs[i].size` aggiornato.
- **Motore** (`copier.addNode`): usa `fi`, `dstInfo` e i figli del nodo; ciò che `scan` non ha letto (rinomina fallita, errore di lettura) viene letto dal disco come prima. Conseguenza: un file creato nella sorgente dopo la preparazione non viene copiato (la copia riguarda ciò che è stato contato e controllato).
- **Ordinamento**: `entry.lname` (minuscolo) calcolato una volta per voce in `sortEntries`; `entryLess` riceve puntatori. Stesso ordine di prima (test di confronto). Anche la ricerca digitando usa `lname`.
- **Famiglia del file**: `entry.fam` (indice + 2, 0 = da calcolare) impostata da `render` e usata da colore, icona e tipo; azzerata con `lname` quando la vista piatta rinomina una voce.
- **Totali** (`panelTotals`, `Panel.totals()`): file e byte elencati, numero di voci, conteggio/file/byte/misura in corso dei selezionati; calcolati alla prima richiesta dopo un `render` (che li invalida) o se cambia il numero di voci o di marcature (rete di sicurezza). Prima venivano ricalcolati a ogni fotogramma, cioè a ogni tasto, con un percorso costruito per ogni elemento selezionato.
- **Misure** (`bench_test.go`, `go test -run XXX -bench . -benchmem`, Linux, Ryzen 9 9900X):

| Benchmark | v1.16 | v1.17 |
|---|---|---|
| Preparazione di F5: 10 000 file in 50 cartelle, metà già nella destinazione | 76,6 ms · **30 106** stat | 21,3 ms · **15 105** stat (su Windows: 0 per file, non misurato) |
| Ordinamento per nome di 200 000 voci | 545 ms · 9,9 M allocazioni | 148 ms · 0,2 M |
| Fotogramma con 200 000 voci e 1 000 selezionate | 3,08 ms | 1,05 ms |
| Ricostruzione di 20 000 righe (`render`, non ottimizzata) | 26 ms | 24,5 ms |

Il conteggio delle stat è fatto con `strace -c` su un test che esegue solo la preparazione. La ricostruzione completa delle righe a ogni marcatura (punto 6 della valutazione) resta il costo maggiore sugli elenchi enormi: circa 250 ms con 200 000 voci.

### 6.39 Novità della v1.18

**Cursore sul primo elemento.** `firstRow(list, nome)`: con un nome lo cerca (prima esatto, poi senza maiuscole: con due nomi che differiscono solo per le maiuscole vince l'ultimo, come prima); senza nome o se non c'è, la prima voce dopo `..` (`..` se è l'unica). Vale per ogni `load` con nome vuoto o assente: entrata in cartella, unità, share, archivio e sue sottocartelle, Alt+L, Shift+lettera, chiusura della vista piatta (`load("")`) e dell'albero (il pannello sinistro con `chdir(cartella, "")`; quello destro, se era già sulla stessa cartella, non viene riletto e mantiene il cursore). Risalire passa il nome della cartella lasciata, quindi il cursore va lì. Le riletture usano `nextSurvivor` (§6.24).

**Doppio clic** (`panelView.doubleClick`, in `clipboard.go` accanto al clic destro): gestisce `tview.MouseLeftDoubleClick` (tview lo genera al posto del secondo clic entro 500 ms). Riga sotto il puntatore con `CellAt`; fuori dall'elenco nulla; il pannello prende il focus e diventa attivo; se la riga è quella del cursore chiama `Panel.enter()` (l'azione di Invio), altrimenti sposta solo il cursore.

**Iniziali maiuscole (Ctrl+R, `capitalize.go`).**
- `titleWords`: maiuscola (`unicode.ToUpper`) la prima lettera del nome e ogni lettera che segue spazio, `_` o `-`; il resto invariato. `capitalizedName(nome, cartella)`: per i file l'estensione (`filepath.Ext`) resta com'è (`foto.JPG` → `Foto.JPG`, `archive.tar.gz` → `Archive.tar.gz`); un nome che inizia con un punto senza altri punti (`.profile`) non ha estensione; per le cartelle tutto il nome (`some dir.v2` → `Some Dir.v2`).
- Elementi: `selectedNames()` (selezionati o elemento sotto il cursore; file e cartelle); fuori da una cartella su disco i messaggi di sola lettura. Se nessun nome cambia: avviso `Ctrl+R: the words of <descr> already start with capitals`.
- Conferma (Modal) `Capitalize the words of this name?` / `… of N names?` + `vecchio → nuovo` (al massimo 6, poi `… and N more`) + eventuale `N names already capitalized: left as they are.` + `A name that already exists is skipped.`; pulsanti **`Rename`** (predefinito) e `Cancel`.
- In background `renameEach(cartella, nomi, nuovoNome)` (generalizzazione di `addPrefix`): salta i nomi che non cambiano; se il nuovo nome esiste ed **è un altro file** → saltato; se è **lo stesso file** (`os.SameFile`: cambio di sole maiuscole su un file system che non le distingue) → rinominato. Dopo: `afterRename` comune a Ctrl+K (voci della vista piatta aggiornate, nessuna selezione, cursore che segue il suo elemento, elenco dei saltati `Renamed N of M items…` oppure avviso `Renamed N items`).

**Nomi doppi in vista piatta.** In `transfer`, se `duplicateTargets` trova destinazioni uguali (con `normPath`: senza maiuscole su Windows), una goroutine esegue `resolveDuplicates(coppie, chiedi)` con `askSync`:
- il primo file con un nome è "scelto"; per ogni file successivo con lo stesso nome la domanda `Selected files with the same name (i of n):` + nome + `Chosen:   <percorso> · <dim> · <data>` + `This one: <percorso> · <dim> · <data>` (percorsi relativi alla cartella comune dei due; ` (newer)` sul più recente di oltre 2 s) + `Skip keeps the chosen file; Overwrite takes this one instead.`, con i pulsanti dei conflitti: **Skip** (predefinito), Skip all, Overwrite, Overwrite all, Cancel (o Esc: annulla tutto);
- le coppie scartate non vengono copiate né spostate (restano nella sorgente); l'ordine degli elementi resta quello della selezione;
- poi `transferPairs` prosegue come sempre (copia su sé stessi, cartelle omonime, file già presenti nella destinazione), con il titolo calcolato sugli elementi rimasti.

**Scambio dei pannelli (Ctrl+U, `FM.swapPanels`).** Con l'albero aperto `This needs the two panels:…` (sul pannello dell'albero vale l'avviso dell'albero). Altrimenti `fm.left, fm.right = fm.right, fm.left`, `panelsBox` ricostruito, `setActive` sul pannello che ora sta sul lato che era attivo, stato salvato, avviso `Panels swapped — Ctrl+U to swap them back`. Cartella, archivio, vista piatta, filtro, ordinamento e senso, nascosti, selezioni e misure, cursore e scorrimento viaggiano con il pannello; Ctrl+→/Ctrl+← seguono i lati.

**Pausa**: vedi §6.10 e la tabella delle decisioni.

### 6.40 Riquadro delle operazioni e coda (v1.19)

**Coda (`queue.go`).** `FM.queue` (`opQueue`: `jobs []*job`, `nextID`, ticker) contiene le operazioni di copia, spostamento e incolla; la prima è quella in corso. Un `job` ha `id`, `title`, `state` (`jobQueued` → `jobAsking` → `jobRunning`), `start func(*job)`, `o *opCtx` e `meter *rateMeter` (assenti finché non gira), `cancel`, `stopped chan struct{}`, `finished`.
- `transfer(elementi, dest, move, after)` non lavora più subito: `enqueue(verbo+" "+describe(elementi)+" → "+dest, start)`. Se prima ce ne sono altre, avviso `Queued: <titolo> (N before it) — F8 shows the operations`. Le marcature e le misure del pannello si tolgono **subito** (`resetSizes`, `render`), così si possono marcare altri elementi; Ctrl+P dopo un taglio svuota subito gli appunti.
- `startNext()`: se la prima operazione è `jobQueued` la porta a `jobAsking` e chiama `start` sulla goroutine dell'interfaccia: qui partono i controlli e le domande di sempre (`transferJob`: cartella di destinazione sparita, nomi doppi della vista piatta, tipo diverso con lo stesso nome, copia su sé stessi con `askSelfCopiesOr`, cartelle omonime con `askMergeOr`). Ogni uscita (annullata, nulla da fare, errore) chiama `j.finish()`.
- `j.run(titolo, fn, done)` porta a `jobRunning`, crea `opCtx` e misuratore e avvia `fn` in una goroutine (su Windows con `LockOSThread`). I file già presenti si chiedono da lì con `askSync` (fase `Waiting for your answer…` nel riquadro). Alla fine, sulla goroutine dell'interfaccia: `refreshAll`, `done`, `jobReport` (avviso `Cancelled: <titolo>` o `Done: <titolo>`, oppure la finestra degli errori `reportErrors`), `finish`.
- `finish()` è idempotente: toglie l'operazione dalla coda, chiude `stopped`, aggiorna il riquadro e fa partire la successiva.

**Riquadro (`queuePane`).** `FM.root` (Flex verticale) contiene pannelli, riquadro (solo se ci sono operazioni), barra di stato e barra dei tasti: `showQueue()` lo ricostruisce, avvia o ferma il ticker da 250 ms. Bordo ` Operations — F8 ` (con ` (N waiting, ↑↓ to see them)` se le attese sono più di quelle visibili), doppio e nel colore attivo quando ha il focus. Altezza `paneHeight(attese) = 2 + 3 + min(max(attese,1),3) + 1` righe (7–9):
- 3 righe dell'operazione in corso (`jobLines`): `▶ <titolo>` (+ ` — PAUSED`); barra con percentuale e `X of Y · velocità · m:ss left` (in pausa `PAUSED — Resume to go on`), oppure la fase; il file corrente troncato a sinistra. Durante i controlli iniziali: `waiting for your answer (or checking the folders)…`;
- lista (`Table`) delle operazioni in attesa: `N. <titolo>  queued`, oppure `No other operations queued`;
- `Form` con i pulsanti **`Pause`** (diventa **`Resume`**), **`Cancel`**, **`Remove`**.

**Comandi.** `queuePause` alterna `opCtx.paused` dell'operazione in corso (il motore si ferma con `waitIfPaused`, §6.10; i campioni della velocità si azzerano); `queueCancel` imposta l'annullamento (se è ancora alle domande, `cancel` vale alla partenza); `queueRemove` toglie l'operazione in attesa selezionata nella lista. **F8** (`focusQueue`): senza operazioni avviso `F8: no operations are running or queued`; altrimenti focus sulla lista (se ci sono attese) o sui pulsanti. Con il focus nel riquadro `keys` passa a `queueKeys`: F8 o Esc tornano al pannello attivo, Tab/Shift+Tab passano tra lista e pulsanti, il resto va alla lista o ai pulsanti; fanno eccezione Ctrl+F2, Ctrl+W e Alt+Q (`paneGlobalKey`). Quando il riquadro si chiude con il focus dentro, il focus torna al pannello attivo.

**Uscita (`quitQueue`).** Con operazioni: conferma `An operation is running:\nquit anyway? It is cancelled.` (o `N operations running or queued:\nquit anyway? The running one is cancelled.`), pulsanti **Cancel** (predefinito) e **Quit**. Quit scarta le attese, annulla quella in corso, aspetta `stopped` per al massimo 5 s e poi esce.

**Limiti.** Le domande sono finestre modali: mentre una è aperta i tasti vanno a lei (per mettere in coda un'altra operazione si risponde prima). Le operazioni non in coda (cancellazione, ZIP, estrazione…) aprono ancora la finestra ` Working ` e possono girare insieme a una copia della coda.

### 6.41 Prestazioni (v1.20)

Due punti della valutazione dell'11/11/2026 (profilazione dei benchmark di `bench_test.go`); nessun cambiamento di comportamento.

- **Ordinamento per indici** (`sortEntries`). Il profilo mostrava che con `sort.SliceStable` il 75% del tempo andava a **spostare le voci**: un ordinamento stabile (inserzione + fusione `symMerge`) sposta gli elementi O(n log² n) volte, ogni `entry` è circa 120 byte e lo scambio passava dalla reflection (`reflectlite.Swapper`). Ora si ordina un `[]int32` di indici con `slices.SortStableFunc` e il confronto a tre vie `entryCmp` (una chiamata per confronto invece delle due che servirebbero con `entryLess`); poi le voci vanno al loro posto **sul posto**, ciclo per ciclo della permutazione (`idx[k] = -1` segna le posizioni già riempite): ogni voce si copia una volta e non serve una seconda copia dell'elenco. Ordine identico a prima (stabile, stessi criteri): `TestSortPointersSameOrder` e `TestSortKeysSameOrder`.
- **`escapeName`** al posto di `tview.Escape` per il testo delle righe dei pannelli (`render`) e dell'albero (`treeView.render`). `tview.Escape` applica un'espressione regolare a ogni stringa; un tag di colore richiede `[`, quindi i nomi senza `[` (quasi tutti) si usano così come sono, gli altri passano per `tview.Escape`. Risultato identico (`TestEscapeName`). Le altre chiamate a `tview.Escape` (titoli, finestre, barra di stato) restano: sono poche stringhe per fotogramma.
- **Misure** (`go test -run XXX -bench . -benchmem`, **Windows 11**, Ryzen 9 9900X; prima e dopo sulla stessa macchina):

| Benchmark | v1.19 | v1.20 |
|---|---|---|
| Ordinamento per nome di 200 000 voci | 145 ms | **62 ms** |
| Ordinamento per dimensione di 200 000 voci | 126 ms | **47 ms** |
| Ricostruzione di 20 000 righe (`render`) | 27 ms · 400 k allocazioni | **22 ms** · 340 k |
| Fotogramma con 200 000 voci e 1 000 selezionate | 1,2 ms | 1,1 ms (invariato) |
| Preparazione di F5 (10 000 file, metà già presenti) | 10,5 ms | invariato (77% del tempo in chiamate di sistema) |

La memoria dell'ordinamento resta quella di prima (le nuove allocazioni sono solo gli indici, 4 byte per voce). La ricostruzione completa delle righe a ogni marcatura resta il costo maggiore sugli elenchi enormi (circa 220 ms stimati con 200 000 voci): il rimedio è la tabella "virtuale" (punto 1 della valutazione), fatta nella v1.24 (§6.44).

### 6.42 Cartelle ordinate per dimensione e aggiornamento completo (v1.22)

**Cartelle per dimensione.**
- `Panel.measuresAll()`: vero quando il pannello è ordinato per dimensione e mostra una cartella su disco o dentro un archivio (non l'elenco delle unità o delle share, non la vista piatta, che elenca solo file).
- `measureFolders()` (chiamata da `load` dopo le misure delle cartelle marcate, e da `setMarks`, cioè dopo F12): con `measuresAll` avvia `ensureSize` per **ogni** cartella dell'elenco, con lo stesso meccanismo delle cartelle marcate (§6.18: misura ricorsiva `treeStats` in background, al massimo `sizeWorkers` = 3 alla volta, risultato accettato solo se l'oggetto `dirSize` è ancora nella mappa). Altrimenti **annulla e dimentica** le misure delle cartelle non marcate: lasciare l'ordinamento per dimensione ferma le visite su un disco lento. Restituisce vero se qualche totale è già noto (dentro un archivio la misura è immediata, dalle voci in memoria): allora `load` riordina subito, prima di disegnare.
- `sortEntries`: con l'ordinamento per dimensione imposta per ogni cartella `entry.dsize = folderSize(e)` (totale misurato, **−1** se non ancora misurata). `entryCmp` confronta `dsize` fra cartelle e `size` fra file; le cartelle restano sempre prima dei file. Una cartella in misura è quindi la più piccola: in fondo alle cartelle con il senso decrescente (predefinito), in cima con quello crescente.
- Quando arriva un totale e `measuresAll` è vero, `resortSoon()` (come `renderSoon`: un solo riordino per una raffica di risultati) chiama `resort()`: riordina `p.entries` (escluso `..`) senza rileggere la cartella, ridisegna, ripristina lo scorrimento e rimette il cursore **sullo stesso nome**. Le marcature sono per nome e restano.
- Colonna della dimensione: con `measuresAll` ogni cartella mostra `…` durante la misura e poi il totale (prima solo le marcate); anche la barra di stato mostra il totale della cartella sotto il cursore.
- `dropSize` (smarcatura) non annulla nulla con `measuresAll`: il totale serve all'ordinamento.
- Le misure restano legate al luogo (`sizesLoc`, §6.18): le riletture automatiche le conservano, il cambio di cartella, Alt+R e Ctrl+L le rifanno. Inizio di una copia o di uno spostamento: `resetSizes` della sorgente come prima, poi la rilettura misura di nuovo.

**Ctrl+L (`FM.fullRefresh`).**
- Intercettato in `FM.keys` **prima** del riquadro delle operazioni e dell'albero, quindi vale ovunque sulla pagina principale. Con una finestra di dialogo aperta (pagina in primo piano diversa da `main`) fa **solo** `Application.Sync()` e non tocca i dati, così una domanda in corso non cambia sotto gli occhi.
- Passi: ricerca digitando azzerata; `reloadSettings` (come Alt+R: solo le chiavi cambiate nel file); con l'albero aperto `tree.refresh()` (rami aperti e cursore conservati); per i due pannelli `resetSizes` (misure rifatte) e `diskAt` azzerato (spazio libero rimisurato subito, senza l'attesa di 2 s); rilettura dei due pannelli (`refreshAll`; con l'albero solo il pannello destro), che rilegge anche l'elenco delle unità e, in vista piatta, l'albero dei file; `recolor()`; avviso `Refreshed: folders, settings and screen` (se `reloadSettings` ha segnalato un errore di `gofm.ini`, resta quello); `Application.Sync()`: al disegno successivo tview fa ridisegnare al terminale **ogni** cella, il che ripara uno schermo sporcato da un altro programma o da un ridimensionamento.
- Marcature, cursore, scorrimento, filtro, ordinamento e vista piatta restano; le operazioni in coda continuano.
- Barra dei tasti: `C+l Refresh` dopo `Alt+I Icons`; riepilogo Ctrl+F2: sezione *View*.

### 6.43 Storico delle cartelle e piccole ottimizzazioni (v1.23)

**Storico (`history.go`).**
- Ogni `Panel` ha `hist []histLoc`, `histPos` e `histNav`. Una voce `histLoc` è `{dir, arch, inner, sel}`: cartella su disco (`""` = elenco unità, `\\server` = elenco share; per un archivio la cartella che lo contiene), file dell'archivio e cartella interna (con `/`), e `sel`, il nome su cui era il cursore quando il pannello ha lasciato il luogo. Due voci sono lo stesso luogo se coincidono archivio e cartella interna, oppure (fuori dagli archivi) la cartella con `samePath` (senza maiuscole su Windows); `sel` non conta.
- **Registrazione**: alla fine di ogni `load` riuscito, `noteLocation(prevSel)` (`prevSel` = elemento sotto il cursore nell'elenco mostrato **prima** del caricamento). Se il luogo è quello della voce corrente non fa nulla (riletture, aggiornamento automatico, vista piatta, filtro, ordinamento); altrimenti salva `prevSel` nella voce che si lascia, scarta le voci in avanti, aggiunge il luogo e porta `histPos` in fondo. Oltre `histMax` = 100 voci si scartano le più vecchie. Il primo caricamento del pannello crea la prima voce. Un `tryChdir` fallito non registra nulla (il ritorno al luogo precedente coincide con la voce corrente).
- **Alt+← / Alt+→** (`FM.keys`, KeyLeft/KeyRight con ModAlt senza Ctrl, prima di Ctrl+frecce; ricerca digitando azzerata): `goHistory(∓1)`. Agli estremi avviso `History: no previous folder` / `History: no next folder`. Altrimenti salva nella voce corrente il nome sotto il cursore, imposta `histNav` (così `noteLocation` non registra né tocca `sel`) e apre la voce con `openLoc`; riuscito, `histPos` passa alla voce aperta.
- `openLoc`: fuori dagli archivi `tryChdir(dir, sel)`. Per un archivio: `os.Stat` del file, `openArchive` (elenco delle voci), controllo che la cartella interna esista (`archHasFolder`: voce con quel nome o con quel prefisso), poi `tryChdir` alla cartella che contiene l'archivio (chiude l'eventuale archivio mostrato) e apertura dell'archivio sulla cartella interna con il cursore su `sel`.
- **Luogo che non si apre**: la voce esce dallo storico (`histPos` corretto se era prima), il pannello resta dov'è, finestra ` History ` con `It no longer exists:` (errore di tipo "non esiste") o `It cannot be opened:`, il luogo, l'errore e `It has been removed from the history.`
- Con il focus sull'albero Alt+←/→ danno l'avviso dell'albero (prima andavano a `→`/`←` dell'albero); il pannello destro ha il suo storico anche con l'albero aperto. Ctrl+U scambia gli storici con i pannelli.
- **Windows Terminal** lega per impostazione predefinita Alt+frecce a *moveFocus* (spostamento tra riquadri divisi). README: se il tasto non arriva, togliere i due collegamenti nelle impostazioni (*Actions*) o impostarli a `unbound`.

**Piccole ottimizzazioni** (punto F della valutazione dell'11/11/2026; misure su Linux in `bench_test.go`, `BenchmarkJumpToFlat200k` e `BenchmarkCopySmallFiles` nuovi):
- **Ricerca digitando in vista piatta** (`jumpTo`): il nome del file si prende con `filepath.Base` dal nome minuscolo già tenuto nella voce (`lname`) invece di `strings.ToLower(filepath.Base(nome))` per ogni voce e ogni tasto (la conversione in minuscolo non crea separatori, quindi il risultato è lo stesso). 200 000 file: 31 → **7 ms** per tasto, 404 000 → circa 1 000 allocazioni.
- **Copia portabile** (`copyFileGo`, usata fuori da Windows): buffer da 1 MB da un `sync.Pool`, e destinazione avvolta in `writerOnly` per nascondere `(*os.File).ReadFrom`. Scoperto nella v1.23: con `ReadFrom` presente `io.CopyBuffer` non usava affatto il buffer passato (copia a 32 KB con un buffer proprio), quindi ogni file allocava 1 MB inutilmente. 200 file da 4 KB: 216 MB → **0,2 MB** allocati. Su Windows la copia usa `CopyFileExW` (§8.4): nessun effetto.
- **Voci per puntatore** a `entryStyle`, `iconFor`, `iconColor`, `entryKind` (prima per valore, circa 150 byte per riga): nessun guadagno misurabile su `BenchmarkRender20k` (il costo è nella costruzione delle celle della tabella, oggetto della tabella "virtuale" prevista nella v1.24).

### 6.44 Tabella virtuale (v1.24)

- **`panelContent`** (`vtable.go`) implementa `tview.TableContent` (scritture ignorate con `TableContentReadOnly`): `GetRowCount` = numero di voci, `GetColumnCount` = 5, `GetCell(riga, colonna)` costruisce le 5 celle della riga con `buildRow` alla prima richiesta e le tiene in `rows` (mappa riga → celle). `newPanel` la installa con `Table.SetContent`.
- **`render`** non costruisce più celle: registra l'impaginazione (`nameW` dalla larghezza, simboli o Nerd Font, `measureAll`, `now` per le date) e chiama `reset`, che svuota la cache; poi, come prima, cursore limitato all'elenco, scorrimento ripristinato, titolo. Ogni modifica che prima passava da `render` (marcature, misure delle cartelle, ordinamento, filtro, schema, icone, larghezza) si vede quindi al disegno successivo. Nessun punto del codice cambia `p.entries` senza un `render` (verificato).
- **Disegno**: tview chiede le celle delle righe visibili (e della riga del cursore): circa 5 × altezza celle per fotogramma, costruite una volta e riusate nei fotogrammi successivi. Lo scorrimento costruisce le righe nuove; la cache si svuota oltre `cellCacheMax` = 2 000 righe.
- **Icona sul cursore**: lo stile selezionato dell'icona (colore del testo del cursore nel pannello attivo, colore della famiglia su `#2B3F6E` nell'inattivo) si applica in `GetCell` a ogni richiesta, perché dipende dal pannello attivo e non solo dalla voce; prima lo faceva `styleCursorIcon` prima di ogni disegno (tolta).
- **Misure** (`go test -run XXX -bench . -benchmem`, Linux, macchina di sviluppo; nuovo `BenchmarkMarkAndDraw200k`: una marcatura in vista piatta di 200 000 file e il fotogramma che segue):

| Benchmark | v1.23 | v1.24 |
|---|---|---|
| Marcatura + fotogramma, 200 000 voci | ~390 ms · 357 MB · 3,4 M allocazioni | **~8,5 ms** · 0,2 MB · 13 k |
| `render` di 20 000 righe | ~40 ms · 35 MB · 340 k allocazioni | **~0,4 ms** · 160 B · 8 |
| Fotogramma con 200 000 voci e 1 000 selezionate | ~2,0 ms | ~2,0 ms (invariato) |

### 6.45 Letture in parallelo e albero in background (v1.25)

**Ricerca di un testo** (`opCtx.search`, `ops.go`).
- La visita resta `filepath.WalkDir` in sequenza (ordine dei nomi), con gli stessi filtri (nascosti, nome). Ogni candidato riceve un indice progressivo; senza testo da cercare entra subito nei risultati; con un testo va a un canale letto da `searchWorkers` = 4 goroutine che chiamano `fileContainsBuf`.
- La visita si ferma quando le corrispondenze trovate sono almeno `limit` (2000): tutti i candidati già consegnati hanno un indice minore di quelli non ancora visitati, quindi le prime `limit` corrispondenze nell'ordine della visita sono fra quelle già controllate. Alla fine: attesa dei lettori, ordinamento per indice, taglio a `limit`. Risultato identico alla ricerca un file alla volta (verificato da un test con un riferimento sequenziale).
- **Buffer riusati**: ogni lettore ha un `containsBufs` (blocco da 256 KB + copia in minuscolo) riusato per tutti i suoi file; `lowerInto` converte in minuscolo senza nuova memoria quando il blocco è ASCII e altrimenti usa `bytes.ToLower` come prima (stesse corrispondenze). Prima ogni file allocava 256 KB e ogni blocco una copia: 2,7 GB per 10 000 file piccoli.

**Vista piatta e preparazione delle copie** (`flat.go`, `scan.go`).
- `fanout` (`scan.go`): esegue un lavoro in un'altra goroutine se uno degli `n − 1` posti è libero, altrimenti subito nella goroutine chiamante; così un albero profondo non resta mai in attesa di un posto (nessun blocco possibile) e le goroutine sono al massimo `dirReaders` = 8 per operazione.
- `flatScan` → `flatDir(dir)`: `os.ReadDir` (ordinato per nome), per ogni voce gli stessi filtri di prima; le sottocartelle vanno a `fanout`; le parti (`parts[i]`, una per voce) si riuniscono nell'ordine delle voci, cioè l'ordine di `WalkDir`. Un contatore atomico ferma le letture a `maxFlatEntries`; l'elenco si taglia al limite. Con le letture in parallelo, **quali** file entrano nel limite può differire da una visita in sequenza.
- `scan` → `scanNode(n, fanout)` legge sorgente e destinazione di una cartella e passa le sottocartelle a `fanout`; i figli restano nell'ordine dell'elenco. Totale e conflitti si raccolgono **dopo**, con `collectPlan` in ordine di sorgente: le domande sui file esistenti arrivano nello stesso ordine di prima, e il totale per coppia (`pairs[i].size`) è lo stesso. L'albero letto resta a disposizione del motore di copia come prima.

**Albero** (`tree.go`).
- `readTreeChildren(n, nascosti, pin)` legge e ordina le sottocartelle **senza modificare** `n`; `treeNode.load` la usa come prima (lettura sincrona per `reveal`, Alt+R, apertura dell'albero).
- → su un ramo mai letto (`open`, con `treeReadAsync` vero): `loadInBackground` segna `loading`, ridisegna (marcatore `…`), legge in una goroutine e con `queue` (sulla goroutine dell'interfaccia) imposta figli e `loaded`, apre il ramo se ha sottocartelle e ridisegna lasciando il cursore dov'è (senza far muovere il pannello destro). Un → sullo stesso ramo durante la lettura non fa nulla. Se nel frattempo l'albero è stato chiuso, o il ramo è stato letto da altro (Alt+R, pannello destro), il risultato si scarta.
- I test che usano l'albero senza far girare l'interfaccia mettono `treeReadAsync` a falso in `TestMain`; `TestTreeBackgroundRead` lo riattiva con l'interfaccia in esecuzione.

**Misure** (Linux, 2 processori, disco locale; benchmark nuovi `BenchmarkFlatScan10k`, `BenchmarkSearchContent10k`: 200 cartelle × 50 file da 2 KB):

| Benchmark | v1.24 | v1.25 |
|---|---|---|
| Ricerca di un testo, 10 000 file | ~800 ms · 2,7 GB | **~41 ms** · 9 MB |
| Vista piatta, 10 000 file | ~26 ms | ~20 ms |
| Preparazione di F5 (10 000 file, metà già presenti) | ~29 ms | ~21 ms |

Il guadagno atteso maggiore, sulle share, non è misurabile qui: da provare su Windows.

### 6.46 Archivi grandi (v1.26)

Misurato prima di intervenire (Linux, ZIP di 200 000 file vuoti in 200 cartelle × 10 sottocartelle, benchmark nuovi `BenchmarkArchOpen200k`, `BenchmarkArchNavigate200k`, `BenchmarkArchSizeSort200k`, `BenchmarkExtractPick200k`): apertura ~80 ms (quasi tutto `zip.OpenReader`), un passo di navigazione ~3 ms (una scansione delle voci senza allocazioni), ordinamento per dimensione della radice **~1,2 s**, filtro dell'estrazione con le 200 cartelle marcate **~290 ms**. Si è intervenuti solo sugli ultimi due e sulle letture ripetute.
- **`archView.folderTotal(cartella)`** (`archive.go`): alla prima richiesta costruisce `totals` (cartella → file, byte) con una sola passata: ogni file (non cartella) si aggiunge a ogni cartella sopra di lui (`LastIndexByte` sul nome pulito). Stessi valori della scansione per prefisso `cartella+"/"` di prima (verificato su 3 000 voci con nomi con `\`, `/` iniziale, cartelle esplicite e doppioni). Lo usano `ensureSize` (cartelle marcate e ordinamento per dimensione, §6.42) e F3 su una cartella dell'archivio. Prima ogni cartella scorreva tutte le voci: con l'ordinamento per dimensione `cartelle × voci`.
- **`archView.find(nome)`**: indice nome pulito → posizione, alla prima richiesta; con nomi doppi vale il primo, come `findArchEntry` (usato da F3 su un file dell'archivio).
- **`selectionPicker(elementi)`**: filtro di `extractSelected` con un insieme; per ogni voce si cercano il nome e le cartelle sopra di lui (dal più vicino). Stesso risultato del ciclo sugli elementi per elementi fratelli (la selezione di un pannello), anche con nomi che condividono un prefisso (`top1`, `top10`).
- **Estrazione** (`extractFiltered`): mappa delle cartelle già create (`made`), una `MkdirAll` per cartella invece che per file; un errore non viene memorizzato (si ritenta).
- **Alt+U** (`archiveRoots`): una lettura dell'archivio per radice unica e cartelle di primo livello (prima due: `archiveSingleRoot` e `archiveTopFolders`, rimaste per gli altri usi); l'estrazione lo rilegge per conto suo, come prima.

| Benchmark | v1.25 | v1.26 |
|---|---|---|
| Ordinamento per dimensione della radice (200 cartelle) | ~1 030–1 170 ms | **~20 ms** la prima volta, ~8 ms poi |
| Filtro della selezione (200 cartelle marcate) | ~293 ms | **~21 ms** |
| Apertura | ~80 ms | ~80 ms (invariata) |
| Passo di navigazione | ~3 ms | ~3 ms (invariato) |

### 6.47 Clic sul percorso e separatore mobile (v1.27)

**Clic sul percorso** (`title.go`).
- `updateTitle` conserva il titolo come mostrato, senza gli spazi intorno (`titleShown`), e quante rune del luogo sono state sostituite da `…` a sinistra (`titleCut`). tview scrive il titolo da `x + 1` del bordo e il titolo comincia con uno spazio: la colonna `x` del clic corrisponde alla colonna `x − (bx + 2)` del titolo, tradotta in runa con le larghezze dei caratteri (`uniseg`, due colonne per i caratteri larghi).
- `panelView.MouseHandler`, prima delle altre regole e dopo la barra di scorrimento: un `MouseLeftClick` sulla riga del bordo superiore dà il focus al pannello (che diventa attivo) e chiama `titleClick`. Con il percorso tagliato la runa 0 è `…`: **Go to** (`gotoDialog`, che propone la cartella del pannello); le altre si spostano di `titleCut − 1`.
- `diskParts(percorso)` divide un percorso su disco nelle sue cartelle (runa iniziale e finale, cartella di destinazione, nome su cui mettere il cursore = cartella successiva del percorso): `C:\` per l'unità, `\\server` (elenco share) per un percorso UNC, `/` su Unix; il separatore dopo un nome appartiene a quel nome. `titleParts` toglie l'ultima parte (la cartella corrente, che non fa nulla); niente parti per elenco unità ed elenco share. Dentro un archivio: le cartelle sopra l'archivio (portano fuori, la cartella dell'archivio con il cursore sull'archivio), l'archivio (la sua radice, cursore sulla prima cartella interna del percorso) e le cartelle interne (`inner`).
- `openPart`: `chdir(cartella, nome)` (esce da archivio e vista piatta) oppure, dentro l'archivio, `inner` + `load(nome)`. Un clic oltre il luogo (`[sort: …]`, filtro, vista piatta) non fa nulla.

**Separatore mobile** (`split.go`).
- `fm.panelsBox` è un `splitFlex` (un `tview.Flex` con il proprio `MouseHandler`); `fillPanels(sinistra, destra)` (avvio, Ctrl+U, apertura e chiusura dell'albero) mette i due lati con le proporzioni `split` e `1000 − split` (millesimi; `splitHalf` = 500 all'avvio, non salvato).
- `onDivider(x, y)`: colonna del bordo sinistro del lato destro, oppure colonna del bordo destro del lato sinistro se quel lato non mostra la barra di scorrimento (`hasScrollbar`, con `scrollThumb`), nelle righe dei pannelli.
- `MouseLeftDown` sulla maniglia: inizio del trascinamento, il `splitFlex` si prende il mouse (secondo valore restituito) finché il tasto non viene rilasciato; `MouseMove`: `dragTo(x)` porta l'inizio del lato destro alla colonna `x`, con almeno `splitMinWidth` = 34 colonne per lato (2 bordi + 4 marca e icona + 6 nome + 9 dimensione + 11 data + 2), e imposta `split` arrotondando per eccesso, perché tview dà al lato sinistro `⌊larghezza × split / 1000⌋` colonne; `MouseLeftUp`: fine. `MouseLeftDoubleClick` sulla maniglia: `split` = 500. Un clic semplice sulla maniglia non arriva ai pannelli.

### 6.48 Ordine della coda e operazioni sospese (v1.28)

- **Sospensione** (`ops.go`): `opCtx.suspended`, accanto a `paused`. `waitIfPaused` attende finché l'operazione è in pausa **o** sospesa (`held()`), e torna subito con Cancel; il motore la chiama già dove serve (prima di ogni file nei lavoratori, nel lettore della copia Go a ogni blocco, nella callback di `CopyFileExW`, nelle rinomine dello spostamento, nella lettura delle cartelle), quindi la sospensione ferma anche un file a metà. In `transferPairs`, dopo la lettura delle cartelle e prima della domanda sui file già presenti, un `waitIfPaused` in più: un'operazione sospesa durante la lettura fa la domanda solo quando riprende, non sopra quella che gira al suo posto.
- **Run now** (`queueRunNow`, pulsante o Ctrl+Enter sulla lista): se l'operazione in corso è ancora in `jobAsking` (controlli o domande) avviso `Run now: wait until “…” has started (it is checking the folders or asking)`; altrimenti la sospende (se lavora e non è annullata), toglie la scelta dalla sua posizione e la mette in testa (la sospesa diventa seconda), avviso `Running now: <titolo> — suspended: <titolo>`, `startNext`. Più sospese possono stare in coda.
- **`startNext`**: se la prima operazione è sospesa, toglie la sospensione e azzera i campioni della velocità (come dopo una pausa); se non è partita, la avvia come prima. Quando l'operazione portata in cima finisce, `finish` la toglie e `startNext` fa riprendere la sospesa che ora è prima.
- **Up / Down** (`queueMove(∓1)`, pulsanti o Shift+↑/↓ sulla lista): scambia l'operazione scelta con quella prima o dopo fra le **attese** (posizioni da 1 in poi) e la tiene scelta; in cima avviso `Already the next one: Run now (Ctrl+Enter) starts it now`, in fondo `Already the last one`.
- **Lista**: `N. <titolo> — queued`, oppure `— suspended at NN%` (con `, paused` se l'utente l'aveva messa in pausa), oppure `— cancelling…` (`waitingState`).
- **Remove** su un'operazione sospesa: la annulla (`Cancelling: <titolo>`); esce dalla coda quando il suo lavoro si è fermato (file a metà rimosso), con il resoconto `Cancelled: …`. Su un'operazione mai partita la toglie come prima.
- **Uscita** (`quitQueue`): annulla tutte le operazioni partite (in corso e sospese) e aspetta che si fermino, al massimo 5 s in tutto.
- Pulsanti nell'ordine **Pause, Cancel, Remove, Up, Down, Run now**; riepilogo Ctrl+F2: `F8` e le righe `Shift+↑↓` e `Ctrl+Enter` del riquadro.

### 6.49 Ctrl+C/X/V e appunti di Windows (v1.29)

- **Tasti** (`FM.keys`): Ctrl+C come Ctrl+O (`clipboardPut(false)`), Ctrl+X come Ctrl+I (`clipboardPut(true)`), Ctrl+V come Ctrl+P (`paste`). Nell'albero, come gli altri tasti dei file, l'avviso dell'albero; nel riquadro delle operazioni nulla.
- **`osClipboard`** (`clipboard.go`): `setFiles(percorsi, taglio)`, `files()` (nessun file: `nil` senza errore; errore = appunti non leggibili), `seq()`, `clear(seq)`. `sysClip` = `newSysClipboard()`: `winClipboard` su Windows (`sys_windows.go`), `nil` altrove (`sys_other.go`); i test mettono `memClipboard`.
- **Formato**: `encodeDropFiles` scrive DROPFILES (20 byte: `pFiles` = 20, `fWide` = 1) e i percorsi UTF-16 chiusi da zero, più uno zero finale; `decodeDropFiles` legge anche gli elenchi ANSI e scarta i dati non validi. `Preferred DropEffect` (formato registrato): 5 (copia + collegamento, come Esplora) o 2 (spostamento); in lettura è un taglio se c'è lo spostamento e non la copia. Nessun testo.
- **Win32** (`winClipboard`): `OpenClipboard(NULL)` con 20 tentativi a 10 ms (un altro programma può tenerli aperti); in scrittura `EmptyClipboard` e un blocco `GlobalAlloc(GMEM_MOVEABLE)` per formato, che passa agli appunti (liberato solo se `SetClipboardData` fallisce); in lettura `GetClipboardData`, `GlobalSize` (massimo 64 MB) e copia con `RtlMoveMemory`. `clear(s)` svuota solo se `GetClipboardSequenceNumber` vale ancora `s` (controllato prima e dopo l'apertura).
- **`clipboardPut`**: copia interna `FM.clip` come prima e `sysClip.setFiles`; se riesce `clip.inSys` e `clip.seq` = numero di sequenza, e l'avviso aggiunge ` (or in Explorer)`: `<descr> copied — Ctrl+V pastes them into the folder of the active panel (or in Explorer)` / `<descr> cut — Ctrl+V moves them to the folder of the active panel (or in Explorer)`.
- **`clipboardSource`** (cosa incolla Ctrl+V): i file degli appunti di Windows, se ce ne sono; altrimenti la copia interna, tranne quando era negli appunti di Windows e il numero di sequenza è cambiato (dopo è stato copiato altro: copia interna tolta, nulla da incollare, come in Esplora). Appunti non leggibili o scrittura fallita → copia interna.
- **`paste`**: nulla → `Nothing to paste: copy with Ctrl+C or cut with Ctrl+X first`; elementi spariti tolti; dopo un taglio (o se non resta nulla) copia interna tolta, e se il taglio veniva dagli appunti di Windows `clear` con il numero letto prima (come fa Esplora dopo uno spostamento); poi `transfer` come prima (coda, domande).
- **Incolla del terminale**: `EnablePaste(true)` e radice `pasteRoot` (incorpora `*tview.Pages`): sulla pagina `main` un incolla chiama `keys` con Ctrl+V (il testo, per esempio il percorso che Windows Terminal ricava dal file negli appunti, viene ignorato); con una finestra aperta passa al `PasteHandler` delle pagine (il campo con il focus inserisce il testo).
- **Ctrl+C con una finestra aperta**: `keys` restituisce `tcell.NewEventKey` con gli stessi valori, così tview non chiude il programma e la finestra riceve il tasto.
- **Testo nei campi delle finestre** (v1.30, `fieldClipboardKey`): con il focus su un `tview.InputField`, Ctrl+C/X/V (nelle due codifiche) collegano il `TextArea` interno del campo agli appunti con `SetClipboard(fm.copyText, fm.pasteText)` e diventano i tasti che tview si aspetta: Ctrl+C → `KeyCtrlQ` (copia di tview: la selezione resta nel testo, il cursore all'inizio della selezione), Ctrl+X → `KeyCtrlX`, Ctrl+V → `KeyCtrlV` (in Windows Terminal arrivano come lettera con `ModCtrl`, che tview non riconosce). Il `TextArea` è un campo non esportato di tview v0.42: `fieldTextArea` lo legge con `reflect` + `unsafe` (nil se cambia; un test lo controlla). `copyText` → `setText` (`CF_UNICODETEXT`), `pasteText` → `text`, solo la prima riga; senza appunti di Windows `FM.textClip`.
- Barra dei tasti: `Ctrl+C Copy · Ctrl+X Cut · Ctrl+V Paste` (nella barra `C+c C+x C+v`) al posto di Ctrl+O/I/P; riepilogo Ctrl+F2: `Ctrl+C / Ctrl+O`, `Ctrl+X / Ctrl+I`, `Ctrl+V / Ctrl+P`.

---

## 7. Architettura del codice

```
gofm/
├── main.go          UI: FM, tasti, finestre, runTask/progress, azioni, confronto, expandPath
├── panel.go         Panel: luoghi, caricamento, rendering adattivo, totale sul bordo, navigazione, marcatura, cursore dopo rilettura
├── theme.go         tre schemi di colori, applyScheme, famiglie per estensione (colore + tipo di icona)
├── icons.go         icone: tipi, glifi Nerd Font, simboli semplici, colore dell'icona
├── help.go          riepilogo di tutti i tasti (Ctrl+F2)
├── keybar.go        barra dei tasti: voci per priorità, adattamento alla larghezza, clic del mouse (v1.12)
├── editor.go        editor esterno (F4): GOFM_EDITOR, editor di gofm.ini, avvio staccato (v1.12)
├── config.go        file accanto all'eseguibile, scrivibilità, gofm.ini: lettura, creazione, valori (v1.13)
├── scan.go          preparazione di copia/spostamento in un solo percorso (v1.17); cartelle lette in parallelo con fanout (v1.25)
├── bench_test.go    benchmark: ordinamento, render, fotogramma, preparazione della copia (v1.17)
├── title.go         clic sul percorso nel bordo superiore dei pannelli (v1.27)
├── split.go         separatore mobile tra i pannelli (v1.27)
├── vtable.go        tabella virtuale dei pannelli: celle costruite solo per le righe disegnate (v1.24)
├── history.go       storico delle cartelle per pannello, Alt+←/→, luoghi spariti (v1.23)
├── queue.go         coda di copia/spostamento/incolla, riquadro delle operazioni (F8), uscita con conferma (v1.19)
├── clipboard.go     appunti (Ctrl+C/X/V e Ctrl+O/I/P; v1.16, appunti di Windows dalla v1.29: osClipboard, formato CF_HDROP, pasteRoot) e clic destro (v1.16)
├── scrollbar.go     barra di scorrimento (disegno, clic e trascinamento) e selezione con Shift+movimento (v1.15)
├── tree.go          vista ad albero (Ctrl+T): nodi, apertura, pannello destro che segue con ritardo, tasti (v1.14)
├── prefix.go        prefisso ai nomi (Ctrl+K): anteprima, rinomina, nomi saltati (v1.14); afterRename comune a Ctrl+R
├── capitalize.go    iniziali maiuscole (Ctrl+R): titleWords, capitalizedName, renameEach, anteprima (v1.18)
├── drives.go        tipi di unità, etichette, isNetworkLocation (v1.12)
├── statusbar.go     barra di stato a colonne fisse
├── watch.go         aggiornamento automatico (fsnotify), raggruppamento degli eventi
├── flat.go          vista piatta: visita ricorsiva, attivazione, rilettura in background, nomi doppi
├── state.go         memoria delle cartelle (state.json accanto all'eseguibile): salvataggio atomico e ripristino con timeout
├── ops.go           opCtx (annullamento/contatori/errori), percorsi, zip, ricerca
├── copy.go          motore di copia/spostamento: visitatore, 4 lavoratori, un file grande alla volta
├── archive.go       lettura ZIP/7z, estrazione (intera/selettiva) sicura, albero virtuale, anteprima voci; totali e indice dei nomi una volta per archivio (v1.26)
├── preview.go       intestazione, rilevamento testo/binario, dump esadecimale, statistiche cartelle
├── unc.go           regole di percorso Windows/UNC in pura logica di stringhe, driveLetter, shareEntry
├── sys_windows.go   unità, attributi, data di creazione, ShellExecute, Cestino, codepage OEM, NetShareEnum, CopyFileEx
├── sys_other.go     equivalenti per Linux/macOS (sviluppo e test)
├── ops_test.go      test operazioni su file, zip, 7z, ricerca, decodifica
├── new_test.go      test UNC, padre, tasti, troncamento, date, avanzamento, archivi
├── copy_test.go     test del motore di copia: parallelismo, file grandi, annullamento, spostamento parziale
├── v16_test.go      test: cursore dopo rilettura, barra di stato, colori, ritmo dell'aggiornamento
├── v17_test.go      test: vista piatta, nomi doppi, stato, ripristino, spazio libero
├── v19_test.go      test: icone (larghezza, insiemi, tipi, colori, contrasto, layout della riga, memoria)
├── v110_test.go     test: confronto nome/dimensione/data, cartelle con sottocartelle, riepilogo dei tasti, focus alla chiusura delle finestre
├── v111_test.go     test: compilatore fissato uguale in go.mod e nei workflow, risorse Windows (manifest, versione, icone)
├── v120_test.go     test: ordinamento per indici uguale al precedente, escapeName uguale a tview.Escape (v1.20)
├── v121_test.go     test: albero con cartelle nascoste sul percorso, ramo riletto, cartella mancante (v1.21)
├── v121_windows_test.go test (solo Windows): albero da un percorso con nomi corti 8.3 (v1.21)
├── v112_test.go     test: schemi leggibili, unità, ordinamento, tasti nuovi e tolti, barra e clic, editor, conflitti, cancellazione definitiva
├── v117_test.go     test: scan (conflitti, dimensioni, albero), copia e spostamento con l'albero, rinomina non letta, stesso ordinamento di prima, cache delle voci, totali, misura delle cartelle limitata, barra abbreviata
├── v118_test.go     test: firstRow e cursore (entrata, risalita, cartella vuota, vista piatta, albero), doppio clic, iniziali maiuscole (casi, renameEach con stesso file, finestra), nomi doppi (resolveDuplicates, testo, F5 reale in vista piatta), Ctrl+U, pausa (motore, lettore, testo, pulsante nella finestra reale), tasti nuovi
├── v129_test.go     test: formato CF_HDROP, Ctrl+C/X/V con appunti finti, file copiati e tagliati in Esplora, riserve, incolla del terminale, Ctrl+C in una finestra, barra, appunti reali (su richiesta)
├── v116_test.go     test con l'applicazione in esecuzione su schermo simulato: Ctrl+W/Alt+Q/F10, appunti (copia, taglio, incolla su sé stessi, elementi spariti, vista ad albero), Shift+Canc, ultimo prefisso, clic destro
├── v115_test.go     test: cursore della barra, barra su pannello e albero, clic e trascinamento, Shift+movimento, copia su sé stessi
├── v114_test.go     test: albero (radice, apertura/chiusura, nascosti, tasti rifiutati, Tab, F5/F6/F12, albero che segue il pannello, uscita, ritardo di 150 ms, rifiuti), prefisso (anteprima, rinomina con nomi saltati e vista piatta, finestra e caratteri non digitabili)
├── v113_test.go     test: gofm.ini (sintassi, file creato, avvio, Alt+R), file accanto all'eseguibile, cartella di sola lettura, pulsanti predefiniti di Canc, cartelle omonime, dimensioni dell'icona
├── scripts/build-release.sh  pacchetto scaricabile (risorse Windows, zip, SHA-256, note di rilascio dal CHANGELOG)
├── scripts/make-small-icons.py  icone a 32 e 48 px disegnate a pixel (v1.13)
├── winres/          winres.json, icon.png, icon48.png, icon32.png, icon16.png (metadati Windows, go-winres)
├── windows-terminal/ profilo di Windows Terminal (fragment JSON) e install-gofm.ps1
├── testdata/        single.7z, multi.7z, secret.7z (fixture)
└── third_party/go4  go4.org/syncutil e readerutil (solo libreria standard, Apache 2.0)
```

```mermaid
flowchart TB
    UI["main.go — FM: tasti, dialoghi, runTask"] --> P["panel.go — Panel (×2)"]
    UI --> OPS["ops.go — copia / sposta / zip / ricerca"]
    UI --> AR["archive.go — ZIP + 7z"]
    P --> AR
    P --> UNC["unc.go — regole percorsi"]
    UI --> PV["preview.go"]
    OPS --> SYS["sys_windows.go / sys_other.go"]
    P --> SYS
    AR --> PV
```

### 7.1 Tipi principali

| Tipo | Ruolo | Campi chiave |
|---|---|---|
| `FM` | applicazione | `app`, `pages`, `left`, `right`, `active`, `status`, pila `modals` + `focus`, `lastDir map[byte]string`, `notice` (avviso in barra di stato), `basicIcons` (Alt+I), `qs`, `qsTime`, `qsMiss`, `watch *watcher`, `saved` (ultimo stato scritto), `restoring`; `status` è uno `statusBar` |
| `statusBar` | barra di stato | `*tview.Box` con `Draw` che legge lo stato corrente: nessun testo memorizzato |
| `watcher` | aggiornamento automatico | `fsnotify.Watcher`, `watched` (cartelle osservate), `dirty` + timer, `cost` (durata dell'ultima lettura) |
| `Panel` | un pannello | `table *panelView`, `dir`, `arch *archView`, `entries`, `marked map[string]bool`, `filter`, `showHidden`, `sortMode`, `width`, `sizes map[string]*dirSize`, `sizesLoc` (luogo a cui si riferiscono le misure), `lastLoad` (durata dell'ultima lettura), `flat`, `flatEntries`, `flatTrunc`, `flatRescan *opCtx`, `diskText`, `diskKey`, `diskAt`, `diskBusy` |
| `savedState` | stato salvato | `Version`, `Left`, `Right`, `Active`, `DriveDirs`, `BasicIcons` |
| `dirSize` | totale ricorsivo di una cartella marcata | `files, size int64`, `done bool`, `o *opCtx` (per annullare) |
| `panelView` | `*tview.Table` con `Draw` che ridisegna al cambio di larghezza | `p *Panel` |
| `panelContent` | contenuto della tabella di un pannello (v1.24): celle costruite a richiesta | `p *Panel`, `nameW`, `basic`, `measureAll`, `now`, `rows` (cache delle righe costruite) |
| `entry` | una riga | `name, isDir, isLink, isUp, isDrive, isShare, inArchive, hidden, size, mod, attrs, remark` |
| `archView` | stato "dentro l'archivio" | `path, entries []archEntry, closer, inner` |
| `archEntry` | voce di archivio | `name, isDir, isLink, size, mod, mode, open()` |
| `opCtx` | operazione lunga | `cancel atomic.Bool`, `errs` + `errMu`, `total/bytes/files atomic.Int64`, `cur/phase atomic.Value` |
| `copier` | motore di copia | coda `jobs`, `wg`, gettone `big`, `failed map[int]bool` (per elemento), `dirs` (date da applicare) |
| `copyPair` | elemento di primo livello | `from`, `to`, `size` |
| `rateMeter` | velocità su finestra mobile | `samples []rateSample` |
| `shareEntry` | share di rete | `name, remark, special` |

### 7.2 Concorrenza

- La UI gira nel loop di tview. Il lavoro lungo gira in una goroutine e comunica solo tramite i contatori atomici di `opCtx`.
- Il ticker usa `QueueUpdateDraw`; il completamento chiude il riquadro con `QueueUpdateDraw`.
- `errs` viene scritto dalle goroutine di lavoro sotto `errMu` (i lavoratori della copia sono concorrenti) e letto solo dopo la loro fine.
- La funzione di copia del singolo file è una variabile (`copyOneFile`) che i test sostituiscono per misurare il parallelismo.
- **Bug di focus da evitare**: dopo il `DoneFunc` di un `InputField`, `tview.Form` sposta il focus sul pulsante successivo. Se in quel momento si chiude la finestra e se ne apre un'altra, il focus finisce su un form chiuso. Soluzione: con Invio, l'azione viene rimandata con `go app.QueueUpdateDraw(accept)` e una guardia `closed` impedisce la doppia esecuzione.

---

## 8. Dettagli specifici di Windows

### 8.1 API usate

| Funzione | DLL / pacchetto | Uso |
|---|---|---|
| `GetLogicalDrives` | `x/sys/windows` | elenco unità `A:\`…`Z:\` |
| `Win32FileAttributeData` | `syscall` (da `FileInfo.Sys()`) | attributi R/H/S/A, data di creazione |
| `ShellExecute(…, "open", …, SW_SHOWNORMAL)` | `x/sys/windows` | apertura con il programma associato |
| `SHFileOperationW` | `shell32.dll` | Cestino |
| `CopyFileExW` + callback (`syscall.NewCallback`) | `kernel32.dll` | copia di ogni file (§8.4) |
| `GetOEMCP` | `kernel32.dll` | codepage OEM per i nomi ZIP legacy |
| `NetShareEnum` + `NetApiBufferFree` | `netapi32.dll` / `x/sys/windows` | elenco share |
| `GetDriveType` | `x/sys/windows` | tipo di unità: rete, rimovibile, CD/DVD, fissa (v1.12) |
| `CreateFile` (accesso 0) + `DeviceIoControl(IOCTL_STORAGE_QUERY_PROPERTY)` | `x/sys/windows` | tipo di bus dei dischi fissi: USB/1394/SD/MMC = rimovibile (v1.12) |
| `CreateProcess` con `DETACHED_PROCESS` | `os/exec` + `syscall.SysProcAttr` | editor esterno di F4 (v1.12) |
| `OpenClipboard`, `EmptyClipboard`, `SetClipboardData`, `GetClipboardData`, `IsClipboardFormatAvailable`, `GetClipboardSequenceNumber`, `RegisterClipboardFormatW("Preferred DropEffect")` | `user32.dll` | appunti di Windows per i file (v1.29, §6.49) |
| `GlobalAlloc`, `GlobalLock`, `GlobalUnlock`, `GlobalSize`, `GlobalFree`, `RtlMoveMemory` | `kernel32.dll` | blocchi di memoria degli appunti (copiati con `RtlMoveMemory`, senza convertire indirizzi in puntatori Go) |

### 8.2 Cestino

`SHFILEOPSTRUCTW` (layout a 64 bit; su 386 la struttura è *packed* e il programma rifiuta con `Recycle Bin supported on 64-bit Windows only`):

```go
type shFileOpStruct struct {
    hwnd                  uintptr
    wFunc                 uint32   // FO_DELETE = 3
    pFrom                 *uint16  // percorsi assoluti UTF-16, ciascuno terminato da 0, lista terminata da un altro 0
    pTo                   *uint16
    fFlags                uint16   // ALLOWUNDO 0x40 | NOCONFIRMATION 0x10 | SILENT 0x4 | NOERRORUI 0x400 | WANTNUKEWARNING 0x4000
    fAnyOperationsAborted int32
    hNameMappings         uintptr
    lpszProgressTitle     *uint16
}
```

Un valore di ritorno diverso da 0 produce `SHFileOperation returned code 0x%X`; con `fAnyOperationsAborted` impostato: `operation aborted (some items may not have been recycled)`.

### 8.3 Share

`SHARE_INFO_1` a 64 bit: `{netname *uint16; typ uint32; remark *uint16}`. Chiamata con `MAX_PREFERRED_LENGTH = 0xFFFFFFFF`; accettati i codici 0 e `ERROR_MORE_DATA`; filtro `typ & 0xFF == 0` (disco); `typ & 0x80000000` = speciale. In caso di errore: `cannot list shares of \\server: <errore Windows>`.

### 8.4 Copia dei file con CopyFileExW

```go
CopyFileExW(longPath(src), longPath(dst), copyCallback, id, NULL /* pbCancel */, flags)
// flags: COPY_FILE_NO_BUFFERING (0x1000) se il file è >= 256 MB, altrimenti 0
```

- **Percorsi lunghi**: `longPath` rende il percorso assoluto e aggiunge `\\?\` (o `\\?\UNC\server\share\…` per le share), così si superano i 260 caratteri.
- **Callback di avanzamento** (`LPPROGRESS_ROUTINE`): creato **una volta sola** con `syscall.NewCallback`, perché i callback sono una risorsa limitata. Tutti i parametri sono larghi un registro a 64 bit (`LARGE_INTEGER` passato per valore). Il parametro `lpData` è un identificativo che porta allo stato della singola copia in una `sync.Map`; serve perché 4 copie possono essere in corso insieme. A ogni chiamata aggiunge a `bytes` la differenza di `TotalBytesTransferred` e restituisce `PROGRESS_CANCEL` (1) se l'operazione è annullata, altrimenti `PROGRESS_CONTINUE` (0).
- **Esito**: valore 0 = errore. `ERROR_REQUEST_ABORTED` (1235), o l'annullamento, diventa "annullato" (non è un errore); qualunque altro codice viene riportato. A copia riuscita i byte mancanti vengono completati, nel caso l'ultimo callback non sia arrivato.
- **Sovrascrittura**: `CopyFileEx` sostituisce la destinazione (non si passa `COPY_FILE_FAIL_IF_EXISTS`): la scelta *Overwrite/Skip* è già stata fatta prima. Una destinazione **in sola lettura** non viene sostituita: errore di accesso negato.
- **Cosa copia**: contenuto, flussi alternativi (ADS), attributi e date, come Esplora risorse. Non copia i permessi NTFS (ACL): la destinazione eredita quelli della cartella, come in una normale copia da Esplora.
- **Delega della copia**: con origine e destinazione sullo stesso server SMB, o su uno storage con ODX, Windows può eseguire la copia sul server senza far passare i dati dal PC. Dipende da server, protocollo e configurazione; gofm non lo forza né lo rileva. **Tra due server diversi** i dati passano comunque dal PC.

---

## 9. Dipendenze e compilazione

### 9.1 Moduli

| Modulo | Versione | Uso |
|---|---|---|
| `github.com/rivo/tview` | v0.42.0 | widget TUI |
| `github.com/gdamore/tcell/v2` | v2.13.10 | terminale, tasti, mouse |
| `github.com/rivo/uniseg` | v0.4.7 (indiretta) | larghezza dei caratteri |
| `github.com/bodgit/sevenzip` | v1.6.0 | lettura 7z |
| `golang.org/x/sys` | v0.38.0 | API Windows |
| `golang.org/x/text` | v0.31.0 | codepage (CP850, Windows-1252), UTF-16 |
| `github.com/fsnotify/fsnotify` | v1.8.0 | notifiche di modifica delle cartelle (aggiornamento automatico) |
| `github.com/tc-hib/go-winres` | v0.3.3 (`tool`, solo per la build) | risorse Windows: versione, manifest, icona; dipendenze solo dello strumento: `tc-hib/winres`, `urfave/cli/v2`, `golang.org/x/image`, `nfnt/resize`… |

**Compilatore**: `go 1.24.0` in `go.mod` è la versione minima del linguaggio; `toolchain go1.27.3` è il compilatore delle release. Con `GOTOOLCHAIN=auto` (predefinito) un `go` più vecchio scarica da solo la 1.27.3; i workflow usano `GOTOOLCHAIN=local` con Go 1.27.3 installato da `setup-go`.

### 9.2 Moduli e `go.sum`

Il `go.mod` pubblicato è quello standard: nessuna redirezione, tranne `replace go4.org => ./third_party/go4`. Quella cartella contiene solo `syncutil` e `readerutil`, i due pacchetti di go4.org usati da sevenzip, copiati senza modifiche: così si evita l'intero grafo di dipendenze di go4.org (`cloud.google.com/go`…). Provenienza e licenza sono in `third_party/go4/README.md`.

**Come è stato prodotto `go.sum`.** L'ambiente di sviluppo non raggiungeva `golang.org`, `gopkg.in` né il database dei checksum (`sum.golang.org`). Per questo i moduli `golang.org/x/*`, `gopkg.in/yaml.v3` e `gopkg.in/check.v1` sono stati ricostruiti dai loro mirror GitHub, con `git archive` della stessa revisione e `golang.org/x/mod/zip.CreateFromDir`, in un proxy locale (`GOPROXY=file://…`). Poi `go mod tidy` ha calcolato i checksum. Il metodo è stato **verificato**: ricostruendo allo stesso modo tre moduli GitHub (tview, fsnotify, sevenzip) si ottengono esattamente i checksum che Go calcola scaricandoli direttamente, sia `h1:` sia `/go.mod`. Al primo `go build` su una macchina normale Go confronta comunque `go.sum` con `sum.golang.org`, e il comando `go mod verify` della CI lo controlla.

Per lo sviluppo in quella sandbox restano in uso le vecchie `replace` verso i mirror; non fanno parte del repository. Dalla v1.11 la sandbox usa invece un proxy locale (`GOPROXY=file://…,direct`) con i moduli `golang.org/x/*` e `gopkg.in/*` ricostruiti dai mirror GitHub, senza toccare `go.mod`; nella v1.11 vi sono stati aggiunti `golang.org/x/image` v0.15.0 e `golang.org/x/text` v0.14.0 per go-winres. I checksum di `go.sum` sono verificati da GitHub contro `sum.golang.org` al primo download: un errore farebbe fallire la CI, non passerebbe in silenzio.

### 9.3 Comandi

```bash
go vet ./...
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o gofm.exe .   # senza metadati Windows
bash scripts/build-release.sh                                                  # pacchetto completo, con metadati
```

Le risorse Windows si generano con `go tool go-winres make --arch amd64 --product-version <v> --file-version <v>` (crea `rsrc_windows_amd64.syso`; fino alla v1.18 anche `rsrc_windows_arm64.syso` con `--arch amd64,arm64`, che `go build` incorpora automaticamente per `GOOS=windows`). La generazione è deterministica: due build consecutive producono gli stessi byte (verificato).

Il programma compila e funziona anche su Linux/macOS, ma senza unità, share e attributi; questo serve solo per lo sviluppo.

### 9.4 Repository open source

Struttura pronta per GitHub (zip `gofm-repo`):

```
LICENSE                     MIT, Copyright (c) 2026 rives
README.md                   uso (inglese), con schermata
CHANGELOG.md                versioni 1.0 → 1.10 (la sezione di ogni versione è anche il testo della Release)
THIRD_PARTY_NOTICES.md      dipendenze incluse nell'eseguibile, licenze e testi completi
.gitignore                  eseguibili, file di editor, gofm.ini e state.json di una compilazione locale
.github/workflows/ci.yml    CI a ogni push su un ramo e pull request: go mod verify, vet e test su Windows e Linux (race detector su Linux), pacchetto come artifact
.github/workflows/release.yml  Release al push di un tag v<versione>: verifiche, pacchetto, pubblicazione
scripts/build-release.sh    pacchetto scaricabile, usato in locale, dalla CI e dalla Release
winres/                     winres.json (versione, manifest), icon.png (256 px), icon48.png, icon32.png (v1.13), icon16.png
scripts/make-small-icons.py  disegna a pixel icon32.png e icon48.png (Pillow)
docs/                       questa documentazione, la schermata e contesto-chat.md (contesto per proseguire in un'altra chat, v1.15)
windows-terminal/           profilo e script di installazione
third_party/go4/            sottoinsieme di go4.org (Apache 2.0) con README di provenienza
testdata/                   archivi 7z per i test
*.go, go.mod, go.sum
```

- **Licenze delle dipendenze** (tutte compatibili con MIT): MIT (tview, uniseg, go-colorful, brotli), BSD-3-Clause (x/sys, x/text, x/term, sevenzip e collegati, fsnotify, lz4, xz, klauspost/compress con parti Apache/MIT), Apache-2.0 (tcell, gdamore/encoding, go4.org), MPL-2.0 (hashicorp errwrap, go-multierror, golang-lru, usati senza modifiche). Chi distribuisce l'eseguibile deve includere `LICENSE` e `THIRD_PARTY_NOTICES.md`, come fa l'artifact della CI.
- **Test su Windows nella CI**: tre test dipendono da Linux e su Windows vengono saltati: cestino freedesktop, socket Unix come elemento non copiabile, collegamenti simbolici che richiedono privilegi.
- **Repository pubblico**: <https://github.com/rives1/goFm_src> (ramo `main`).
- **Percorso del modulo**: `gofm`. Per permettere `go install github.com/<utente>/gofm@latest` va cambiato in `github.com/<utente>/gofm` nella prima riga di `go.mod`; nessun import interno va modificato, perché il programma è un solo pacchetto.

### 9.5 Pubblicazione di una versione (Release con pacchetto scaricabile)

**Pacchetto** (`scripts/build-release.sh [tag]`, bash: Linux, macOS, Git Bash):
- legge la versione da `const version` in `main.go`; con un tag come argomento si ferma se il tag non è `v<versione>`; si ferma anche se `CHANGELOG.md` non ha la sezione `## <versione> ` o se `go env GOVERSION` non è il `toolchain` di `go.mod` (v1.11);
- genera le risorse Windows con go-winres (versione = quella di `main.go`) e le cancella alla fine;
- compila `gofm.exe` (x64) con `-trimpath -ldflags="-s -w"` (fino alla v1.18 anche `gofm-arm64.exe`);
- crea `dist/gofm-<versione>-windows.zip` con la cartella `gofm-<versione>/` che contiene l'eseguibile, `README.md`, `CHANGELOG.md`, `LICENSE`, `THIRD_PARTY_NOTICES.md` e `windows-terminal/` (lo script di installazione trova l'eseguibile un livello sopra);
- crea `dist/gofm-<versione>-windows.zip.sha256` e `dist/release-notes.md` (la sezione del CHANGELOG più le istruzioni di download, il font, Alt+I e, dalla v1.11, compilatore, commit e SHA-256 dell'eseguibile).

**Workflow** `.github/workflows/release.yml`, al push di un tag `v*`: checkout, Go `GO_VERSION` (1.27.3, `GOTOOLCHAIN=local`), `go mod verify`, `go vet` (anche con `GOOS=windows`), test, `bash scripts/build-release.sh "$GITHUB_REF_NAME"`, poi `gh release create <tag> <zip> <sha256> --title "gofm <versione>" --notes-file dist/release-notes.md --verify-tag` con il token del workflow (`permissions: contents: write`). La CI (`ci.yml`) gira sui rami, non sui tag, per non compilare due volte. Gli script sono lanciati con `bash` perché il repository nasce su Windows (`core.filemode=false`) e il permesso di esecuzione non verrebbe registrato.

**Procedura** a ogni versione (regola di §0):
1. aggiornare versione, CHANGELOG, README, documentazione e specifiche compatte;
2. copiare **tutti** i file nella copia locale del repository (`goFm_src`), comprese le cartelle nascoste `.github/` e il file `.gitignore`, e controllare con `git status` che nulla resti fuori;
3. `git add -A`, commit `versione <x>`, tag **annotato** `git tag -a v<x> -m "gofm <x>"`;
4. `git push --follow-tags` (spinge solo i tag annotati);
5. su GitHub, scheda *Actions*: il workflow *Release* deve finire in verde; lo zip compare in *Releases*.

**Verifica della 1.10 (riproducibilità)**: dopo la segnalazione di Defender sono stati scaricati dalla Release gli eseguibili della 1.10 (SHA-256 `b2b5eafa…4398f` x64, `1e77b1e9…9063` ARM64); le informazioni di build incorporate indicano Go 1.24.0, commit `febe430`, `vcs.modified=false`. Ricompilando quel commit, clonato da GitHub, con Go 1.24.0 ufficiale e le dipendenze verificate da `go mod verify`, si ottengono **gli stessi byte** per entrambi: gli eseguibili pubblicati contengono solo il codice del repository.

**Segnalazione dei falsi positivi**: a Microsoft su <https://www.microsoft.com/en-us/wdsi/filesubmission> (tipo *Incorrectly detected*), allegando lo zip della Release e indicando nome della rilevazione, link al repository, SHA-256 e la riproducibilità della build. Il testo pronto è in `microsoft-false-positive-submission.md` accanto alle specifiche compatte.

Nota storica: il commit "versione 1.9" del repository non conteneva gli aggiornamenti della 1.9 a documentazione, profilo e script, né `.github/` e `.gitignore` (mai aggiunti a git, quindi la CI non era mai partita); la v1.10 li include. Per la 1.9 non esiste una Release.

---

## 10. Test

Eseguiti su Linux; su Windows è stata verificata solo la compilazione (`go vet` e `go test -c` con `GOOS=windows`).

Dalla v1.20 la suite gira anche su **Windows 11** (Go 1.27.3); dalla v1.21 passa anche nella CI di GitHub. Nella v1.20 `TestTreeView`, `TestPasteInTree`, `TestShiftDelete` e (in un clone nuovo) `TestPinnedToolchain` fallivano su Windows, e su Linux `go test -race` trovava una data race in `TestFlatDuplicatesCopy`: la CI era rossa dalla v1.15. Corretti nella v1.21 (commit separato prima della versione; cause e rimedi in §11, "CI"); tutta la suite passa su Windows 11 e, con `-race`, su Linux (Ubuntu 24.04 in WSL).

| Area | Test |
|---|---|
| Copia/sposta | copia di un albero; fusione con spostamento (origine rimossa solo se completa); rinomina; conteggio di byte e file |
| Motore di copia | 12 file marcati singolarmente copiati **4 alla volta** (tempo < 150 ms contro 240 ms in sequenza); con 3 file > 64 MB (file sparsi) e 6 piccoli **mai più di un grande** insieme e piccoli in parallelo; annullamento che ferma la coda senza segnalare errori; spostamento di due cartelle in fusione, una con un file non copiabile (socket Unix) → **la sua origine resta**, l'altra viene spostata; 30 file reali con contenuto verificato. Tutti eseguiti con il rilevatore di race (`go test -race`) |
| ZIP | andata e ritorno con nomi accentati; *Skip existing* contro *Overwrite*; archivio che non include sé stesso; **Zip Slip** bloccato |
| 7z | estrazione *solid* LZMA2 con nomi accentati e un file da 244 KB; radice unica contro radici multiple; anteprima; archivio cifrato → errore "password" |
| Archivi | albero virtuale (radice e sottocartella) su 7z e ZIP; estrazione selettiva (`progetto/sub` + `solo.txt`) con avanzamento uguale al totale |
| Ricerca | per nome con caratteri jolly, con e senza nascosti, per contenuto; ago a cavallo di due blocchi |
| Testo | UTF-16 con BOM, Windows-1252, rilevamento dei binari |
| Percorsi | `isWithin`, `matchName`, `uncParts`, `normalizeUNC`, `windowsParent` (8 casi), `driveLetter` |
| Tasti | Ctrl+lettera nelle due codifiche, Ctrl+H/I/M, Backspace/Tab/Invio non scambiati, AltGr escluso, Alt+lettera |
| Selezione | `treeStats` (file regolari e byte, ricorsivo), `plural` |
| Confronto | `onlyOnOneSide`: cartelle e `..` ignorate, maiuscole indifferenti e distinte, cartella identica senza differenze |
| v1.30 | `TestFieldClipboard` (Go to: "alpha beta", Shift+← ×4, Ctrl+C come lettera con Ctrl → appunti "beta", campo intatto; End, Shift+← ×4, Ctrl+X come `KeyCtrlX` → "alpha "; testo su due righe negli appunti, Ctrl+V → "alpha gamma"; senza appunti di sistema copia e incolla con `textClip`; `fieldTextArea` non nil); `TestWindowsClipboardReal` anche con il testo (accenti e `✓`, nessun file dopo un testo), superato su Windows 11 |
| v1.29 | `TestDropFilesFormat` (CF_HDROP: andata e ritorno con spazi, UNC, accenti e `✓`; elenco ANSI; dati non validi → nulla); `TestCtrlCXV` (appunti finti: vuoti → avviso, Ctrl+C mette il file negli appunti con avviso che cita Explorer, Ctrl+V copia, Ctrl+X + Ctrl+V sposta e svuota appunti e copia interna); `TestPasteFromExplorer` (file copiato "in Esplora" incollato con Ctrl+P, cartella tagliata incollata con Ctrl+V: spostata, appunti svuotati); `TestClipboardFallbacks` (altro copiato dopo → niente da incollare; scrittura rifiutata, lettura rifiutata, nessun appunti di sistema → copia interna, senza "Explorer" nell'avviso); `TestTerminalPaste` (incolla sul pannello = Ctrl+V qualunque testo; in Go to il testo va nel campo); `TestCtrlCInDialog` (Ctrl+C nelle due codifiche con una finestra aperta: programma e finestra restano); `TestClipboardKeysShown` (barra con Ctrl+C/X/V e senza Ctrl+O/P; Ctrl+O/I/C/X mettono copia o taglio); `TestWindowsClipboardReal` (solo con `GOFM_TEST_CLIPBOARD=1`: appunti reali, copia e taglio letti uguali, `clear` con un altro numero di sequenza non svuota). `TestMain` mette appunti finti: la suite non tocca mai gli appunti dell'utente. Prova su Windows 11: `TestWindowsClipboardReal` superato; scambio con il formato di .NET (`Clipboard.GetFileDropList` / `SetFileDropList` + `Preferred DropEffect`, lo stesso di Esplora) nei due sensi: gofm → file ed effetto 5 (copia) o 2 (taglio); .NET → gofm legge i file e copia/taglio |
| v1.28 | `TestRunNowSuspendsAndResumes` (tre copie reali rallentate da 12 file: Run now della terza durante la prima → ordine `three,one,two`, prima sospesa, riga `suspended at`, avviso; nessun file della prima iniziato mentre gira la terza, la prima riprende dopo, la seconda per ultima; tutte complete); `TestQueueMoveUpDown` (quattro operazioni ferme: Shift+↑, Up, Up in cima con avviso, Shift+↓ in fondo con avviso, Down; scelta che segue l'operazione; pulsanti nell'ordine giusto); `TestRunNowWhileAsking` (rifiutato con avviso); `TestSuspendedRemoveAndQuit` (Remove di una sospesa la annulla e la toglie, file non completati; Quit con una sospesa annulla tutto ed esce). Ripetuti 10 volte con il race detector insieme ai test della coda della 1.19. Prova sullo schermo simulato: riquadro con la copia portata in cima, `2. … — suspended at 33%`, `3. … — queued`, i sei pulsanti |
| v1.27 | `TestDiskParts` (Unix: `/`, `/home`, …, con le rune di ogni parte e il nome per il cursore; Windows: unità, `C:\`, UNC con `\\srv` per l'elenco share); `TestTitleClick` (cartella corrente e parentesi: nulla; clic su una cartella sopra: pannello lì con il cursore sulla cartella successiva; pannello destro non attivo; percorso tagliato: `…` apre Go to con la cartella, le cartelle visibili funzionano); `TestTitleClickArchive` (cartella interna, radice dell'archivio, cartella che lo contiene, con i cursori giusti); `TestSplitDrag` (50/50, trascinamento a 40 colonne, finestra raddoppiata → 80, minimo di 34 colonne a sinistra e a destra, Ctrl+U conserva la larghezza, doppio clic → 60); `TestSplitHandleAndScrollbar` (maniglia sui due bordi senza barra di scorrimento; con la barra solo il bordo del pannello destro). Prova dal vivo in tmux con sequenze del mouse SGR: clic su `alfa` del percorso, clic su `…` (Go to con il percorso), trascinamento del separatore e doppio clic; vista la troncatura delle colonne sotto 34 colonne e corretto il minimo. Race detector superato |
| v1.26 | `TestArchFolderTotals` (3 000 voci casuali con `\`, `/` iniziale, cartelle esplicite e doppioni: ogni cartella, e una mancante, uguale alla scansione per prefisso); `TestArchFind` (uguale a `findArchEntry`, primo dei doppioni, nomi mancanti e vuoto); `TestSelectionPicker` (uguale al ciclo di prima per tre selezioni, nomi con prefisso comune, annidati, vuoto); `TestArchiveRootsAndExtract` (radice unica e cartelle di primo livello come prima; estrazione di due cartelle e un file marcati: tutti i file scritti, nessuna cartella non marcata). Benchmark nuovi `BenchmarkArchOpen200k`, `BenchmarkArchNavigate200k`, `BenchmarkArchSizeSort200k`, `BenchmarkExtractPick200k`. Prova dal vivo in tmux: ZIP di 60 000 file, → e Alt+O (cartelle per dimensione), F3 su una cartella. Race detector superato |
| v1.25 | `TestSearchParallelSameResult` (albero casuale di 40 cartelle e 600 file, nascosti e testo in un file su tre: 6 ricerche — testo, testo con nascosti, nome+testo con limite 7, solo nome, limite 1, cartelle — uguali a una ricerca sequenziale di riferimento, nello stesso ordine); `TestFlatScanParallelSameResult` (60 cartelle e 800 file, con e senza nascosti, uguale a `WalkDir`; limite a 50 rispettato); `TestScanParallelSameResult` (50 cartelle, 700 file, metà già presenti: conflitti nello stesso ordine di una visita, totale, albero completo per il motore); `TestTreeBackgroundRead` (interfaccia in esecuzione: → su un ramo mai letto → `loading` e `…` subito, secondo → ignorato, poi ramo aperto con il cursore fermo); `TestLowerIntoAndChunks` (`lowerInto` uguale a `bytes.ToLower` anche con testo non ASCII e byte non validi; testo spezzato fra due blocchi trovato con i buffer riusati, nessuna corrispondenza falsa). Benchmark nuovi `BenchmarkFlatScan10k`, `BenchmarkSearchContent10k`. Prova dal vivo in tmux: Alt+F7 con un testo (13 risultati in ordine), Ctrl+B su 1 200 file, Ctrl+T e →. Race detector superato, anche con 10 ripetizioni dei test nuovi |
| v1.24 | `TestVirtualTable` (50 000 voci: dopo un fotogramma di 30 righe al massimo 40 righe costruite; numero di righe; marcatura visibile dopo `render`; cache limitata scorrendo tutto l'elenco; celle fuori intervallo; nome troncato alla larghezza); i test esistenti che leggono le celle (colori, icone, colonna delle dimensioni, cursore dell'icona) passano invariati, tolta solo la chiamata a `styleCursorIcon`. Benchmark nuovo `BenchmarkMarkAndDraw200k`. Prova dal vivo in tmux con 3 000 file: Ins, End, Ctrl+A, PgUp. Race detector superato |
| v1.23 | `TestHistoryBackForward` (cartella iniziale, a, b, c: indietro con il cursore su `two.txt` lasciato in b, fino all'inizio, avviso `no previous folder`, avanti fino in fondo, avviso `no next folder`; rilettura e stessa cartella non aggiungono voci; nuovo spostamento dopo essere tornati indietro scarta le voci in avanti; pannello destro con storico proprio); `TestHistoryMissingFolder` (b cancellata: finestra ` History ` con `It no longer exists` e `removed from the history`, pannello fermo, b tolta, Alt+← di nuovo su a); `TestHistoryArchive` (cartella interna `docs` di uno ZIP con il cursore su `y.txt`, radice dell'archivio, cartella dell'archivio con il cursore su `pack.zip`; archivio cancellato: messaggio e pannello fermo); `TestHistoryLimitAndSwap` (120 spostamenti → 100 voci; Ctrl+U porta lo storico con il pannello); `TestHistoryKeys` (albero: avviso, albero aperto; riepilogo); `TestJumpToFlatBase` (vista piatta: nome del file prima, poi percorso). Benchmark nuovi `BenchmarkJumpToFlat200k`, `BenchmarkCopySmallFiles`. Prova dal vivo in tmux: Alt+←/→ tra tre cartelle, cursore restituito, cartella cancellata segnalata e tolta. Race detector superato |
| v1.22 | `TestFolderSortBySize` (cartelle con 10, 1000, 100 e 0 byte e due file: per nome nessuna misura; Alt+O → dimensione: 4 cartelle misurate, ordine `b,c,a,d` prima dei file, colonna `1000 B`/`0 B`; Alt+D crescente subito `d,a,c,b`; marcare e smarcare conserva il totale; Alt+O → data: totali dimenticati, colonna `<DIR>`); `TestResortKeepsCursor` (cartelle senza totali per nome con `…`, poi i totali: riordino con il cursore sullo stesso elemento e `..` in cima); `TestFolderSortBySizeArchive` (ZIP con cartelle di 10, 500 e 1 200 byte: ordine immediato all'apertura; vista piatta ed elenco delle unità non misurano); `TestFullRefresh` (Ctrl+L: avviso, cartella marcata rimisurata con il file aggiunto, nuovo file elencato, marcature e cursore conservati; con una finestra aperta solo ridisegno; dall'albero); `TestFullRefreshFromPane` (Ctrl+L dal riquadro con una copia in corso, che continua); `TestKeysV122`. Aggiornati `TestSortKeysSameOrder` e `TestSortPointersSameOrder` (per dimensione le cartelle usano il totale, −1 senza misure). Race detector superato (anche 10 ripetizioni dei test nuovi) |
| v1.21 | `TestTreeHiddenAncestor` (Ctrl+T da `a/.hid/inner`: albero e pannello destro su `inner`, `.hid` elencata come nascosta, `.other` no, `b` sì; Ctrl+T di nuovo: i due pannelli su `inner`); `TestTreeRevealReadsBranchAgain` (ramo `a` già letto senza `.hid`: `reveal` di `inner` lo rilegge; Alt+R conserva il percorso; cartella mancante: cursore sull'antenato più vicino); `TestTreeShortNames` (solo Windows, `v121_windows_test.go`: `longName` del nome corto = nome lungo, percorso inesistente invariato, Ctrl+T da un nome corto: albero e pannello destro sul nome lungo; saltato se il volume non ha nomi corti). I tre test falliscono con l'albero della v1.20. Correzioni ai test per la CI in §11 ("CI"); `visibleTempDir` per i test che aprono l'albero. Suite completa su Windows 11 e, con `-race`, su Ubuntu 24.04 (WSL) |
| v1.20 | `TestSortPointersSameOrder` (5 000 voci con molte chiavi uguali, nomi che differiscono solo per le maiuscole, cartelle e `..`; 3 tipi × 2 sensi: voci identiche, campo per campo, all'ordinamento stabile con `sort.SliceStable` ed `entryLess`); `TestEscapeName` (nomi senza `[`, con `[`, tag di colore, `[[`, CJK: stesso risultato di `tview.Escape`). Benchmark in `bench_test.go` (§6.41) |
| v1.19 | `TestColoursSwapped` (multimediali e programmi nei tre schemi); `TestHelpVersion` (versione nel testo e nel titolo del riepilogo, sezione del CHANGELOG); `TestNoARMBuild` (script di pacchetto, workflow e script di installazione senza build ARM64); `TestPaneHeight`; `TestQueueSequential` (due copie reali rallentate: marcature tolte subito, avviso `Queued:`, riquadro visibile senza finestre, cursore del pannello che si muove durante la copia, lista `2. … queued`, seconda copia partita solo dopo la fine della prima, riquadro chiuso, `Done:`); `TestQueueQuestionsAtStart` (seconda copia dello stesso file: la domanda arriva alla sua partenza, con `Waiting for your answer` nel riquadro; Esc a una domanda fa partire l'operazione successiva); `TestQueuePane` (F8 senza operazioni, tre copie, altezza, focus sulla lista, lettere non alla ricerca, Remove della seconda, Pause → Resume e nessun file copiato in pausa, Cancel in pausa, partenza della terza, Esc ai pannelli, la rimossa non copia nulla); `TestQuitWithQueue` (Ctrl+W chiede, Cancel resta, Quit annulla ed esce); `TestPaneGlobalKeys` (Ctrl+F2 e Alt+Q dal riquadro, focus restituito al riquadro, poi al pannello alla chiusura). Tolto `TestPauseButton` (finestra modale non più usata). `runUI` non richiama `Stop` se il programma è già uscito (race con `Run`); i test di copia e incolla esistenti aspettano anche la coda vuota (prima aspettavano la chiusura della finestra di avanzamento). Race detector superato, anche con 15 ripetizioni dei test della coda |
| v1.18 | `TestFirstRow` (nome esatto, senza maiuscole, assente, vuoto, cartella vuota, elenco unità); `TestCursorOnFirstItem` (FM reale: chdir, →, ← sulla cartella lasciata, cartella vuota su `..`, apertura e chiusura della vista piatta, chiusura dell'albero); `TestDoubleClick` (doppio clic su un'altra riga = solo spostamento, sulla riga del cursore = Invio in una cartella, su `..` = risalita, sotto l'elenco nulla, focus al pannello); `TestCapitalize` (11 casi: `_`, `-`, spazi doppi, cifre, estensioni maiuscole e doppie, nome con punto iniziale, lettere accentate, cartelle con punto); `TestRenameEach` (sottocartella della vista piatta, nome esistente saltato, **stesso file** con un collegamento fisico che simula un file system senza maiuscole: rinominato); `TestCapitalizeDialog` (applicazione in esecuzione: Ctrl+A, Ctrl+R, Invio = Rename, cartella compresa, nome già a posto lasciato, avviso; nulla da cambiare = solo avviso); `TestResolveDuplicates` (tre file con un nome e due con un altro: Skip, Overwrite/Skip, Overwrite all, Skip all, Esc, nessun doppio = nessuna domanda); `TestDupText`; `TestFlatDuplicatesCopy` (vista piatta reale, Ctrl+A, F5: Skip → resta il primo, due Tab + Invio = Overwrite → il secondo, Esc → nulla copiato); `TestSwapPanels` (lati, evidenziazione, focus, cartella, cursore, selezioni, senso, filtro, layout, `state.json`, avviso, ritorno, rifiuto con l'albero); `TestPauseEngine` (in pausa nessun byte e nessun file, ripresa completa, Cancel durante la pausa, lettore fermo a metà file); `TestPauseText`; `TestPauseButton` (copia reale rallentata: pulsanti Pause/Cancel, Pause → Resume, nessun file copiato durante la pausa, ripresa fino alla fine; un'operazione non sospendibile ha solo Cancel); `TestKeysV118`. Race detector superato |
| v1.17 | `TestScanPlan` (conflitti al primo livello e annidati nello stesso ordine, file contro cartella escluso, totale e dimensioni per coppia, albero conservato; `findConflicts` uguale e senza effetti sulle coppie); `TestCopyUsesPlan` (con l'albero un file creato dopo la preparazione non viene copiato, senza albero sì: prova che nulla viene riletto); `TestMovePlan` (fusione con l'albero e origine rimossa; spostamento verso nome libero sulla stessa unità non letto e rinominato; `sameVolume`); `TestSortKeysSameOrder` (2 000 voci casuali, 3 tipi × 2 sensi: ordine identico al confronto della v1.16); `TestEntryCaches`; `TestPanelTotalsCache` (totali dopo Ins, marcature cambiate senza render, rilettura); `TestFolderSizesPool` (Ctrl+A su 12 cartelle con l'applicazione in esecuzione: tutte misurate, posti liberati); `TestBarKey` (`C+a`, `C+F7`, Alt e F invariati; barra disegnata con `C+aSelect` e senza `Ctrl+`; riepilogo con i nomi completi). Benchmark in `bench_test.go` (§6.38) |
| v1.16 | `runUI`/`waitUI`: l'applicazione gira davvero su uno schermo simulato e i test agiscono sul thread dell'interfaccia, così compiti in background, loro finestre e completamento funzionano come nel programma reale. `TestQuitKeys` (F10 senza effetto, Ctrl+W e Alt+Q chiudono, anche dall'albero); `TestClipboard` (Ctrl+P senza appunti → avviso; Ctrl+O su file e cartella e incolla nell'altro pannello, appunti conservati e sorgente intatta; Ctrl+I e incolla → spostato e appunti svuotati; incolla nella stessa cartella → domanda di v1.15 e Skip; elemento cancellato nel frattempo → messaggio); `TestPasteInTree`; `TestShiftDelete` (file nel Cestino senza domande; cartella con sottocartelle → avviso con pulsante di cancellazione, Esc non cancella; Canc normale chiede ancora); `TestPrefixRemembered` (campo vuoto la prima volta, rinomina, poi riproposto; non nello stato); `TestRightClickMarks` (marca, cursore e focus; secondo clic smarca; `..` mai). `TestHelpListsAllKeys` aggiornato: `Ctrl+W / Alt+Q` al posto di `F10 / Alt+Q` |
| v1.15 | `TestScrollThumb` (7 casi di inizio/lunghezza, elenco che entra, `scrollTarget` agli estremi e al centro); `TestPanelScrollbar` (schermo simulato: cursore della barra sulla colonna del bordo con 50 file; clic in basso → ultima riga e focus al pannello; trascinamento in alto → prima riga; movimento senza tasto ignorato; con 3 file nessuna barra e nessun trascinamento); `TestTreeScrollbar` (barra e clic nell'albero); `TestShiftRows` (8 casi); `TestShiftMarks` (FM reale: `..` mai marcato, Shift+↓ ×3, cartella marcata misurata, Shift+↑ ×2 come in Total Commander, Shift+End fino all'ultima riga compresa, Shift+Home, frecce normali senza effetto, Ctrl+Shift escluso); `TestSelfCopy` (F5 e F6 con i due pannelli sulla stessa cartella: una domanda per file con Skip predefinito, poi avviso; file intatto; cartella nella propria sottocartella con Esc; `askSelfCopies` con Skip, Skip all, Cancel e senza elementi da chiedere) |
| v1.14 | `TestTreeRoot`; `TestTreeView` (FM reale: Ctrl+T dalla cartella `a/b` → albero al posto del pannello sinistro, cursore su `b`, pannello destro su `b`, focus sull'albero, titolo; nascosti esclusi; → apre senza spostare, → di nuovo va alla prima sottocartella e il pannello destro la segue; foglia senza marcatore; ← al padre, ← chiude, ← sale; Alt+H mostra `.hid` e `hidden shown`; F2 sull'albero = solo avviso; Tab al pannello destro; F5, F6, F12 rifiutati; il pannello destro entra in `b` e l'albero lo segue; cartella creata a destra visibile nell'albero dopo la rilettura; Tab di nuovo all'albero e `state.json` con la cartella dell'albero; Ctrl+T: entrambi i pannelli sulla cartella evidenziata); `TestTreeDelay` (due movimenti rapidi: il pannello destro non si muove prima del ritardo e alla fine è sull'ultima cartella; un aggiornamento vecchio non sovrascrive il nuovo); `TestTreeRefused` (vista piatta, elenco unità, archivio); `TestPrefixPreview` (vuoto, caratteri non validi, 6 righe + `… and 2 more`); `TestAddPrefix` (file, cartella, file in sottocartella della vista piatta; nome esistente saltato e non sovrascritto; testo del messaggio); `TestPrefixDialog` (elementi selezionati, cursore, `..` escluso; Ctrl+K apre la finestra; `/` e `\` non digitabili; Esc non rinomina) |
| v1.13 | `TestMain` (i test non scrivono `gofm.ini` accanto al binario di prova: `GOFM_CONFIG` temporaneo); `TestParseSettings` (BOM, CRLF, commenti `#`/`;`, sezione, maiuscole, virgolette, sinonimi di `yes/no`, `chiave =` vuota; editor con argomenti che conserva le virgolette; 4 problemi con numero di riga e righe valide applicate); `TestDefaultConfigText` (file creato senza effetti né errori, CRLF, ogni chiave documentata con tutti i valori, righe commentate uguali ai predefiniti, valori predefiniti validi una volta tolti i commenti); `TestStorage` (cartella dell'eseguibile per `gofm.ini` e `state.json`, `GOFM_STATE`/`GOFM_CONFIG`); `TestDirWritable` (nessun file di prova lasciato; cartella in sola lettura); `TestLoadSettingsCreatesFile` (non creato senza permesso, creato con il testo predefinito, problemi segnalati, file esistente mai riscritto); `TestReadOnlyProgramFolder` (cartella non scrivibile: nessun file scritto dopo cambio cartella e Ctrl+F9, avviso `read-only`, `gofm.ini` esistente letto); `TestSettingsAtStart` (schema e icone del file prevalgono su `state.json`, nascosti e ordinamento nei due pannelli, editor; senza impostazioni decide `state.json`; avviso per un valore sbagliato); `TestReloadSettings` (Alt+R applica schema, nascosti, editor; una seconda Alt+R senza modifiche al file non annulla Ctrl+F9 e Alt+H; file ricreato se cancellato); `TestDeleteDefaults` (6 combinazioni locale/rete, ordine dei pulsanti, `networkDelete`); `TestDeleteEnter` (FM reale: pulsante selezionato `Yes`/`No` secondo `deleteDefault`; Invio su `No` non cancella); `TestMergeQuestion` (`sameNameFolders` ignora file e cartelle nuove, testo con uno e 10 nomi, `askMerge` senza cartelle parte subito, Invio = Merge, Esc = annulla; F5 e F6 reali chiedono e Esc non sposta nulla); `TestArchiveTopFolders` (voci cartella, percorsi, file alla radice esclusi, maiuscole); `TestIconSizes` (16, 32, 48, 256 px elencati in `winres.json`) |
| v1.12 | `TestSchemesReadable` (3 schemi, nomi unici, navy principale; contrasto di testo, titoli, cartelle, selezione, cursori, barre, tasti, avvisi, etichette, finestre, errori ≥ 4,5:1; bordi, colonne secondarie, selezione sul cursore inattivo ≥ 3:1; `schemeIndex`); i test di colori e icone delle versioni precedenti girano per **ogni schema** (`forEachScheme`); `TestDriveKinds` (icona per tipo, etichette ≤ 9 celle e diverse, `isNetworkLocation` fuori da Windows); `TestSortDirection` (6 combinazioni tipo/senso con `..` e cartelle prima, sensi iniziali, frecce); `TestKeysV112` (FM reale: titolo `sort: name ↑`, Ctrl+A seleziona tutto e poi inverte, `*` e Alt+A senza effetto, Alt+D e Alt+O con la freccia nel titolo, Alt+F7/Ctrl+F7/Ctrl+F2/Canc/F7 aprono una finestra, F8, Alt+F1, Alt+S, Alt+F, Ctrl+Alt+F7 e Ctrl+F5 no); `TestKeyBar` (ordine di priorità, voci che entrano e spaziatura a 0–400 colonne, nessun tasto escluso, `itemAt`; **clic simulati** sulla barra di un FM reale: Alt+D, Ctrl+F2, Ctrl+F9 eseguiti senza spostare il focus, Shift+X senza effetto); `TestColourSchemeSwitch` (tre Ctrl+F9: colori di pannelli e barra, salvataggio in `state.json`, avviso; avvio con lo schema salvato); `TestEditorCommand` (7 casi: predefinito, vuoto, virgolette con argomenti, virgoletta non chiusa, percorso con spazi esistente, comando con argomenti); `TestEditFile` (F4 avvia uno script come editor con argomento e percorso del file senza attenderlo; `..`; editor inesistente → messaggio); `TestConflicts` (copia e spostamento con conflitti al primo livello e annidati: *Overwrite*, *Skip*, *Overwrite*; file saltato intatto nella destinazione e rimasto nella sorgente, gli altri copiati/spostati; testo della domanda con `(newer)`); `TestResolveConflicts` (Skip all, Overwrite all, Cancel, Esc, pulsante predefinito); `TestDeletePermanently` (cartella e file di sola lettura cancellati; avviso `PERMANENTLY`) |
| v1.11 | `TestPinnedToolchain` (riga `toolchain` in `go.mod`, `tool github.com/tc-hib/go-winres`, `GO_VERSION` uguale nei due workflow, nessun `go-version-file`); `TestWindowsResources` (manifest `as invoker` senza ui-access né auto-elevate e con long-path-aware, campi di versione, esistenza delle icone). Tutti i test, vet (anche `GOOS=windows`) e race detector superati con **Go 1.27.3** |
| v1.10 | `compareSides`: solo nome come prima (maiuscole indifferenti e distinte, stessa cartella senza differenze); nome+dimensione+data con stessa data, arrotondamento FAT (2 s → uguali), più recente a sinistra e a destra (anche con dimensione diversa), stessa data e dimensione diversa → entrambi, 1 ora → differenza, data sconosciuta con dimensione uguale e diversa, cartelle ignorate, contatori e testo dell'avviso; `foldersWithSubfolders` (cartella con soli file, con sottocartella, vuota, file, inesistente, 600 file prima della sottocartella, collegamento a cartella escluso) e `subfolderWarning` (singolare, 11 cartelle → `… and 3 more`); riepilogo dei tasti senza voci della barra, con le voci attese, righe ≤ 76 celle; **focus**: con `newFM` reale, per destro → sinistro → destro, due finestre aperte e chiuse, il pannello attivo, il focus e i colori dei bordi restano quelli di partenza |
| v1.9 | insiemi di icone (una cella con `uniseg`, nessun doppione, Nerd Font nell'area a uso privato e simboli fuori); una famiglia = un tipo di icona (7 tipi distinti); `entryKind` (`..`, unità, share, cartella anche con nome da archivio, maiuscole, nome della vista piatta, estensione sconosciuta); colore dell'icona (famiglia anche se selezionato, mai giallo, attenuato se nascosto); **contrasto WCAG** (≥ 4,5:1 sullo sfondo, ≥ 3:1 sul cursore inattivo, testo del cursore ≥ 4,5:1 sul cursore attivo); layout della riga a 40/60/100 colonne (larghezza, cartella senza `\`, colonna marca, estensione conservata, insieme predefinito, simboli dopo Alt+I, icona della cartella selezionata bianca, `SelectedStyle` del cursore attivo e inattivo); `basicIcons` salvato anche quando cambia solo lui |
| v1.8 | `bottomLabel` (formato completo, spazio sconosciuto, elenco unità, pannello stretto, nessuno spazio); `compactSize`; `driveKey` (solo `A`–`Z`: minuscole, accentate, cifre, `*`, spazio esclusi) |
| v1.7 | `flatScan` (solo file, nomi relativi, nascosti esclusi e inclusi con Alt+H, collegamento a cartella non elencato, dimensioni, limite di voci); `duplicateTargets`; stato salvato e riletto (nessuna riscrittura se invariato, nessun salvataggio durante l'avvio); `restoreDir` (cartella esistente, padre più vicino, elenco unità fuori da Windows); `diskSpace` e `diskLabel`. Il modulo pulito per GitHub è stato verificato con `go mod tidy`, build, vet e test in modalità sola lettura |
| v1.6 | `nextSurvivor` (7 casi: stesso elemento, successivo, più rimossi, ultimo rimosso → precedente, nuovo file prima, tutti rimossi); `layoutStatus` (larghezza esatta della riga a 80/120/200 colonne, colonne fisse invariate, estensione conservata); colori: nessuna famiglia vicina al giallo della selezione, famiglie distinte tra loro, selezione sempre gialla, estensioni senza maiuscole; `refreshDelay` |
| UI | troncamento (estensione, caratteri larghi, estensione lunga), date compatte, velocità e tempo residuo (50% → `10.0 MB/s`, `0:05 left`), `formatDuration` |
| Cestino | spostamento freedesktop su Linux |

Le fixture 7z sono generate con `py7zr`:
- `single.7z`: `progetto/città.txt`, `progetto/sub/big.txt` (50 000 righe "riga");
- `multi.7z`: come `single.7z` più `solo.txt` ("S");
- `secret.7z`: `solo.txt` con password `pw`.

Prova reale (v1.19): in `tmux` la barra mostra `F12Compare F8Queue`; una copia locale di 360 MB finisce prima che il riquadro si possa osservare, quindi il riquadro è stato controllato sullo **schermo simulato** di tcell (110×26) con la copia rallentata: pannelli accorciati, bordo doppio ` Operations — F8 ` con il focus, `▶ Copy 10 items → …`, barra con `40%  4 B of 10 B`, file corrente, `No other operations queued`, pulsanti `Pause  Cancel  Remove`; dopo Pause `80% … · PAUSED — Resume to go on` e `Resume`; a coda vuota il riquadro sparisce e resta l'avviso `Done: …`. **Non provati qui**: il riquadro in Windows Terminal e nella console classica, il clic sui suoi pulsanti, la pausa con `CopyFileExW`.

Prova reale (v1.18) in `tmux` a 120×26: all'avvio e con → il cursore è sul primo elemento (`src`, poi `a`), ← torna su `src`; Ctrl+U scambia le cartelle dei due titoli con l'avviso e la barra mostra `C+rCaps C+uSwap`; Ctrl+R su `big.bin` mostra `big.bin → Big.bin`, Invio rinomina; vista piatta di `src` con `a/x.txt` e `b/x.txt`, Ctrl+A, F5 → domanda `(1 of 1)` con `Chosen: a/x.txt · 2 B` e `This one: b/x.txt · 3 B`, due Tab + Invio = Overwrite → nella destinazione `x.txt` = `BB` e `y.txt`; Ctrl+B chiude con il cursore su `a`; copia di un file da 2 GB → pulsanti `Pause  Cancel`, Invio → `PAUSED — press Resume to go on`, percentuale ferma e `Resume`, Invio → copia completata (2 147 483 648 byte). **Non provati qui**: il doppio clic in un terminale reale (tmux non genera i clic) e la pausa con `CopyFileExW`.

Prova reale (v1.17) in `tmux` a 120×14: barra `F4Edit F6Move DelDelete F9Zip F12Compare C+aSelect C+oCopy C+iCut C+pPaste C+tTree C+kPrefix C+bFlat Alt+F7Find`; F5 di una cartella con 10 000 file verso una destinazione con 5 000 già presenti → domanda *Merge*, poi `A file with this name already exists (1 of 5000)`, *Overwrite all* → 200 file per cartella. **Non verificabile qui**: il guadagno su una share Windows reale (atteso il maggiore, perché ogni controllo evitato è un viaggio in rete).

Prova reale (v1.16) in `tmux`: Ctrl+O su `one.txt` → avviso `"one.txt" copied — Ctrl+P pastes them into the folder of the active panel`, barra con `Ctrl+OCopy Ctrl+ICut Ctrl+PPaste`; Tab e Ctrl+P → `one.txt` nell'altro pannello; Shift+Canc su `two.txt` → nel Cestino freedesktop senza domande; Ctrl+W chiude. **Non verificabili qui**: Ctrl+I, Ctrl+O, Ctrl+P, Ctrl+W e Shift+Canc nei terminali Windows; clic destro con il mouse reale.

Prova reale (v1.15) in `tmux` a 100×20 con 60 file: cursore della barra `█` sul bordo destro del pannello; Shift+↓ ×3 da `..` → `file01.txt` e `file02.txt` marcati (` 2 selected · 6 B`); F5 con i due pannelli sulla stessa cartella → domanda `The source and the destination are the same: (1 of 2)` con `Skip` evidenziato. **Non verificabili qui**: clic e trascinamento con il mouse in Windows Terminal, Shift+frecce nella console classica.

Prova reale (v1.14) in `tmux` a 110×40: Ctrl+T da `…/t/w/proj` → albero da `/` aperto fino a `proj`, evidenziata e visibile in fondo all'elenco, pannello destro su `proj`; Alt+I → marcatori `+`/`-` e icone semplici; Ctrl+K su `a.txt` e `b.txt` con `x_b.txt` già presente → anteprima `a.txt → x_a.txt`, `b.txt → x_b.txt`, poi messaggio `Renamed 1 of 2 items.` con `b.txt` tra i non rinominati, nessuna selezione. **Non verificabili qui**: Ctrl+T e Ctrl+K nei terminali Windows, albero su unità di rete lente.

Prova reale (v1.13) in `tmux` a 120×30, con l'eseguibile Linux in una cartella vuota: al primo avvio compaiono accanto all'eseguibile `gofm.ini` (intestazione `# gofm settings (version 1.13)`) e, all'uscita, `state.json`; F5 su una cartella `docs` già presente nell'altro pannello → finestra `A folder with the same name already exists in … docs … Merge the contents? Files that exist in both are asked about one by one. Cancel stops the whole operation.` con `Merge` evidenziato, Esc chiude senza copiare; Canc su una cartella → `Yes` evidenziato. Le icone a 32 e 48 px sono state controllate ingrandite. **Non verificabili qui**: comportamento in `C:\Program Files` (sola lettura reale), icona nelle viste di Esplora risorse.

Prova reale (v1.12) in `tmux` a 120×24: titolo `[sort: name ↑]`; barra con `F4Edit F6Move DelDelete F9Zip F12Compare Ctrl+ASelect Ctrl+BFlat Alt+F7Find Ctrl+F7Filter Alt+UExtract Alt+VDrives`; Ctrl+A seleziona `dir`, `solo.txt`, `top.txt`; F5 verso una cartella con `top.txt`, `dir/a.txt` e `dir/deep/b.txt` già presenti → domande `(1 of 3)` `dir/a.txt` con *Skip* evidenziato e i dati delle due copie, Invio = *Skip*, poi *Overwrite all* → `a.txt` resta quello vecchio, `b.txt` e `top.txt` sovrascritti, `solo.txt` copiato; Alt+D → `sort: name ↓`; Ctrl+F9 → avviso `Colours: dark — Ctrl+F9 for the next scheme` e `"colorScheme": "dark"` nel file di stato. **Non verificabili qui** (solo compilati): tipi di unità reali e bus USB, cancellazione su unità di rete, Notepad con F4, clic del mouse in Windows Terminal, decodifica di Alt+F7, Ctrl+F7, Ctrl+F2, Ctrl+F9 e Ctrl+A nei terminali Windows.

Prova reale (v1.11): eseguibile x64 analizzato con `pefile`: `StringFileInfo` con `ProductName gofm`, `FileVersion 1.11`, `CompanyName rives`, `LegalCopyright`, `OriginalFilename gofm.exe`, `Comments` con il link; versione fissa `1.11.0.0`; risorse `RT_ICON`, `RT_GROUP_ICON`, `RT_VERSION`, `RT_MANIFEST`; manifest con `requestedExecutionLevel level="asInvoker" uiAccess="false"`, `longPathAware true` e Windows 10 tra i sistemi supportati; sottosistema console. Due build consecutive (con risorse rigenerate) identiche byte per byte. Icona controllata a vista a 256 e 16 px. **Non verificato**: come Windows mostra icona e proprietà, e se Defender segnala ancora la 1.11.

Prova reale (v1.10) in `tmux` a 120×30: Ctrl+B dal pannello destro → vista piatta nel destro e il bordo attivo resta a destra (prima della correzione passava a sinistra), di nuovo Ctrl+B → resta a destra; Alt+F1 → riepilogo, in 30 righe limitato all'altezza dello schermo con il titolo di scorrimento, End mostra la fine, Esc lo chiude; F8 su `proj` (con `sub/`) → prima conferma, poi l'avviso con il nome e `Cancel` predefinito: Invio annulla e la cartella resta; F8 su `flat` (solo file) → una sola conferma; F8 su `proj` con `Move to Recycle Bin` → spostata; F12 con `same.txt` (uguale), `newer.txt` (più recente a sinistra), `onlyleft.txt`/`onlyright.txt`, `clash.txt` (data 10:00:00 contro 10:00:01, dimensioni 2 e 3 byte) → a sinistra `clash`, `newer`, `onlyleft`; a destra `clash`, `onlyright`. Pacchetto: `scripts/build-release.sh v1.10` produce zip, `.sha256` (verificato con `sha256sum -c`) e note; con `v1.9` si ferma con `tag v1.9 does not match the version in main.go (1.10)`. I file YAML dei workflow sono validati; **i workflow non sono stati eseguiti su GitHub**.

Prova reale (v1.9) in `tmux` a 110 colonne: righe allineate con marca, icona, nome, dimensione e data; cartelle senza `\`; file selezionato con `*` prima dell'icona; nome lungo troncato mantenendo `.pdf`; i byte dei glifi Nerd Font presenti nell'output (es. `U+F062` su `..`); Alt+I mostra i simboli `↑ ► ¶ ▒ ◘ § ☼ · ♦ ♫`, l'avviso in barra di stato e scrive `"basicIcons": true` in `state.json`. Font: `CascadiaMonoNF.ttf` della release 2407.24 analizzato con fontTools (§3.8). **La resa in Windows Terminal non è stata vista**.

Prova reale (v1.8) in `tmux`: `r` minuscola avvia la ricerca (`Search: r` → `readme.md`); `D` maiuscola chiama il cambio di unità (su Linux il messaggio dedicato); Ctrl+B apre e chiude la vista piatta; Alt+D non fa più nulla; il bordo inferiore mostra `1 file 2 B │ 27.2G free (10%)`, e `5 files 13 B │ …` in vista piatta.

Prova reale (v1.7) in `tmux`:
- (Con il tasto della v1.7, oggi Ctrl+B.) Alt+D su una cartella con sottocartelle elenca 5 file con percorsi relativi e mostra l'avviso; lo spazio libero compare sul bordo di entrambi i pannelli.
- Due `main.go` di sottocartelle diverse selezionati e F5: rifiuto con il nome doppio.
- Copia di due file dalla vista piatta: arrivano direttamente nella cartella di destinazione.
- F8 sul file sotto il cursore: il cursore passa al file seguente.
- File creato da fuori in una sottocartella: compare con Alt+R.
- ← esce dalla vista piatta; Alt+D di nuovo la riapre e la richiude.
- Uscita (F10 fino alla v1.15, poi Ctrl+W) e riavvio **senza argomenti**: i pannelli riaprono le ultime cartelle, e `state.json` contiene le cartelle e il pannello attivo.
- Alt+V mostra il messaggio dell'elenco unità (su Linux).

Prova reale (v1.6) in `tmux` con terminale a 24 bit: sfondo `#0A1946` presente in tutte le celle; colori per tipo verificati nell'output; cartella selezionata con totale `3.8 MB` nella colonna e sul bordo; `*` deseleziona e riseleziona tutto (10 elementi, 11 file); F8 su `photo.jpg` → cursore su `plain`; file creato e cancellato da fuori → entrambi i pannelli aggiornati in circa 1 s senza tasti. Il JSON del profilo è validato; **lo script PowerShell non è stato eseguito** (nessun PowerShell nell'ambiente).
Prova reale (v1.5): copia da F5 di un file da 2 GB e di una cartella con 500 file da 20 KB (dati casuali), verificata con `cmp` e `diff -r`: identici; barra di avanzamento attiva durante la copia parallela.
Prove dell'interfaccia in `tmux` (v1.4): F12 con file e cartelle presenti da un solo lato (selezionati solo i file, 2 a sinistra e 1 a destra, avviso in barra di stato che sparisce al tasto successivo); F12 con lo stesso percorso nei due pannelli dopo Ctrl+→ (nessuna differenza); F1 senza effetto.
Prove dell'interfaccia in `tmux` (v1.3): totale cumulativo con cartella annidata da 1,9 MB, archivio e cartella vuota; F5 che copia subito 3 elementi; domanda sui conflitti ancora presente; F5 rifiutato con l'altro pannello dentro un archivio; Ctrl+→ dal sinistro e Ctrl+← dal destro (anche dentro un 7z), direzione opposta senza effetto; F5 dentro un 7z che estrae subito.
Prove precedenti: navigazione con le frecce, ricerca digitando, larghezza delle colonne a 100 colonne di terminale, navigazione ed estrazione da un 7z, barra di avanzamento durante la copia di un file da 3 GB, messaggi di Ctrl+lettera e Alt+lettera.

---

## 11. Limiti noti e parti non verificate

**Limiti di progetto**
- ZIP/7z protetti da password non supportati; nessuna creazione di 7z; nessun RAR o altri formati.
- La ricerca per contenuto è testuale semplice: non trova testo nei file UTF-16, nei `.docx`/`.pdf` (compressi), né lettere accentate scritte con maiuscole diverse.
- Solo Windows a 64 bit x64 (dalla v1.19 nessuna build ARM64: sui PC ARM serve l'emulazione x64 di Windows 11).
- Coda (v1.19): le domande delle operazioni sono modali, quindi mentre una è aperta non si può mettere in coda altro; nessun blocco dei file coinvolti; le operazioni fuori coda (cancellazione, ZIP, estrazione) possono girare insieme a una copia della coda.
- **Shift+lettera = unità**: la ricerca digitando funziona solo con le minuscole, e con il **Blocco Maiuscole attivo** ogni lettera cambia unità (limite del terminale, scelta consapevole).
- Nessuna richiesta di credenziali per le share.
- Ordinamento per dimensione (v1.22): misura ricorsiva di tutte le cartelle dell'elenco; su alberi grandi o share lente richiede tempo e tiene occupato il disco, e le cartelle cambiano posto mentre si naviga (il cursore segue il suo elemento). Le cartelle in misura contano come le più piccole.
- Vista piatta: limite di 200 000 file (dalla v1.25, con le cartelle lette in parallelo, quali file entrano nel limite può variare); le modifiche esterne nelle sottocartelle compaiono solo con Alt+R.
- Letture in parallelo (v1.25): su un disco meccanico 4 file o 8 cartelle letti insieme possono essere più lenti di una lettura alla volta (non misurato).
- Eseguibili **non firmati**: alcuni antivirus (es. Defender, rilevazioni `!ml`) possono segnalarli come falsi positivi. La 1.10 era stata segnalata da Defender; al 07/12/2026 l'utente riferisce che le versioni recenti **non vengono più segnalate**; nessuna segnalazione inviata a Microsoft e **firma del codice non richiesta** (decisione dell'utente).
- Storico delle cartelle (v1.23): solo per la sessione, al massimo 100 voci per pannello; un luogo che non si apre (anche una share momentaneamente irraggiungibile) viene tolto dallo storico.
- Ricostruzione completa delle righe a ogni marcatura: circa 250 ms con 200 000 voci (vista piatta) fino alla v1.19, circa 220 ms dalla v1.20; **risolto nella v1.24** con la tabella virtuale (circa 8 ms, §6.44).
- **CI** (correzioni della v1.21, prima in un commit a sé, tutte nei test e negli a capo, nessuna nel programma):
  - `.gitattributes` con `* text=auto eol=lf`: Git per Windows ha `core.autocrlf=true`, quindi i cloni nuovi avevano i file in CRLF; `TestPinnedToolchain` non trovava la riga `toolchain` di `go.mod` e l'eseguibile non era riproducibile (1.20: `7b936c…` invece di `61ba09…`).
  - `TestTreeView` e `TestPasteInTree`: `t.TempDir` su Windows è sotto `AppData` (nascosta) e nella CI ha il nome corto `RUNNER~1`; l'albero si fermava prima, sulla cartella dell'utente, e il pannello destro, seguendolo, riceveva l'incolla di `TestPasteInTree` (un `a.txt` finiva nella cartella dell'utente). Ora `visibleTempDir`: cartella `testtmp-*` nella cartella del pacchetto, con il nome lungo; test saltato se un antenato è nascosto.
  - `TestShiftDelete`: il Cestino di Windows toglie il file prima che il compito finisca; il test ora aspetta anche la chiusura della finestra ` Working `.
  - `TestFlatDuplicatesCopy`: tre FM nello stesso test, ognuno con `runUI` fermato solo a fine test; `applyScheme` del giro successivo scriveva i colori mentre l'interfaccia precedente disegnava. Ora un sotto-test per giro.
  - `TestQueuePane` (dopo la v1.21, CI della v1.21 rossa su Linux: `copying while paused: 8 → 8`): con 4 copie in parallelo e il contatore dei file che sale alla partenza di ogni file, se la pausa arrivava dopo i primi 60 ms (runner carico) le 4 copie successive erano già partite e tutti gli 8 file comparivano in `d1`. Ora le copie aspettano un cancello aperto subito dopo la pausa: le prime 4 si fermano dentro la copia, le altre prima di partire. Riprodotto con un ritardo di 300 ms prima della pausa: il test vecchio fallisce con lo stesso messaggio, il nuovo passa.
- **Albero e percorsi irraggiungibili**: con Ctrl+T da una cartella che non si può leggere lungo il percorso (permessi), l'albero si ferma all'ultimo antenato leggibile. Le cartelle **nascoste** sul percorso e i **nomi corti 8.3** (`C:\PROGRA~1`) sono invece gestiti dalla v1.21 (§6.34).
- Appunti: dalla v1.29 quelli di Windows (fino alla 1.28 interni a gofm, persi all'uscita). Ctrl+V arriva come incolla del terminale: un terminale senza *bracketed paste* scriverebbe il percorso incollato come tasti (ricerca digitando e Shift+lettera = unità); lì serve Ctrl+P. Con appunti senza file né testo il terminale non manda nulla. Solo file e cartelle su disco (non contenuti virtuali di Esplora, come elementi di telefoni o archivi aperti in Esplora, che non danno `CF_HDROP`). Nella console classica Ctrl+Tab arriva come Ctrl+I (riempie solo gli appunti).
- Albero: i rami si leggono quando si aprono e non si aggiornano da soli (solo con Alt+R o quando il pannello destro rilegge quella cartella); copia e spostamento richiedono di uscire dall'albero.
- Cartella del programma non scrivibile: nulla viene salvato (scelta dell'utente), quindi ogni avvio riparte dai valori predefiniti.
- `gofm.ini`: con Alt+R, commentare un valore non ripristina il predefinito nella sessione corrente (vale dal riavvio).
- Icone: senza un Nerd Font i glifi appaiono come quadratini e gofm non può rilevarlo: serve Alt+I. Un'icona per famiglia, non per singola estensione.
- `go.sum` costruito con un metodo verificato ma senza accesso a `sum.golang.org` (§9.2): la prima compilazione su una macchina normale, o la CI, lo confermano.

**Da verificare su Windows reale**:
- v1.30: testo nei campi delle finestre (Rename, Go to) in Windows Terminal e nella console classica: selezione con Shift+frecce e con il mouse, Ctrl+C/X verso un altro programma, Ctrl+V (in Windows Terminal arriva come incolla) da un altro programma;
- v1.29: **Ctrl+C/X/V** in Windows Terminal e nella console classica: Ctrl+C e Ctrl+X arrivano a gofm (Windows Terminal tiene Ctrl+C solo con una selezione di testo), Ctrl+V arriva come incolla (bracketed paste) sia dopo una copia in gofm sia dopo una copia in Esplora (anche di più file); incolla in Esplora e sul desktop di ciò che si copia o taglia in gofm (il taglio deve spostare); console classica senza bracketed paste;
- v1.28: **Ctrl+Enter** e Shift+↑/↓ nella lista del riquadro in Windows Terminal e nella console classica (Ctrl+Enter si distingue da Invio solo se il terminale passa i modificatori: su Windows sì, con la modalità di input Win32; in caso contrario resta il pulsante Run now); Run now durante una copia grande verso una share (sospensione a metà file con `CopyFileExW`, ripresa) e con la copia lato server di SMB (lì la sospensione, come la pausa, può scattare solo a fine file);
- v1.27: clic sul percorso e trascinamento del separatore in Windows Terminal e nella console classica (eventi del mouse con il tasto premuto, come per la barra di scorrimento della v1.15), con percorsi lunghi tagliati e dentro gli archivi;
- v1.26: archivi grandi (ordinamento per dimensione dentro uno ZIP o 7z con molte cartelle, F5 di molte cartelle marcate dentro un archivio, Alt+U), anche su una share;
- v1.25: ricerca di un testo, vista piatta e preparazione di una copia **su una share** (il guadagno atteso maggiore: confronto con la 1.24) e su un disco meccanico; → nell'albero su una share lenta (`…`, gofm che risponde, ramo che si apre);
- v1.24: aspetto e velocità dei pannelli con molti file (vista piatta grande: marcature, scorrimento, PgUp/PgDn, Home/End, clic e trascinamento sulla barra), in Windows Terminal e nella console classica;
- v1.19: avviso dello script di installazione su un PC ARM e avvio di `gofm.exe` in emulazione x64.

**Verificato dall'utente su Windows** (Windows Terminal e console classica): il **07/12/2026** la v1.25 (letture in parallelo, albero in background), la v1.24 (pannelli con molti file), la v1.23 (storico con Alt+←/→, anche in Windows Terminal) e tutte le prove ancora aperte delle versioni 1.12–1.22 — v1.22 Ctrl+L (pannelli, albero, riquadro durante una copia, finestra aperta) e ordinamento per dimensione su una cartella grande e su una share; v1.21 Ctrl+T sotto `AppData` e da un nome corto; v1.18 doppio clic, Ctrl+R con cambio di sole maiuscole su NTFS e share, Ctrl+U, vista piatta con nomi doppi, pausa durante una copia grande verso una share; v1.17 F5/F6 verso una share con molti file già presenti (più veloce della 1.16) e Ctrl+A su un NAS; v1.16 Ctrl+I/O/P/W, Shift+Canc, clic destro; v1.15 barra di scorrimento con il mouse e Shift+frecce; v1.14 Ctrl+T, Ctrl+K, albero su un'unità di rete lenta; v1.12 tipi di unità, Canc in rete, F4, clic sulla barra dei tasti, Alt+F7, Ctrl+F7, Ctrl+F2, Ctrl+F9, Ctrl+A. Il **05/11/2026** il riquadro delle operazioni della v1.19. La v1.20 non ha cambiamenti visibili.

**Non provati esplicitamente** (coperti in parte dalle prove sopra):
- Alt+F1 nei vari terminali (decodifica di F1 con il modificatore Alt) e la seconda conferma di F8 con il Cestino reale;
- l'aspetto di icona e proprietà del file in Esplora risorse; l'effetto dei metadati sulle segnalazioni degli antivirus (riducono la probabilità di un falso positivo, non la escludono);
- Cestino (`SHFileOperationW`), elenco share (`NetShareEnum`), unità, attributi, data di creazione, `ShellExecute`;
- **copia con `CopyFileExW`** (callback, annullamento, I/O senza cache, percorsi lunghi) e il **guadagno reale di velocità** in rete: il motore parallelo è testato su Linux con la copia Go, la parte Windows è solo compilata. Su Windows reale va verificato in particolare che l'annullamento elimini il file parziale e che la copia lato server si attivi tra cartelle dello stesso server.
- codifica effettiva di Ctrl+B e Shift+lettera nei vari terminali (analizzata sul codice di tcell, coperta da test unitari);
- resa grafica in `cmd.exe` / conhost legacy, compresi i simboli semplici delle icone;
- resa delle icone Nerd Font in Windows Terminal con Cascadia Mono NF (glifi e larghezze verificati sul file del font, non a schermo) e controllo del font nello script di installazione;
- spazio libero con `GetDiskFreeSpaceExW` su share UNC; tempo di avvio con una share non raggiungibile.

---

## 12. Storico versioni

| Versione | Contenuto |
|---|---|
| 1.0 | Doppio pannello, operazioni di base, Cestino, ZIP, ricerca, filtro, anteprima; interfaccia in italiano |
| 1.1 | Frecce ←/→, interfaccia in inglese, anteprima ed estrazione 7z |
| 1.30 | **Testo nei campi delle finestre**: Ctrl+C/X/V copiano, tagliano e incollano la parte selezionata con gli appunti di Windows |
| 1.29 | **Ctrl+C / Ctrl+X / Ctrl+V** con gli **appunti di Windows**, condivisi con Esplora risorse (nei due sensi; Ctrl+O/I/P restano); incolla del terminale = Ctrl+V; Ctrl+C in una finestra non chiude più il programma |
| 1.28 | **Ordine della coda**: Up/Down (Shift+↑/↓), Run now (Ctrl+Enter) che sospende subito l'operazione in corso e la riprende al suo turno; più sospese insieme |
| 1.27 | **Clic sul percorso** nel bordo superiore per andare a una cartella (anche negli archivi; `…` = Go to); **separatore mobile** fra i pannelli con il mouse (doppio clic = metà e metà, minimo 34 colonne, solo per la sessione) |
| 1.26 | **Archivi grandi**: totali delle cartelle una volta per archivio (ordinamento per dimensione della radice di uno ZIP da 200 000 file ~1,2 s → ~20 ms), filtro della selezione con un insieme (~290 → ~21 ms), cartelle create una volta in estrazione, Alt+U con una lettura |
| 1.25 | **Letture in parallelo**: ricerca di un testo su 4 file insieme con buffer riusati (10 000 file: ~800 → ~41 ms), vista piatta e preparazione delle copie su 8 cartelle insieme, stessi risultati; **albero**: → legge il ramo in background |
| 1.24 | **Tabella virtuale**: celle costruite solo per le righe disegnate; marcatura in una vista piatta di 200 000 file circa 8 ms invece di 400 |
| 1.23 | **Storico delle cartelle** per pannello (Alt+← / Alt+→, cursore restituito, archivi compresi, luoghi spariti segnalati e tolti); ricerca digitando in vista piatta 4 volte più veloce; buffer della copia portabile riusato (e finalmente usato) |
| 1.22 | **Cartelle ordinate per dimensione** (misura in background di tutte le cartelle, riordino man mano, cursore sul suo elemento; per nome e per data valeva già); **Ctrl+L** aggiorna tutto e ridisegna lo schermo |
| 1.21 | **Albero (Ctrl+T)** sotto le cartelle nascoste (cartelle nascoste sul percorso elencate, attenuate) e da percorsi con **nomi corti 8.3** (convertiti nei nomi lunghi); **CI** di nuovo verde: a capo LF con `.gitattributes` (build riproducibile anche da un clone su Windows), test indipendenti dalla cartella temporanea e senza data race |
| 1.20 | **Prestazioni**: ordinamento per indici con permutazione sul posto (200 000 voci per nome 145 → 62 ms, per dimensione 126 → 47 ms, stesso ordine, nessuna memoria in più); testo delle righe di pannelli e albero senza l'espressione regolare di `tview.Escape` per i nomi senza `[` (render di 20 000 righe 27 → 22 ms); misure su Windows |
| 1.19 | **Riquadro delle operazioni** in basso con **coda**: copia, spostamento e incolla una alla volta mentre i pannelli restano utilizzabili, domande alla partenza; **F8** sul riquadro (Pause/Resume, Cancel, Remove); conferma all'uscita con operazioni; colori **multimediali verdi e programmi rossi**; **versione** nel riepilogo Ctrl+F2; **niente build ARM64** |
| 1.18 | **Cursore sul primo elemento** entrando in una cartella e chiudendo vista piatta e albero (risalendo resta sulla cartella lasciata); **doppio clic = Invio**; **Ctrl+R** iniziali maiuscole (spazio `_` `-`, resto ed estensione invariati, anteprima, nomi esistenti saltati); **nomi doppi in vista piatta** con domanda Skip/Overwrite invece del rifiuto; **Ctrl+U** scambia i pannelli; **Pause/Resume** in copia, spostamento e incolla |
| 1.17 | **Prestazioni**: preparazione di copia/spostamento in un solo percorso (stat per file dimezzate su Linux, azzerate su Windows), misura delle cartelle 3 alla volta con ridisegni raggruppati, ordinamento 3,7× più veloce, totali per fotogramma 3× più veloci; benchmark in `bench_test.go`; **barra dei tasti** con `C+` al posto di `Ctrl+` |
| 1.16 | **Appunti di gofm**: Ctrl+O copia, Ctrl+I taglia, Ctrl+P incolla nella cartella del pannello attivo; **Ctrl+W** esce (F10 non fa più nulla); Ctrl+K ripropone l'ultimo prefisso della sessione; **clic destro** marca/smarca; **Shift+Canc** senza conferma (resta l'avviso per le sottocartelle) |
| 1.15 | **Barra di scorrimento** su pannelli e albero (solo se l'elenco non entra), cliccabile e trascinabile; **copia su sé stessi** saltabile elemento per elemento (Skip, Skip all, Cancel) anche per le cartelle dentro sé stesse; **selezione con Shift+frecce** e Shift+PgUp/PgDn/Home/End; file di contesto anche in `docs/contesto-chat.md` |
| 1.14 | **Vista ad albero (Ctrl+T)**: albero delle cartelle a sinistra, contenuto della cartella evidenziata a destra (dopo 150 ms), → ← per aprire e chiudere, uscita con entrambi i pannelli sulla cartella evidenziata; **prefisso ai nomi (Ctrl+K)** con anteprima, nomi esistenti saltati ed elencati |
| 1.13 | **Programma portatile**: `gofm.ini` e `state.json` accanto a `gofm.exe` (nulla salvato se la cartella non è scrivibile; nessuna migrazione da `%APPDATA%`); **file di impostazioni `gofm.ini`** commentato (editor, schema, icone, nascosti, ordinamento, pulsante predefinito e modalità della cancellazione, anche per le unità di rete), riletto con Alt+R; **domanda Merge/Cancel** per le cartelle omonime in copia, spostamento ed estrazione; **pulsante predefinito = cancella** nelle conferme di Canc (impostabile); icona anche a **32 e 48 px** |
| 1.12 | **Tasti**: Ctrl+A seleziona tutto / inverte (tolti `*` e Alt+A), **F4** editor esterno (Notepad o `GOFM_EDITOR`), F8 non cancella più (solo Canc), ricerca **Alt+F7**, filtro **Ctrl+F7**, riepilogo **Ctrl+F2** con tutti i tasti, **Alt+D** inverte l'ordinamento con freccia ↑/↓ nel titolo, **Ctrl+F9** tre schemi di colori (navy, dark, light); **barra dei tasti** per priorità secondo la larghezza, senza F2 F3 F5 F7 F10, **cliccabile**; **conflitti file per file** in copia/spostamento (Skip, Skip all, Overwrite, Overwrite all, Cancel), anche dentro le cartelle unite; **cancellazione definitiva** sulle unità di rete; **icone ed etichette per tipo di unità** (locale, rete, rimovibile/USB, CD/DVD) |
| 1.11 | **Compilatore aggiornato a Go 1.27.3**, fissato in `go.mod` e nei workflow (la 1.10 era stata compilata con Go 1.24.0); **metadati di Windows** negli eseguibili (versione, manifest *asInvoker*, icona) con go-winres; note di rilascio con compilatore, commit e SHA-256; README con verifica dei download e avvisi degli antivirus; verificata la riproducibilità degli eseguibili della 1.10 segnalati da Defender |
| 1.10 | Correzione: chiudendo una finestra aperta dal pannello destro il focus passava al sinistro (visibile con Ctrl+B); **seconda conferma di F8** per cartelle con sottocartelle (elenco dei nomi, `Cancel` predefinito); **Alt+F1** riepilogo dei tasti non presenti nella barra; **F12 per nome, dimensione e data** (±2 s; selezionata la copia più recente, entrambe se stessa data e dimensione diversa); **Release su GitHub** con pacchetto compilato e SHA-256 (`release.yml`, `scripts/build-release.sh`); regola di lavoro sugli aggiornamenti a ogni versione; nel repository i file della 1.9 che mancavano |
| 1.9 | **Icone per tipo di file** davanti ai nomi (una per famiglia di colori, più cartella, file generico, `..`, unità, share): glifi Nerd Font, oppure simboli semplici con **Alt+I** (ricordato in `state.json`); colore della famiglia anche sui selezionati, colore del cursore sulla riga del cursore attivo; cartelle senza prefisso `\`; profilo Windows Terminal con **Cascadia Mono NF** e controllo del font nello script |
| 1.8 | Unità su **Shift+lettera** (lettera maiuscola; ricerca digitando con le minuscole); vista piatta su **Ctrl+B**; bordo inferiore con file e dimensione della cartella e spazio libero compatto (` 12 files 3.4 MB │ 28.5G free (11%) `) |
| 1.7 | Memoria delle cartelle (`%APPDATA%\gofm\state.json`, ripristino con timeout); spazio libero sul bordo inferiore di ogni pannello; vista piatta su Alt+D (copia/sposta nella stessa cartella con controllo dei nomi doppi); elenco unità spostato su Alt+V; repository open source: licenza MIT (rives), note di terze parti, CHANGELOG, CI, `go.mod`/`go.sum` standard |
| 1.6 | Totale ricorsivo nella colonna dimensione delle cartelle selezionate; colori per tipo di file (giallo riservato alla selezione); cursore sul file seguente dopo spostamento/cancellazione; totale della selezione sul bordo del pannello; `*` seleziona tutto / niente; cursore a trattino basso lampeggiante; barra di stato a colonne fisse; tema blu scuro; profilo Windows Terminal con Cascadia Mono e script di installazione; aggiornamento automatico con le notifiche del sistema |
| 1.5 | Copia ottimizzata per la rete: `CopyFileExW` su Windows (delega della copia dove supportata, I/O senza cache per file ≥ 256 MB, percorsi lunghi), motore condiviso da tutta la selezione con 4 copie in parallelo e un solo file ≥ 64 MB alla volta; spostamenti che rinominano subito ciò che possono e copiano il resto in un unico lotto |
| 1.4 | F12 confronta le due cartelle per nome e seleziona da entrambi i lati i file presenti da una sola parte; aiuto (F1) eliminato |
| 1.3 | Ctrl+→ / Ctrl+← per specchiare il percorso nel pannello opposto; F5/F6 (ed estrazione con F5 dentro un archivio) senza campo destinazione, verso la cartella dell'altro pannello; totale cumulativo della selezione con misura ricorsiva in background delle cartelle |
| 1.2 | UNC ed elenco share, Ctrl+lettera per le unità con memoria dell'ultima cartella, comandi su Alt+lettera, ricerca digitando, barra di avanzamento con velocità e tempo residuo, date compatte, colonna nome adattiva, navigazione dentro ZIP/7z con estrazione selettiva |

---

## 13. Prompt per rigenerare il programma

Il prompt seguente è autosufficiente: incollato a un assistente di programmazione con accesso a Go, dovrebbe produrre un programma equivalente alla versione 1.30. Le stringhe dell'interfaccia sono indicate testualmente.

````text
Crea "gofm", un file manager a doppio pannello per il terminale di Windows, in Go (go.mod:
"go 1.24.0" e "toolchain go1.27.3"; le release si compilano con Go 1.27.3),
compilabile in un unico gofm.exe (GOOS=windows, amd64, senza CGO) con
github.com/rivo/tview v0.42 e github.com/gdamore/tcell/v2 v2.13, golang.org/x/sys/windows,
golang.org/x/text (charmap CP437/850/852/858/866 e Windows1252, unicode UTF-16),
github.com/rivo/uniseg e github.com/bodgit/sevenzip v1.6 (7z in sola lettura).
Interfaccia interamente in INGLESE. Deve compilare e girare anche su Linux per i test
(file sys_windows.go e sys_other.go con build tag). Scrivi test unitari per tutta la
logica portabile. Versione "1.30".

AVVIO: gofm [left_folder] [right_folder]; -h/--help//? stampa
"gofm 1.30 — usage: gofm [left_folder] [right_folder]". Argomento non valido -> cartella corrente.
Un argomento \\server apre l'elenco share.
MEMORIA (state.go): stato JSON {version:1, left, right, active "left"|"right", driveDirs
{lettera: cartella}, basicIcons bool omitempty, colorScheme "dark"|"light" omitempty} in state.json NELLA CARTELLA DELL'ESEGUIBILE
(os.Executable + EvalSymlinks; GOFM_STATE lo sostituisce), mai scritto se quella cartella non
è scrivibile (prova: os.CreateTemp e Remove, calcolata una volta con sync.OnceValues);
nessuna migrazione dal vecchio %APPDATA%\gofm\state.json;
scritto in modo atomico (tmp + rename) alla fine di ogni load(), a ogni Alt+I e Ctrl+F9 e
all'uscita, solo se cambiato (basicIcons e colorScheme compresi), mai durante la costruzione iniziale.
IMPOSTAZIONI (config.go): gofm.ini nella stessa cartella (GOFM_CONFIG lo sostituisce),
scritto dall'utente; se manca e la cartella è scrivibile gofm lo crea con un testo
interamente commentato (CRLF; intestazione "# gofm settings (version 1.13)" con sintassi,
regola di Alt+R e posizione dei file; per ogni chiave un blocco di commenti con valori,
predefinito ed esempi e la riga "#chiave = predefinito") e non lo riscrive mai. Sintassi:
"chiave = valore", righe vuote/#/;/[sezione] ignorate, BOM e \r tolti, chiavi e valori senza
maiuscole, valore tutto tra una coppia di virgolette -> virgolette tolte, "chiave =" = non
impostata. Chiavi: editor (testo), colorScheme navy|dark|light, icons nerd|basic, showHidden
yes|no (anche true/false, on/off, 1/0), sortBy name|size|date, deleteDefault delete|cancel,
networkDelete permanent|off, networkDeleteDefault delete|cancel (predefiniti delete,
permanent, delete). Problemi "line N: expected key = value" / "line N: unknown setting \"x\""
/ "line N: <chiave> must be a or b": riga ignorata; avviso nella barra di stato "gofm.ini
<primo problema>[ (and N more problems)]: ignored". All'avvio: colorScheme e icons, se
impostati, prevalgono su state.json; showHidden e sortBy (senso naturale) nei due pannelli
prima della prima lettura. Se la cartella non è scrivibile avviso "The gofm folder is
read-only: settings and folders are not saved" (i file già presenti si leggono). Alt+R, prima
di rileggere i pannelli, rilegge gofm.ini (ricreandolo se manca) e applica SOLO le chiavi il
cui valore è cambiato nel file rispetto all'ultima lettura e che hanno un valore (schema con
recolor, icone, nascosti e ordinamento nei due pannelli); avviso "Settings reloaded from
gofm.ini" se qualcosa è cambiato. All'avvio, prima degli argomenti (che
vincono): "" (unità) e \\server ripristinati come sono; una cartella è controllata con
os.Stat in goroutine e timeout di 3 s (timeout -> cartella corrente; inesistente e locale
-> primo padre esistente; altrimenti cartella corrente); pannello attivo e memoria per unità
ripristinati.

SCHEMI DI COLORI (theme.go, tutti RGB): struct scheme {name, background, panelBorder,
activeBorder, title, text, dim, folder, marked, cursorBg, cursorFg, cursorOffBg, cursorOffFg,
contrastBg, barBg, keyFg, keyBg, noticeFg, noticeBg, label, err, families [7]}; tre schemi
(nell'ordine dei campi):
navy (principale) #0A1946 #5A6E9A #FFE14D #FFFFFF #D5DEEE #7F8FB4 #FFFFFF #FFE14D #2AB3C8 #06122E
  #2B3F6E #FFFFFF #1E3A78 #06122E #06122E #2AB3C8 #06122E #56D4DD #8FD3FF #FF7B72,
  famiglie #FF79C6 #FF6B6B #C792EA #79C0FF #5AF78E #4EE6C8 #9AA3B5;
dark #1E1E1E #707070 #FFE14D #FFFFFF #D4D4D4 #8C8C8C #FFFFFF #FFE14D #5FA8E8 #111111 #3C3C3C
  #FFFFFF #333333 #121212 #111111 #5FA8E8 #111111 #7FD1C7 #9CDCFE #F48771, famiglie come navy;
light #F6F8FA #808994 #0969DA #1F2328 #1F2328 #636C76 #000000 #986800 #0969DA #FFFFFF #D8DEE4
  #1F2328 #E6EAEF #E6EAEF #FFFFFF #0969DA #FFFFFF #0969DA #0550AE #B42318,
  famiglie #BF3989 #D80838 #8250DF #0550AE #1A7F37 #0E7C86 #57606A.
applyScheme(i) (anche da init(), e in newFM PRIMA di creare le primitive con lo schema salvato)
imposta le variabili col*, i colori di fileTypes e tview.Styles (PrimitiveBackground =
background, ContrastBackground = contrastBg, MoreContrastBackground = cursorOffBg, Border e
Graphics = panelBorder, Title = title, PrimaryText = text, SecondaryText = label, TertiaryText
= noticeBg, InverseText = background, ContrastSecondaryText = activeBorder). CTRL+F9 passa allo
schema successivo, FM.recolor() reimposta lo sfondo di pages, layout, pannelli (e il colore
del titolo), barra di stato e barra tasti e ridisegna; avviso "Colours: <nome> — Ctrl+F9 for
the next scheme"; salva lo stato. I colori nei tag di tview sono generati (tagColor).
Colori per estensione (senza maiuscole): archivi, programmi/script, immagini, documenti,
audio/video, codice/config/log, sistema/supporto (.dll .sys .bak .tmp .old .dat .db .lnk);
cartelle colore folder grassetto, altri colore text, nascosti dim. Il colore MARKED grassetto è
RISERVATO ai selezionati (prevale su tutto). Test per OGNI schema: famiglie >=120 dal colore di
selezione e >=60 tra loro in RGB; contrasto WCAG >= 4,5 per testo, titoli, cartelle,
selezione, etichette, testo dei cursori, delle barre, dei tasti, degli avvisi, delle finestre
ed errori; >= 3 per bordi, colonne secondarie, icone e selezione sul cursore inattivo.
Cursore di testo: prima di ogni draw screen.SetCursorStyle(
tcell.CursorStyleBlinkingUnderline).
LAYOUT: due pannelli affiancati (tview.Table selezionabile per riga, bordo, titolo a
sinistra), sotto una barra di stato e una barra tasti. Pannello attivo: bordo activeBorder,
riga cursore cursorBg/cursorFg; inattivo: bordo panelBorder, riga cursore
cursorOffBg/cursorOffFg. Sul bordo superiore, a destra (stessa riga del percorso, che si accorcia per
fargli posto), in giallo: " N selected · <dimensione> · M files " + " · counting…" se una
cartella è in misurazione; nascosto se il pannello è troppo stretto.
Mouse attivo. Titolo = percorso (tagliato a sinistra con "…" se lungo) + "  [filter: X,
sort: name|size|date ↑|↓, hidden shown]" (sort sempre presente).
Colonne: marca (1: "*" se marcato, altrimenti spazio), icona (1), nome (si espande),
dimensione (9, a destra), data (11). tview separa le colonne con uno spazio: il nome va
troncato a larghezza_interna-4-9-11-2 (min 6) misurando in celle
con uniseg; se l'estensione è <=6 celle e c'è spazio (w>=ext+4) mantienila: "testa….ext",
altrimenti "…" finale. Ricalcola quando cambia la larghezza: incapsula la Table in un tipo
con Draw() che confronta la larghezza interna con l'ultima e ridisegna le righe.
Riga: nome senza prefissi (nessun "\" davanti alle cartelle); link con " ~".
ICONE (icons.go): tipi kindFile, kindArchive, kindProgram, kindImage, kindDocument,
kindMedia, kindCode, kindSystem, kindFolder, kindUp, kindDrive, kindShare; ogni famiglia di
theme.go porta il suo tipo (struct {kind, color, exts}); entryKind: isUp > isDrive > isShare
> isDir > famiglia dell'estensione > kindFile. Glifi Nerd Font (predefiniti) nello stesso
ordine: U+F016 U+F1C6 U+F120 U+F1C5 U+F0F6 U+F144 U+F1C9 U+F013 U+F07B U+F062 U+F0A0
U+F233; simboli semplici (codepage 437): · ▒ ♦ ☼ ¶ ♫ § ◘ ► ↑ ■ ≡. Colore dell'icona: colore
della famiglia ANCHE se l'elemento è marcato; colore folder per cartelle/../unità/share; dim
se nascosto; #D5DEEE per gli altri file. Riga del cursore: tview ricolora tutta la riga con
il selectedStyle della tabella; prima di ogni Draw imposta il SelectedStyle della SOLA cella
icona della riga del cursore: pannello attivo sfondo cursorBg testo cursorFg, inattivo
sfondo cursorOffBg testo = colore dell'icona. Alt+I alterna glifi/simboli, ridisegna i pannelli,
avviso "Icons: basic symbols — Alt+I for Nerd Font icons" oppure "Icons: Nerd Font (needs
e.g. Cascadia Mono NF) — Alt+I for basic symbols", salva lo stato. Colonna dimensione: "UP" per "..", per le unità "LOCAL"/"NETWORK"/"REMOVABLE"/"CD/DVD", "SHARE"; cartella
"<DIR>" ma, se SELEZIONATA, il suo totale ricorsivo ("…" durante la misurazione); file:
dimensione leggibile (B, KB, MB… base 1024, una cifra decimale).
Data: "02/01 15:04" se dell'anno corrente, altrimenti "02/01/2006"; vuota se sconosciuta.
Colori: vedi SCHEMI; tutta la riga usa il colore dell'elemento. Ordinamento (entryCmp a tre vie; entryLess = entryCmp < 0): ".."
in cima, cartelle prima, poi per tipo (nome senza maiuscole | dimensione | data) nel senso del
pannello (sortAsc), a parità per nome A→Z. Per dimensione le cartelle usano entry.dsize, il
totale ricorsivo misurato (-1 se non ancora misurato): con l'ordinamento per dimensione su una
cartella su disco o in un archivio (non unità, share, vista piatta) TUTTE le cartelle vengono
misurate come le marcate (ensureSize, 3 alla volta), colonna "…" poi il totale; all'arrivo di
un totale resortSoon (un riordino per raffica) riordina p.entries senza rileggere, cursore
sullo stesso nome, scorrimento conservato; smarcare non annulla la misura; lasciando
l'ordinamento per dimensione le misure delle cartelle non marcate si annullano e si dimenticano. ALT+O cambia tipo nome→dimensione→data e riparte
dal senso naturale (nome crescente, dimensione e data decrescenti); ALT+D inverte il senso;
freccia ↑ crescente, ↓ decrescente.
Barra di stato (statusbar.go, Box con Draw che legge lo stato corrente; sfondo barBg,
margine di 1 cella): colonne FISSE a destra "%9s │ %-16s │ %-4s │ %11s" = dimensione
(file; cartella "<DIR>" o totale se selezionata e misurata) │ data "02/01/2006 15:04" │
attributi RHSA │ "N items"; colonna NOME che prende il resto (truncateName, estensione
conservata), "nome — commento" per le share, vuota su "..". Prima del nome, durante la
ricerca digitando, badge " Search: <testo> " (testo cursorFg su marked) + "no match" in err.
Dopo F12, Ctrl+B, Alt+I, Ctrl+F9 o F4 un avviso (noticeFg su noticeBg) sostituisce tutta la riga fino al tasto
successivo. Il totale della selezione NON sta qui (sta sul bordo del pannello).
BARRA TASTI (keybar.go): primitiva keyBar (Box) che disegna, con 1 cella di margine e uno
spazio dopo ogni voce, tasto (keyFg su keyBg) + etichetta (text su barBg) per le voci in
ordine di priorità finché entrano (alla prima che non entra si ferma): F4 Edit, F6 Move,
Del Delete, F9 Zip, F12 Compare, F8 Queue, Ctrl+A Select, Ctrl+C Copy, Ctrl+X Cut, Ctrl+V Paste, Ctrl+T Tree, Ctrl+K Prefix, Ctrl+R Caps, Ctrl+U Swap, Ctrl+B Flat, Alt+F7 Find, Ctrl+F7 Filter,
Alt+U Extract, Alt+V Drives, Ctrl+F2 Keys, Alt+O Sort, Alt+D Reverse, Alt+H Hidden, Ctrl+F9
Colours, Alt+I Icons, Ctrl+L Refresh, Shift+X Drive X:, Alt+L Go to. MAI F2, F3, F5, F7 (F10 non fa nulla). Ogni voce ha
una funzione che costruisce l'evento del tasto (tcell.NewEventKey); MouseHandler: clic
sinistro su una voce -> FM.keys(evento), senza spostare il focus; Shift+X non è cliccabile.

TASTI (cattura a livello di Application, solo quando la pagina in primo piano è "main"):
- Alt+← / Alt+→ (KeyLeft/KeyRight con ModAlt, senza Ctrl): STORICO DELLE CARTELLE del
  pannello attivo (history.go). Ogni pannello ha hist []histLoc{dir, arch, inner, sel},
  histPos, histNav; alla fine di ogni load riuscito noteLocation(prevSel) (prevSel = nome
  sotto il cursore nell'elenco di prima): stesso luogo della voce corrente (samePath, o
  archivio+cartella interna) -> niente; altrimenti sel della voce lasciata = prevSel, voci in
  avanti scartate, nuovo luogo in fondo, massimo 100 voci. goHistory(±1): agli estremi avviso
  "History: no previous folder" / "History: no next folder"; altrimenti sel della voce
  corrente = nome sotto il cursore, histNav = true, openLoc (tryChdir(dir, sel); per un
  archivio: stat, openArchive, cartella interna esistente, tryChdir alla cartella che lo
  contiene, archivio aperto su inner con il cursore su sel), histNav = false. Errore: voce
  tolta, pannello fermo, finestra " History " "It no longer exists:" (os.ErrNotExist) o "It
  cannot be opened:" + luogo + errore + "It has been removed from the history.". Solo per la
  sessione. Nell'albero: avviso dell'albero. Nel riepilogo: "Alt+← / Alt+→".
- Ctrl+→ SOLO nel pannello sinistro / Ctrl+← SOLO nel pannello destro (KeyRight/KeyLeft con
  ModCtrl, controllati prima di Ctrl+lettera): l'altro pannello va nello stesso luogo, con il
  cursore sull'elemento omonimo se esiste; se il pannello è dentro un archivio, l'altro apre
  lo stesso archivio alla stessa cartella interna. Nella direzione opposta: consuma il tasto e
  non fare nulla. Il focus resta dov'è.
- SHIFT+lettera = vai all'unità: tcell consegna Shift+D come KeyRune 'D' senza modificatori
  (indistinguibile dal Blocco Maiuscole), quindi ogni rune 'A'..'Z' ASCII senza Ctrl/Alt va
  all'unità (ultima cartella su quell'unità se esiste, altrimenti radice; "Drive X: does
  not exist."; fuori da Windows "Shift+<letter> switches drive on Windows only.\nType
  lower-case letters to search by name."). Le minuscole e gli altri caratteri (anche "*")
  vanno alla ricerca digitando.
- Ctrl+lettera: CTRL+B = vista piatta; CTRL+A = se nulla è marcato marca tutti gli elementi
  elencati (file e cartelle, mai "..", unità, share) e avvia la misura delle cartelle,
  altrimenti inverte la marcatura; CTRL+T = vista ad albero; CTRL+K = prefisso; CTRL+R = iniziali maiuscole; CTRL+U = scambio dei pannelli; CTRL+L (anche dall'albero e dal riquadro; con una finestra aperta solo Application.Sync) = aggiornamento completo: reloadSettings, albero rifatto, resetSizes e diskAt azzerato nei due pannelli, rilettura, recolor, avviso "Refreshed: folders, settings and screen" (se non c'è già un errore di gofm.ini), Application.Sync; CTRL+C e CTRL+O copiano, CTRL+X e CTRL+I tagliano negli appunti, CTRL+V e CTRL+P incollano; CTRL+W esce; le altre non fanno nulla (Ctrl+C non deve chiudere l'app: con una finestra aperta restituisci una copia dell'evento, perché tview si ferma con Ctrl+C solo sull'evento originale). Riconosci DUE codifiche di tcell: KeyCtrlA..Z con ModCtrl, e
  Key('A'..'Z') con ModCtrl (win32-input-mode di Windows Terminal). Escludi Ctrl+Alt (AltGr).
- Tasti funzione con Ctrl/Alt (KeyF1..KeyF64 con ModCtrl e/o ModAlt), controllati PRIMA dei
  tasti funzione semplici: ALT+F7 ricerca, CTRL+F7 filtro, CTRL+F2 riepilogo dei tasti,
  CTRL+F9 schema di colori successivo; ogni altra combinazione non fa nulla.
- Alt+lettera (KeyRune+ModAlt senza Ctrl): U estrai, L vai a percorso, V elenco unità
  (cursore sull'unità corrente), R aggiorna e rilegge gofm.ini, O tipo di ordinamento, D inverte il senso, H
  nascosti, E stesso luogo nell'altro pannello (anche dentro un archivio), I icone (Nerd Font
  <-> simboli), Q esci. Alt+S, Alt+F, Alt+A non fanno nulla.
- Lettere semplici = ricerca digitando: si accumula il testo (ricomincia dopo 1,5 s di
  inattività); salta alla prima voce (esclusa "..") che INIZIA con il testo, altrimenti che
  lo CONTIENE, senza maiuscole; se nessuna corrisponde ignora il carattere e mostra
  "no match". Backspace toglie un carattere (con il testo vuoto = padre). Spazio marca e
  scende, ma durante una ricerca attiva aggiunge uno spazio. Esc: termina la ricerca, poi
  toglie il filtro, poi le marcature. Ogni altro tasto termina la ricerca; cambiare pannello
  la azzera.
- Tab/Shift+Tab cambia pannello. ← padre. → entra in cartella/unità/share/"..", su
  .zip/.7z su disco apre l'archivio, su altri file nulla. Invio come → per le cartelle,
  anteprima per i file nell'archivio, altrimenti apertura con ShellExecute "open"
  (xdg-open/open fuori da Windows; errore "Cannot open file:\n"). CLIC SUL PERCORSO (v1.27,
  title.go): clic sinistro sulla riga del bordo superiore di un pannello -> focus al pannello;
  colonna -> runa del titolo mostrato (dopo bordo e spazio, larghezze uniseg); con il percorso
  tagliato a sinistra la runa 0 è "…" -> Go to (Alt+L) con la cartella del pannello; altrimenti
  la parte del percorso che contiene la runa (unità C:\, \\server = elenco share, / su Unix;
  il separatore dopo un nome appartiene a quel nome) -> chdir(cartella, nome della cartella
  successiva); dentro un archivio anche la radice dell'archivio e le cartelle interne; cartella
  corrente e parentesi: nulla. SEPARATORE MOBILE (v1.27, split.go): la riga dei pannelli è un
  Flex con MouseHandler proprio; maniglia = bordo sinistro del lato destro, e bordo destro del
  lato sinistro se non mostra la barra di scorrimento; premuto -> trascinamento (il Flex tiene
  il mouse fino al rilascio), il lato destro comincia dove è il puntatore, almeno 34 colonne
  per lato, proporzione in millesimi (arrotondata per eccesso) solo per la sessione; doppio
  clic -> metà e metà; vale con l'albero e dopo Ctrl+U. DOPPIO CLIC su una riga
  (tview.MouseLeftDoubleClick) = Invio se la riga è quella del cursore, altrimenti sposta solo
  il cursore; il pannello prende il focus.
- CURSORE DOPO UN CARICAMENTO (firstRow): sul nome richiesto (esatto, altrimenti senza
  maiuscole, vince l'ultimo); senza nome o se non c'è, sulla prima voce dopo ".." (".." se è
  l'unica). Risalire passa il nome della cartella lasciata; chiudere vista piatta e albero
  usa il nome vuoto.
- Ins marca. TOTALE DELLA SELEZIONE: a ogni marcatura (Spazio, Ins, Ctrl+A) i file contano 1
  e la loro dimensione; ogni cartella marcata viene misurata ricorsivamente in una goroutine
  (solo file regolari, senza seguire link) con un opCtx annullabile, il risultato arriva con
  QueueUpdateDraw e viene accettato solo se la mappa path->*dirSize contiene ancora lo stesso
  oggetto. Smarcare annulla la misura. Dentro un archivio la misura è immediata, dalle voci in
  memoria. load() azzera e annulla le misure SOLO se il luogo è cambiato (chiave luogo:
cartella, oppure archivio|cartella interna) e poi misura i marcati rimasti; Alt+R azzera
sempre. Il risultato fa ridisegnare la riga e il totale sul bordo.
- RILETTURA (reload): ricorda elenco, riga e scorrimento; dopo load il cursore va sullo
  stesso nome se c'è, altrimenti sul primo elemento successivo dell'elenco vecchio ancora
  presente, altrimenti sul precedente più vicino; scorrimento ripristinato. Vale dopo
  copia/sposta/cestino, Alt+R e aggiornamento automatico.
- AGGIORNAMENTO AUTOMATICO (watch.go): fsnotify v1.8 (ReadDirectoryChangesW su Windows,
  funziona su SMB). Osserva le cartelle su disco mostrate dai DUE pannelli (non unità, share,
  archivi); syncWatches() dopo ogni load riallinea l'insieme (aggiunge/rimuove, una volta
  per cartella). Ogni evento segna dirty la cartella dell'evento e il percorso stesso; il
  primo avvia time.AfterFunc(max(400ms, 2×durata ultima lettura)); allo scadere, con
  QueueUpdateDraw, rilegge una volta ogni pannello la cui cartella è dirty. Errori del
  watcher -> rilegge entrambi. Se il watcher non si crea o Add fallisce: nessun messaggio,
  resta Alt+R.
- F1 non fa nulla. CTRL+F2: RIEPILOGO DI TUTTI I TASTI (help.go) in una TextView con
  bordo e colori dinamici, titolo " gofm <version> — Keys — Esc to close " (se l'altezza supera lo schermo:
  altezza = schermo, scorrevole, titolo " gofm <version> — Keys — ↑↓ to scroll, Esc to close "),
  prima riga "gofm <version>  https://github.com/rives1/goFm_src" (grassetto label) e una riga vuota, larghezza =
  riga più lunga + 4 (righe <= 76 celle); chiusura con Esc, Invio, F2, q. Sezioni (titolo nel
  colore di selezione grassetto, tasto nel colore label allineato): Navigation (↑ ↓ con PgUp
  PgDn Home End, →, ←, Backspace, Enter, Tab / Shift+Tab, Ctrl+→, Ctrl+←, Alt+E, Alt+L, Alt+V,
  Shift+letter, Mouse click, Click on the path, Drag the divider), Search and selection (a–z 0–9 …, Space / Ins, Ctrl+A, Esc,
  Alt+F7, Ctrl+F7), Files (F2, F3, F4, F5, F6, F7, Del, F9, Alt+U, F12), View (Ctrl+B, Alt+O,
  Alt+D, Alt+H, Alt+R, Ctrl+L, Alt+I, Ctrl+F9), Program (Ctrl+F2, Ctrl+W / Alt+Q). Un test verifica che
  ogni voce della barra tasti compaia nel riepilogo.
- ALBERO, LETTURA IN BACKGROUND (v1.25): → su un ramo mai letto -> loading = vero, marcatore
  "…", readTreeChildren in una goroutine (non modifica il nodo), poi sulla goroutine
  dell'interfaccia figli + loaded, ramo aperto se ha figli, cursore fermo (quiet); → durante
  la lettura ignorato; risultato scartato se l'albero è stato chiuso o il ramo letto da altro.
  PREPARAZIONE DELLE COPIE (v1.25): scanNode legge le cartelle con lo stesso fanout (8),
  totale e conflitti raccolti dopo in ordine di sorgente (collectPlan).
- ALBERO (tree.go, Ctrl+T): rifiutato (finestra "Tree") dentro un archivio ("The tree is not
  available inside an archive:\nleave it first (←)."), nella vista piatta ("…in the flat
  view:\nleave it first (Ctrl+B)."), nell'elenco unità e share ("The tree starts from a
  folder:\nopen a drive first (→ or Enter)." / "…open a share first…"). Radice =
  VolumeName+"\\" (o "/"), albero aperto fino alla cartella del pannello attivo, cursore su
  di essa; una Table propria (una cella per riga: 2 spazi per livello + marcatore
  U+F054 chiuso / U+F078 aperto, "+"/"-" con i simboli semplici, spazio se aperta senza
  sottocartelle + icona cartella + nome, colore delle cartelle, nascoste attenuate; titolo
  " Tree  <radice> " + "  [hidden shown]") al posto del pannello sinistro nel Flex; figli
  letti alla prima apertura (solo cartelle, link a cartelle con " ~", nascoste secondo
  showHidden del pannello sinistro, ordine per nome senza maiuscole). (v1.21) Le cartelle
  nascoste sul percorso della cartella aperta (pin = ultima cartella di reveal) sono sempre
  elencate, attenuate; un ramo già letto senza di esse viene riletto; il percorso passa prima
  per longName (Windows: GetLongPathName se contiene "~"; altrove invariato), così i nomi
  corti 8.3 arrivano ai nomi lunghi, anche nel pannello destro. Pannello destro sulla
  cartella; avviso "Tree: → ← open and close folders · Tab or Enter to the files · Ctrl+T
  back to two panels". Con il focus sull'albero: frecce/PgUp/PgDn/Home/End alla tabella; ad
  ogni cambio di riga un timer di 150 ms (un movimento più recente annulla il precedente,
  contatore di generazione) porta poi il pannello destro sulla cartella con tryChdir (errore
  solo nella barra di stato "Cannot open <nome>: <err>"); → apre un ramo chiuso o va alla
  prima sottocartella; ← chiude un ramo aperto o va al padre; Backspace padre; Invio/Tab
  aggiornamento immediato e focus a destra; Shift+lettera albero di quell'unità; Alt+H
  nascosti; Alt+R gofm.ini + rilettura (rami e cursore conservati); Alt+I, Ctrl+F9,
  Ctrl+F2, Ctrl+W, Alt+Q normali; ogni altro tasto solo l'avviso "Tree: Tab or Enter moves to
  the files on the right · Ctrl+T back to two panels". Con il focus a destra: tutto normale
  salvo F5, F6, F12 ed estrazione della selezione ("This needs the two panels:\nleave the
  tree view with Ctrl+T first."), destFolder senza destinazione; quando il pannello destro
  cambia cartella su disco l'albero la rivela, quando la rilegge l'albero rilegge quel ramo;
  Alt+E/Ctrl+← rivelano la sua cartella; Tab torna all'albero. Ctrl+T da qualunque lato:
  due pannelli, entrambi sulla cartella evidenziata. Non salvato; state.json registra come
  sinistra la cartella dell'albero; barra di stato con il percorso evidenziato.
- TABELLA VIRTUALE (v1.24, vtable.go): la tabella di ogni pannello usa Table.SetContent con un
  tipo panelContent (tview.TableContent + TableContentReadOnly): GetRowCount = voci,
  GetColumnCount = 5, GetCell costruisce le 5 celle di una riga alla prima richiesta (stesso
  testo e colori di sempre) e le tiene in una mappa riga -> celle, svuotata da render e oltre
  2 000 righe; lo stile selezionato dell'icona (cursore del pannello attivo / inattivo) si
  imposta a ogni GetCell. render non crea celle: salva larghezza del nome, simboli/Nerd Font,
  misura di tutte le cartelle, ora corrente, svuota la cache, limita il cursore, ripristina lo
  scorrimento, aggiorna il titolo.
- PRESTAZIONI: nome minuscolo (lname) calcolato una volta per voce per ordinamento e ricerca
  digitando; famiglia del file calcolata una volta per voce; totali di bordi e barra di stato
  (file e byte elencati, voci, selezionati con misura) calcolati una volta dopo ogni render o
  se cambia il numero di voci o di marcature, non a ogni fotogramma; misura delle cartelle
  selezionate con al massimo 3 percorsi insieme (semaforo, liberato prima di avvisare
  l'interfaccia) e un solo ridisegno per un gruppo di risultati. bench_test.go con i
  benchmark di ordinamento, render, fotogramma e preparazione della copia (v1.23 anche ricerca
  digitando in vista piatta e copia di file piccoli). (v1.23) jumpTo in vista piatta: base =
  filepath.Base del nome minuscolo già calcolato; copyFileGo: buffer da 1 MB da sync.Pool e
  destinazione avvolta in un tipo che nasconde ReadFrom (altrimenti io.CopyBuffer ignora il
  buffer); entryStyle, iconFor, iconColor ed entryKind ricevono *entry. (v1.20) sortEntries
  ordina un []int32 di indici con slices.SortStableFunc ed entryCmp, poi mette le voci al loro
  posto sul posto seguendo i cicli della permutazione (nessuno spostamento di voci intere
  durante l'ordinamento, nessuna seconda copia dell'elenco); il testo delle righe di pannelli
  e albero passa per escapeName: tview.Escape solo se contiene "[".
- BARRA DEI TASTI: "Ctrl+" scritto "C+" con la lettera minuscola (C+a, C+F7); il riepilogo
  Ctrl+F2 usa i nomi completi.
- BARRA DI SCORRIMENTO (scrollbar.go): dopo il disegno di pannelli e albero, se le righe n
  superano l'altezza interna h, "█" nel colore del bordo sulla colonna del bordo destro:
  lunghezza max(1, round(h*h/n)), inizio round(offset*(h-lunghezza)/(n-h)). MouseHandler di
  pannello e albero: tasto sinistro premuto sul bordo destro (righe interne, solo se c'è la
  barra) -> trascinamento; cursore alla riga round(y*(n-1)/(h-1)); i movimenti con il tasto
  premuto la aggiornano; il rilascio termina; il pannello prende il focus.
- SHIFT+MOVIMENTO: Shift (senza Ctrl/Alt) con ↑ ↓ PgUp PgDn Home End, prima degli altri
  tasti: destinazione come i tasti normali (pagina = altezza interna); con ↑/↓ inverte la
  marcatura della riga di partenza (anche al bordo) e si sposta; con gli altri inverte le
  righe dalla partenza esclusa la destinazione, più la destinazione se è la prima o l'ultima;
  "..", unità e share mai; cartelle misurate/annullate come con Spazio.
- APPUNTI (clipboard.go): Ctrl+O / Ctrl+I salvano i percorsi di targets() con flag taglio e
  avviso "<descr> copied — Ctrl+P pastes them into the folder of the active panel" / "<descr>
  cut — Ctrl+P moves them to the folder of the active panel". Ctrl+P: appunti vuoti -> avviso
  "Nothing to paste: copy with Ctrl+O or cut with Ctrl+I first"; fuori da una cartella su disco
  i messaggi di sola lettura; elementi spariti tolti (nessuno -> "The copied items no longer
  exist." e appunti vuoti); poi transfer(elementi, cartella del pannello attivo, taglio): la
  stessa funzione di F5/F6 con tutte le domande; dopo un taglio appunti vuoti. Funziona anche
  nel pannello destro dell'albero. v1.29: Ctrl+C/X/V = Ctrl+O/I/P (barra: Ctrl+C Copy, Ctrl+X
  Cut, Ctrl+V Paste); avvisi con "Ctrl+V" al posto di "Ctrl+P" e "Nothing to paste: copy with
  Ctrl+C or cut with Ctrl+X first". Interfaccia osClipboard {setFiles, files, seq, clear};
  su Windows (user32/kernel32) appunti di Windows come Esplora: CF_HDROP (DROPFILES di 20
  byte, fWide=1, percorsi UTF-16 con zero, zero finale) + "Preferred DropEffect" (5 copia,
  2 taglio), nessun testo; OpenClipboard con 20 tentativi da 10 ms; blocchi GlobalAlloc
  copiati con RtlMoveMemory. Se setFiles riesce l'avviso aggiunge " (or in Explorer)". Ctrl+V
  incolla i file degli appunti di Windows (anche copiati/tagliati in Esplora); se non ce ne
  sono la copia interna, salvo che fosse negli appunti e GetClipboardSequenceNumber sia
  cambiato (allora nulla). Dopo un taglio dagli appunti: clear se la sequenza non è cambiata.
  App.EnablePaste(true); radice = struct che incorpora *tview.Pages e ridefinisce
  PasteHandler: sulla pagina main -> keys(Ctrl+V), altrimenti il PasteHandler delle pagine.
  Ctrl+C con una finestra aperta: restituisci tcell.NewEventKey(stessi valori); (v1.30) se il
  focus è un InputField, Ctrl+C/X/V agiscono sul testo selezionato: TextArea interno (campo non
  esportato textArea, letto con reflect+unsafe) con SetClipboard(testo negli appunti di
  Windows CF_UNICODETEXT, prima riga degli appunti) e tasto restituito KeyCtrlQ / KeyCtrlX /
  KeyCtrlV. Nei test
  appunti finti impostati in TestMain (mai quelli reali). CTRL+U (swapPanels): con l'albero aperto "This needs the two
  panels:\nleave the tree view with Ctrl+T first."; altrimenti scambia i puntatori fm.left e
  fm.right (non il loro contenuto), ricostruisce il Flex dei pannelli, attiva il pannello che ora
  sta sul lato che era attivo, salva lo stato, avviso "Panels swapped — Ctrl+U to swap them
  back". CLIC DESTRO su una riga: inverte la marcatura (no "..",
  unità, share), cursore sulla riga, focus al pannello. SHIFT+CANC: come Canc senza la prima
  conferma (anche in rete), con il controllo delle sottocartelle.
- INIZIALI MAIUSCOLE (capitalize.go, Ctrl+R): titleWords = ToUpper sulla prima lettera e su
  ogni lettera dopo ' ', '_' o '-', il resto invariato; per i file estensione (filepath.Ext)
  invariata (".profile" non ha estensione), per le cartelle tutto il nome. Elementi =
  selectedNames(); nessun cambiamento -> avviso "Ctrl+R: the words of <descr> already start
  with capitals". Conferma "Capitalize the words of this name?" / "… of N names?" + righe
  "vecchio → nuovo" (max 6, poi "… and N more") + "N names already capitalized: left as they
  are." + "A name that already exists is skipped.", pulsanti Rename (predefinito) / Cancel.
  renameEach in runTask: salta i nomi invariati; nuovo nome esistente e os.SameFile falso ->
  saltato, vero (solo maiuscole) -> rinominato; poi afterRename (comune a Ctrl+K).
- PREFISSO (prefix.go, Ctrl+K): il campo propone l'ultimo prefisso usato nella sessione (non
  salvato). elementi = selezionati o quello sotto il cursore (no "..",
  unità, share), file e cartelle; fuori da una cartella su disco i messaggi di sola lettura.
  Finestra 76x14 " Add a prefix to <descrizione> ": campo "Prefix: " (caratteri \ / e, su
  Windows, : * ? " < > | non digitabili; se incollati "The prefix cannot contain …"), OK /
  Cancel, sotto l'anteprima attenuata "<nome> → <prefisso><nome>" per i primi 6 e "… and N
  more" (vuoto: "Type the text to put before the names.\nAn empty text cancels."). Vuoto =
  nulla. In background ("Adding \"<p>\" to …"): rinomina nella stessa cartella (vista piatta:
  la sottocartella resta); nuovo nome esistente (Lstat) = saltato. Dopo: nessuna selezione,
  cursore sull'elemento rinominato; se saltati, messaggio "Add prefix" "Renamed N of M
  items.\n\nNot renamed, because an item with the new name already exists:\n\n<nomi, max 8>",
  altrimenti avviso "Renamed N items".
- F4 EDITOR (editor.go): sul file sotto il cursore (cartella: "F4 edits files, not folders.";
  archivio: "Files inside an archive cannot be edited.\nExtract them first (F5 or Alt+U).";
  "..", unità, share: nulla). Comando da GOFM_EDITOR, altrimenti editor di gofm.ini, altrimenti notepad.exe (nessun
  predefinito fuori da Windows); editorCommand: programma tra virgolette + argomenti, oppure
  un percorso senza virgolette che esiste come file, oppure primo campo = programma; il file
  è l'ultimo argomento. exec.Command, Dir = cartella del file, su Windows CreationFlags
  DETACHED_PROCESS (0x8), Start, Process.Release (non attende). Avviso "Editing <nome> with
  <programma>"; errore "Cannot start the editor <prog>:\n<err>\n\nSet editor in gofm.ini
  (next to gofm.exe) to the path of a windowed editor."; comando vuoto "no editor: set editor
  in gofm.ini to the path of a windowed editor"; "editor command: missing closing quote".
- TIPI DI UNITÀ (drives.go, sys_windows.go): driveType locale/rete/rimovibile/ottica;
  GetDriveType (REMOTE, REMOVABLE, CDROM; FIXED = locale salvo bus USB 7, 1394 4, SD 0xC, MMC
  0xD letto con CreateFile("\\.\X:", accesso 0) + DeviceIoControl(0x002D1400, query di 12
  byte a zero, BusType all'offset 28 del descrittore) = rimovibile). Icone Nerd Font: locale
  U+F0A0, rete U+F0E8, rimovibile U+F287, CD/DVD U+F192; simboli ■ ≈ ▬ ○.
  isNetworkLocation: UNC oppure unità di tipo rete.
- F12 CONFRONTO (compareSides, pura e testata): solo FILE (mai cartelle, "..", unità, share),
  per nome (senza maiuscole su Windows), dimensione e data con tolleranza 2 s. In ciascun
  pannello sostituisce la selezione con: i file che mancano nell'altro; per i file presenti
  in entrambi, la copia modificata più di 2 s dopo (anche se la dimensione è diversa); se la
  data è uguale (±2 s) ma la dimensione no, il file in ENTRAMBI; data zero = mai più recente.
  Funziona su cartelle, share aperte, interno di archivi e vista piatta (percorsi relativi);
  con un elenco unità/share: "Both panels must show a folder (or the inside of an archive).".
  Esito in barra di stato (avviso, tutta la riga, fino al tasto successivo):
  "Compare: left N only here, M newer · right P only here, Q newer" + " · K same date,
  different size" se K > 0, oppure "Compare: same files on both sides (name, size, date ±2 s)".
- FINESTRE: closeModal memorizza fm.active PRIMA di pages.RemovePage (che rimette il focus
  sul primo elemento del layout, il pannello sinistro, rendendolo attivo) e, se non restano
  finestre, chiama setActive(active, true); altrimenti focus alla finestra sottostante.
- F2 rinomina, F3 anteprima, F4 editor, F5 copia (nell'archivio: estrai la
  selezione), F6 sposta (nell'archivio: "Archives are read-only here: use F5 to extract
  instead of moving."), F7 nuova cartella, Canc cancella (Shift+Canc senza la prima conferma), F9 zip, Ctrl+W esci (F10 nulla).
- Fuori da una cartella su disco: F2/F7/Canc/F9 mostrano "Archives are read-only here.\nUse F5
  or Alt+U to extract the selected items." / "Open a share first (→ or Enter)." /
  "Open a drive first (→ or Enter).".
Le operazioni agiscono sui marcati, altrimenti sull'elemento sotto il cursore (mai su
"..", unità, share).

FINESTRE: pila di pagine con il focus memorizzato per ciascuna; chiudendone una il focus
torna alla precedente o al pannello. Messaggi: tview.Modal "OK" con titolo. Conferme:
Modal con pulsanti. Richiesta di testo: Form 76x7 con InputField e "OK"/"Cancel";
ATTENZIONE: con Invio esegui l'azione con `go app.QueueUpdateDraw(accept)` e una guardia
contro la doppia esecuzione, perché il Form sposta il focus dopo il DoneFunc. Passa SEMPRE
il testo derivato da nomi di file per tview.Escape (Modal, etichette, celle), altrimenti
"[x].txt" diventa un tag di colore.

COPIA/SPOSTA: NESSUN campo destinazione: si parte subito verso la cartella mostrata
dall'altro pannello; se l'altro pannello non è una cartella su disco (unità, share, archivio)
mostra "The destination is the other panel:\nopen a folder on disk there first." (titolo
Copy/Move). Ogni elemento va dentro con lo stesso nome. Se la cartella è sparita:
"Destination folder does not exist:\n" e ricarica l'altro pannello. Blocco: "An item of a different type with the same name
already exists:\n". COPIA SU SÉ STESSI (non più blocchi): per ogni elemento con
origine = destinazione ("The source and the destination are the same:") o cartella che
finirebbe dentro sé stessa ("This folder would go inside itself:") una domanda "<motivo> (i of
n)\n\n<percorso>\n\nIt cannot be copied onto itself.\nSkip it and go on with the others?"
(moved per F6) con Skip (predefinito) / Skip all / Cancel (Esc = Cancel: annulla tutto); se
non resta nulla avviso "Copy: nothing to do, every item was skipped". CARTELLE OMONIME: se per elementi che sono cartelle (Lstat) la destinazione
esiste già come cartella, una sola domanda "A folder with the same name already exists in\n
<dest>:\n\n<nomi, max 8, poi … and N more>\n\nMerge the contents? Files that exist in both
are asked about one by one.\nCancel stops the whole operation." (per più cartelle "N folders
with the same name already exist in\n<dest>:"), pulsanti Merge (predefinito) / Cancel: Cancel
o Esc annullano tutto (vale per F5 e F6). Poi il lavoro in background. Fase "Reading the
folders…" (scan.go): UN SOLO percorso per coppia (Lstat di origine e destinazione al primo
livello; spostamento verso nome libero sulla stessa unità non letto: sarà rinominato); per
ogni cartella ReadDir della sorgente e, se la cartella esiste nella destinazione, UNA ReadDir
della destinazione in una mappa per nome (minuscole su Windows), informazioni dei figli da
DirEntry.Info() (nessuna stat per file); somma dei file regolari, dimensione per coppia, e
i FILE che esistono già nella destinazione (al primo livello e dentro le cartelle che si
uniscono), in ordine di sorgente; l'albero letto (nodi con info, info della destinazione,
figli) viene passato al motore, che non rilegge nulla (legge solo ciò che scan non ha letto)
e crea le cartelle nuove con Mkdir (MkdirAll solo se fallisce), quelle esistenti no. per ciascuno, in ordine, askSync (QueueUpdateDraw + canale)
mostra "A file with this name already exists (i of n):\n\n<percorso relativo alla
destinazione>\n\nNew:      <dim> · <gg/mm/aaaa hh:mm>[ (newer)]\nExisting: <dim> · <data>[ (newer)]"
(newer = più recente di oltre 2 s) con i pulsanti Skip (primo = predefinito), Skip all,
Overwrite, Overwrite all, Cancel; resolveConflicts si ferma alla prima risposta "all", che
decide i restanti; Cancel/Esc annulla tutto prima di copiare. I file da saltare vanno in
opCtx.skip: il motore non li copia e aggiunge la loro dimensione ai byte; tutto il resto va a UN SOLO motore
di copia condiviso dall'intera selezione (copy.go): un visitatore percorre gli elementi in
ordine, crea le cartelle (MkdirAll perm|0700; date delle cartelle applicate alla fine, dalla
più interna) e accoda i file (canale da 64) a 4 lavoratori; un gettone unico permette un solo
file >= 64 MB in copia alla volta. Ogni file è associato all'elemento di primo livello;
errori raccolti con mutex; con annullamento i lavoratori scartano la coda. Il singolo file è
copiato da una variabile copyOneFile = copyFileNative (sostituibile nei test): su Windows
CopyFileExW (vedi sotto), altrove buffer da 1 MB + cancelReader, perm|0200, Chtimes; file
parziale rimosso in caso di errore. Symlink ricreato oppure, se non si può e punta a un file,
copiato il contenuto ("link not copied: %w"); junction verso cartelle saltate ("folder link
(junction) skipped"); altri tipi "unsupported file type". Spostamento: per ogni elemento che
non sia una fusione di cartelle prova os.Rename (istantaneo, aggiunge la sua dimensione ai
byte); gli altri vanno nel motore di copia condiviso e, dopo, l'origine di CIASCUN elemento
viene eliminata SOLO se tutti i suoi file sono stati copiati senza errori né annullamento
("source NOT deleted because the copy is incomplete"; "copied, but could not delete the
source: %w"); un file di primo livello saltato non si muove; se un elemento ha file saltati,
removeExcept cancella dalla sorgente tutto tranne quei file e le cartelle che li contengono.
Alla fine azzera i marcati e ricarica i pannelli.
COPYFILEEX (sys_windows.go): CopyFileExW(longPath(src), longPath(dst), callback, id, NULL,
flags) con COPY_FILE_NO_BUFFERING (0x1000) per file >= 256 MB. longPath: percorso assoluto
con prefisso \\?\ (o \\?\UNC\ per le share). Callback LPPROGRESS_ROUTINE creato UNA volta
con syscall.NewCallback, 9 parametri uintptr; lpData = id verso lo stato della copia in una
sync.Map (fino a 4 copie in parallelo); aggiunge ai byte la differenza di
TotalBytesTransferred; restituisce PROGRESS_CANCEL (1) se annullato, altrimenti 0. Ritorno 0
= errore; ERROR_REQUEST_ABORTED (1235) o annullamento = annullato; a successo completa i byte
mancanti. Niente COPY_FILE_FAIL_IF_EXISTS (la scelta Overwrite/Skip è già fatta).
RINOMINA "New name: ": vieta \ / . .. e su Windows : * ? " < > |; nome esistente vietato
salvo cambio solo di maiuscole. NUOVA CARTELLA "Name: " con MkdirAll, cursore sul primo
segmento.
CANCELLAZIONE (Canc; F8 non cancella): se isNetworkLocation(cartella) -> "Delete \"nome\"
PERMANENTLY?\n\nThis is a network drive: the Recycle Bin is not used,\nthe deleted items
cannot be restored." con Delete / Cancel, poi deleteAll in background ("Deleting
N items permanently"): removeTree = os.RemoveAll e, se fallisce, Chmod di tutto l'albero
(0666 file, 0777 cartelle, senza seguire link) e nuovo RemoveAll; seconda conferma come sotto
con "They will be deleted PERMANENTLY with everything inside them." e "Delete permanently".
Altrimenti CESTINO: "Move \"nome\" to the Recycle Bin?" Yes/No. Poi, in una goroutine, cerca fra gli
elementi le cartelle vere (os.Lstat, niente link) con almeno una sottocartella (ReadDir a
blocchi di 256, stop alla prima): se ce ne sono, seconda conferma "WARNING: this folder
contains subfolders:" / "WARNING: N folders contain subfolders:", i nomi (max 8, poi "… and N
more"), "They will go to the Recycle Bin with everything inside them.", pulsanti "Move to
Recycle Bin" e "Cancel"; altrimenti procede. In tutte queste conferme il pulsante che cancella
è il primo; quello selezionato all'apertura (Modal.SetFocus) è il primo con
deleteDefault/networkDeleteDefault = delete (predefinito), il secondo con cancel. Con
networkDelete = off, Canc su un'unità di rete mostra solo "Deleting on network drives is turned
off\n(networkDelete = off in gofm.ini)." Un'unica chiamata SHFileOperationW
(FO_DELETE, flag ALLOWUNDO|NOCONFIRMATION|SILENT|NOERRORUI|WANTNUKEWARNING, pFrom con
percorsi assoluti UTF-16 terminati da zero più uno zero finale, struttura a 64 bit;
rifiuta i 32 bit), fase "Waiting for Windows…", in una goroutine con LockOSThread. Fuori
da Windows: cestino freedesktop semplificato.
ZIP (F9): "Archive: " = <altro pannello>\<nome senza estensione | nome cartella>.zip,
aggiungi .zip se manca; se esiste "The archive already exists:\n…\nReplace it?"
Replace/Cancel. Deflate per i file, Store per le cartelle (con "/"), nomi relativi con "/",
escludi l'archivio stesso, salta i link ("link not added to the archive"), rimuovi lo zip
in caso di errore o annullamento.

ARCHIVI: interfaccia unica openArchive -> voci {name,isDir,isLink,size,mod,mode,open()}.
ZIP: decodifica i nomi NonUTF8 non validi con la codepage OEM (GetOEMCP: 850/852/858/866,
altrimenti 437). 7z: "archive is password-protected (not supported)" se ReadError.Encrypted
o se l'errore contiene "password". Nomi normalizzati: \->/, senza / iniziale o finale.
Navigazione: le voci figlie di una cartella interna, con le cartelle implicite ricostruite
dai prefissi. (v1.26) Totali ricorsivi delle cartelle (file, byte) calcolati una volta per
archivio alla prima richiesta, aggiungendo ogni file a ogni cartella sopra di lui; indice
nome -> voce alla prima richiesta (primo dei doppioni); filtro della selezione da estrarre con
un insieme (nome e cartelle sopra di lui); cartelle create una volta durante l'estrazione;
Alt+U legge l'archivio una volta per radice unica e cartelle di primo livello. Estrazione completa (Alt+U su un file su disco): destinazione predefinita =
altro pannello se tutte le voci stanno sotto un'unica radice, altrimenti
<altro pannello>\<nome archivio>; prima la domanda Merge/Cancel (testo come in copia, seguito
"You will then be asked about existing files.") se esistono la destinazione stessa (non vuota e
diversa dalla cartella dell'altro pannello) o, dentro di essa, cartelle con il nome delle
cartelle di primo livello dell'archivio (archiveTopFolders, senza maiuscole); poi, se la
destinazione non è vuota: "The destination folder is not empty.\nWhat about files that already
exist?" Overwrite/Skip existing/Cancel.
Estrazione della selezione (F5/Alt+U dentro l'archivio): NESSUN campo destinazione, subito
nella cartella dell'altro pannello (stesso messaggio di copia/sposta, titolo "Extract", se non
è una cartella su disco), ogni elemento sotto il proprio nome base (come una copia); prima
Merge/Cancel per le cartelle della selezione già presenti, poi "N items already exist at the
destination.\nWhat about files that already exist?" Overwrite/Skip existing/Cancel. Comune: protezione Zip Slip ("unsafe path, skipped"), link saltati ("symbolic
link in archive skipped"), file esistenti senza Overwrite saltati ma conteggiati
nell'avanzamento, perm|0200 (0644 di default), Chtimes, file parziali rimossi, interrompi
dopo un errore di password, totale = somma delle dimensioni non compresse selezionate.
Messaggio senza archivio sotto il cursore: "Put the cursor on a .zip or .7z file\n(or press
→ to browse it and pick files).".

AVANZAMENTO: runTask(titolo, fn, fatto) apre un riquadro 72x12
" Working " (TextView + Form con pulsante "Cancel", anche Esc -> testo "Cancelling…") per le
operazioni fuori coda. Copia, spostamento e incolla usano la CODA (sotto): Pause alterna
opCtx.paused e diventa "Resume"; waitIfPaused (attesa a passi di 100 ms, esce con
l'annullamento) nei lavoratori prima di ogni file, nel Reader della copia, nella callback di
CopyFileExW, prima delle rinomine dello spostamento e in scanNode; in pausa la riga della
velocità è "<fatto> of <totale> · PAUSED — press Resume to go on" (sotto la fase, se c'è) e i
campioni della velocità vengono azzerati e non raccolti. Contatori atomici: total,
bytes (incrementati da un Reader che verifica anche l'annullamento), files, cur, phase.
Ticker da 250 ms con QueueUpdateDraw: con phase -> titolo+fase; senza total ->
"N files processed" + file; altrimenti barra di 60 caratteri █/░ + " NN%",
"X of Y · S/s · m:ss left" (oppure "estimating time left…", "finishing…") e file corrente
troncato a sinistra a 66 caratteri. Velocità = Δbyte/Δt sui campioni degli ultimi 5 s,
richiede almeno 0,75 s. Tempo h:mm:ss se >= 1 ora. Alla fine: chiudi, ricarica i pannelli,
callback, errori: nessuno+annullato -> "Cancelled"/"Operation cancelled."; altrimenti
"Errors"/"N errors:" con al massimo 12 righe "percorso: errore" + "… and N more errors".
CODA (queue.go, v1.19): F5, F6 e Ctrl+P non aprono finestre di avanzamento; transfer mette in
coda un job (id, titolo "<Copy|Move> <describe> → <dest>", stato queued/asking/running, start,
opCtx, misuratore, cancel, canale stopped). Marcature e misure tolte subito; Ctrl+P dopo un
taglio svuota subito gli appunti. Con altri job prima: avviso "Queued: <titolo> (N before it)
— F8 shows the operations". Il primo job parte (stato asking) sulla goroutine dell'interfaccia:
controlli e domande di sempre in quel momento; ogni uscita chiama finish (idempotente: toglie
il job, chiude stopped, fa partire il successivo). run avvia il lavoro in una goroutine
(fase "Waiting for your answer…" durante le domande dei file esistenti); alla fine refreshAll,
callback, avviso "Done: <titolo>" o "Cancelled: <titolo>" oppure la finestra degli errori.
Uno alla volta, in ordine. RIQUADRO in fm.root tra pannelli e barra di stato, solo con job,
bordo " Operations — F8" (+ " (N waiting, ↑↓ to see them)") doppio e colore attivo con il focus,
altezza 2+3+min(max(attese,1),3)+1: 3 righe del job in corso ("▶ <titolo>" [+ " — PAUSED"],
barra + "X of Y · S/s · m:ss left" o "PAUSED — Resume to go on" o la fase, file corrente;
durante i controlli "waiting for your answer (or checking the folders)…"), Table delle attese
("N. <titolo>  queued" o "No other operations queued"), Form con "Pause"/"Resume", "Cancel",
"Remove" (la selezionata). Ticker 250 ms solo con il riquadro visibile. F8: senza job avviso
"F8: no operations are running or queued", altrimenti focus alla lista (con attese) o ai
pulsanti; nel riquadro F8/Esc tornano al pannello attivo, Tab/Shift+Tab tra lista e pulsanti,
Ctrl+F2, Ctrl+W e Alt+Q funzionano; una finestra aperta dal riquadro gli rende il focus.
ORDINE DELLA CODA (v1.28): pulsanti anche "Up", "Down", "Run now" (dopo Remove); nella lista
Shift+↑/↓ = Up/Down (scambio fra le attese, scelta che segue; in cima "Already the next one: Run
now (Ctrl+Enter) starts it now", in fondo "Already the last one") e Ctrl+Enter = Run now: se la
prima è ancora alle domande/controlli -> "Run now: wait until “<titolo>” has started (it is
checking the folders or asking)"; altrimenti opCtx.suspended = vero sulla prima (waitIfPaused
attende con paused o suspended), la scelta va in testa, la sospesa subito dopo, "Running now:
<titolo> — suspended: <titolo>". startNext: prima sospesa -> riprende (campioni azzerati).
Lista: "N. <titolo> — queued" / "— suspended at NN%" (", paused") / "— cancelling…". Una
sospesa fa la domanda sui file presenti solo quando riprende (waitIfPaused prima della domanda).
Remove su una sospesa: annullata, esce quando si è fermata.
USCITA con job: "An operation is running:\nquit anyway? It is cancelled." (o "N operations
running or queued:\nquit anyway? The running one is cancelled."), Cancel predefinito / Quit:
annulla tutte le operazioni partite (anche sospese), scarta le altre, attende al massimo 5 s in
tutto, esce.

PERCORSI DIGITATI (expandPath): togli virgolette e spazi; ~ -> home; %VAR% -> env; fuori
da Windows $VAR e Clean; su Windows gli UNC si normalizzano a mano (NON filepath.Clean, che
rovina "\\server"); "D:" -> "D:\"; poi Clean. Alt+L "Go to", etichetta
`Path (also \\server or \\server\share): `: \\server -> elenco share; percorso relativo
risolto sulla cartella corrente; cartella -> apri; file -> apri la sua cartella e seleziona
il file; in caso di errore su un UNC aggiungi "If the share needs a password, connect it
once with \"net use \\\\server\\share\" or in Explorer, then retry.".
FILTRO Ctrl+F7 "Show only (text or *.ext, empty = all): ": con * ? [ usa filepath.Match in
minuscolo, altrimenti "contiene".
RICERCA Alt+F7 (solo su disco, altrimenti "Search works in folders on disk.\nUse Ctrl+F7 to
filter the current list."): Form " Find files in <dir> " con "Name (text or *.ext): ",
"Containing text (optional): ", checkbox "Include hidden: ", pulsanti Find/Cancel, Invio
nei campi avvia. WalkDir, salta i nascosti (e le loro cartelle) se non richiesti, ignora
gli errori, contenuto a blocchi da 256 KB con sovrapposizione senza maiuscole, massimo 2000
(v1.25: visita in sequenza, candidati numerati letti da 4 goroutine con buffer propri riusati,
minuscolo ASCII senza allocazioni altrimenti bytes.ToLower, stop quando le corrispondenze
sono >= 2000, poi ordinamento per numero e taglio: stessi risultati di una ricerca sequenziale),
avanzamento "N found — <dir>". Lista " N results — Enter to go there, Esc to close ";
Invio porta il pannello sul file (attiva i nascosti se serve); "No results.".
ANTEPRIMA F3 (TextView a tutto schermo, colori dinamici disattivati, scorrevole, Esc/F3/q
chiude, titolo " nome — Esc/F3 to close "): intestazione "Path       : / Type       :
(File|Folder|Link → dest) / Size       : X (N bytes) / Modified   : 2006-01-02 15:04:05 /
Created    : (Windows) / Attributes : RHSA   (R=read-only H=hidden S=system A=archive)" +
60 "─". Cartella: "Calculating contents…" poi in modo asincrono "Contains: N files,
N folders\nTotal size: …". Archivio: "<ZIP|7z> archive: N entries, X uncompressed" +
massimo 1000 righe "%10s  2006-01-02 15:04  nome". File: massimo 512 KB; BOM UTF-16 ->
decodifica; NUL nei primi 8 KB -> "Binary file — first 512 bytes:" + dump esadecimale
(offset, 16 byte, ASCII); UTF-8 (togli BOM, CRLF->LF; se troncato scarta l'ultimo carattere
multibyte incompleto); altrimenti Windows-1252; "(empty file)"; "… preview truncated at X
of Y". Voce di archivio: "Archive    : / Entry      : / Size       : / Modified   :" +
contenuto con le stesse regole; cartella dell'archivio: numero di file e dimensione.

PROFILO WINDOWS TERMINAL (windows-terminal/): fragment gofm-terminal-profile.json con un
profilo "gofm" (guid fisso, commandline %LOCALAPPDATA%\Programs\gofm\gofm.exe,
startingDirectory %USERPROFILE%, font "Cascadia Mono NF" 11, colorScheme "gofm Navy",
cursorShape "underscore", useAcrylic false) e lo schema "gofm Navy" (background #0A1946,
foreground #D5DEEE, 16 colori coerenti con il tema); install-gofm.ps1 [-AddToPath] copia
gofm.exe (sempre; su PROCESSOR_ARCHITECTURE o PROCESSOR_ARCHITEW6432 = ARM64 stampa in giallo
"This PC has an ARM processor: gofm.exe is an x64 program and runs through the x64 emulation of
Windows 11 (Windows 10 on ARM cannot run it).") in
%LOCALAPPDATA%\Programs\gofm, il fragment in %LOCALAPPDATA%\Microsoft\Windows Terminal\
Fragments\gofm\gofm.json e, a richiesta, la cartella nel PATH utente; nessun privilegio
di amministratore. Lo script controlla anche se esiste CascadiaMonoNF* in %WINDIR%\Fonts o
%LOCALAPPDATA%\Microsoft\Windows\Fonts e, se manca, stampa in giallo dove scaricarlo e il
suggerimento di Alt+I (non installa font).
VISTA PIATTA (flat.go, Ctrl+B): solo in cartelle su disco ("The flat view works in folders
on disk."). Costruita con runTask ("Flat view of <dir>", annullabile) da flatScan (v1.25:
ReadDir per cartella, sottocartelle lette da fino a 8 goroutine con un fanout che esegue nel
chiamante quando i posti sono pieni, parti riunite nell'ordine di WalkDir): visita
ricorsiva, solo FILE con nome relativo alla radice, cartelle attraversate ma non elencate,
link/junction non seguiti e link a cartelle non elencati, nascosti (attributo o ".") esclusi
con il loro contenuto salvo Alt+H, errori ignorati, limite 200000 (variabile
maxFlatEntries; titolo "flat view, first 200000"). Avviso "Flat view: N files in <dir> and
its subfolders — Ctrl+B to go back". Titolo "[flat view]" (+ ", updating…" durante una
rilettura). Ctrl+B di nuovo: esce con il cursore sul primo elemento. Ogni chdir e l'apertura di un archivio escono dalla vista piatta (ripristinata se
chdir fallisce). fullPath = dir + nome relativo, quindi tutte le operazioni funzionano;
F5/F6 mettono ogni file DIRETTAMENTE nella destinazione (Base del nome); se più
destinazioni coincidono (normPath), resolveDuplicates in una goroutine con askSync: il primo
è "scelto", per ogni altro "Selected files with the same name (i of n):\n\n<nome>\n\nChosen:
<rel> · <dim> · <data>\nThis one: <rel> · <dim> · <data>[ (newer)]\n\nSkip keeps the chosen
file; Overwrite takes this one instead." (rel = relativo alla cartella comune) con i pulsanti
dei conflitti; Skip tiene lo scelto, Overwrite lo sostituisce, gli "all" decidono il resto,
Cancel/Esc annulla; poi transferPairs con le coppie rimaste; F2 mostra solo il nome e rinomina nella stessa
sottocartella aggiornando la voce; F12 confronta i percorsi relativi; la ricerca digitando
confronta l'inizio del NOME del file, poi il percorso. reload() in vista piatta: usa la
lista in memoria e avvia rescanFlat in background (annulla la precedente; all'arrivo, se la
vista e la radice sono le stesse, applica con nextSurvivor e scorrimento conservato). Le
notifiche osservano solo la radice.
SPAZIO LIBERO: diskSpace (Windows GetDiskFreeSpaceExW con "\" finale, spazio disponibile
all'utente; altrove statfs Bavail/Blocks). updateDisk() alla fine di ogni load(): per
cartelle su disco e archivi (cartella che lo contiene); goroutine, una per pannello, la
stessa cartella non prima di 2 s; se nel frattempo il pannello si è spostato, rimisura.
BORDO INFERIORE, a destra, colore #D5DEEE: " <N> files <dimensione> │ <libero compatto>
free (<pct>%) ", es. " 12 files 3.4 MB │ 28.5G free (11%) "; i file sono quelli ELENCATI
(non le cartelle, nessun calcolo ricorsivo; vista piatta: tutti quelli elencati; archivio:
cartella interna); compatto = humanSize senza spazio né "B" (28.5G, 900.0K, 512); se non
entra in larghezza-4 togli prima lo spazio libero, poi i file; negli elenchi unità/share solo
lo spazio (se noto).
ELENCO UNITÀ: Alt+V.
ARCHITETTURA FILE: main.go (FM, tasti, finestre, runTask, azioni, confronto, expandPath),
theme.go, icons.go, help.go, keybar.go, editor.go, config.go, tree.go, prefix.go, capitalize.go, scrollbar.go, clipboard.go, scan.go, drives.go, statusbar.go, watch.go, copy.go, flat.go, state.go,
panel.go (Panel, luoghi, rendering, navigazione, marcatura, jumpTo), ops.go (opCtx,
percorsi, copia/sposta/zip/ricerca), archive.go (ZIP/7z, estrazione, albero, anteprima
voci), preview.go, unc.go (regole Windows/UNC in pura logica di stringhe, driveLetter),
sys_windows.go (unità, attributi, data di creazione, ShellExecute, Cestino, OEM CP,
NetShareEnum con SHARE_INFO_1 a 64 bit e NetApiBufferFree; errore "cannot list shares of
%s: %w"), sys_other.go (stub e cestino freedesktop).
TEST: copia/fusione/rinomina, zip andata e ritorno con accenti, skip/overwrite, zip che non
contiene sé stesso, Zip Slip, 7z solid con accenti, radice singola/multipla, 7z cifrato,
albero e estrazione selettiva su 7z e zip (progresso = totale), ricerca nome/contenuto/ago a
cavallo dei blocchi, decodifica UTF-16/1252/binari, uncParts/normalizeUNC/windowsParent,
Ctrl+lettera nelle due codifiche e Backspace/Tab/Invio non confusi, AltGr, Alt+lettera,
driveKey (solo A-Z), bottomLabel/compactSize,
troncamento (estensione, CJK), date compatte, velocità/ETA (50% a 10 MB/s -> "0:05 left"),
formatDuration, nextSurvivor, layoutStatus, distanza dei colori, refreshDelay, flatScan,
duplicateTargets, stato salvato/riletto, restoreDir, diskSpace/diskLabel; icone (larghezza 1
cella, nessun doppione, una per famiglia, entryKind, colore, contrasto WCAG, layout della
riga, SelectedStyle del cursore, basicIcons salvato); per OGNI schema i test dei colori e del
contrasto; tipi di unità; ordinamento nei due sensi; tasti nuovi e tolti con un FM reale;
barra tasti (priorità, larghezza, clic simulati); cambio di schema e salvataggio;
editorCommand e F4 con uno script come editor; conflitti annidati in copia e spostamento
(Skip/Overwrite, file saltati rimasti nella sorgente), resolveConflicts; cancellazione
definitiva di file di sola lettura; scan (conflitti, dimensioni, albero riusato, rinomina non letta), stesso ordinamento della
versione precedente (anche per l'ordinamento per indici della v1.20, su 5 000 voci con chiavi uguali; escapeName uguale a tview.Escape), albero sotto una cartella nascosta e con
nomi corti 8.3 (v1.21; i test che aprono l'albero usano una cartella temporanea senza
antenati nascosti), totali in cache, misura limitata delle cartelle, barra abbreviata;
applicazione in esecuzione su schermo simulato (runUI) per appunti,
Shift+Canc, ultimo prefisso; tasti di uscita; clic destro; firstRow e cursore sul primo
elemento, doppio clic, iniziali maiuscole (casi, stesso file, finestra), nomi doppi in vista
piatta, Ctrl+U, pausa (motore, lettore, testo, pulsante); barra (calcolo, schermo simulato, clic e trascinamento),
Shift+movimento, copia su sé stessi; albero (apertura, chiusura, rifiuti, ritardo di 150 ms con
timer sostituibile, pannello che segue e albero che segue, uscita), prefisso (anteprima,
nomi saltati, vista piatta, caratteri non digitabili); gofm.ini (sintassi, testo creato, avvio, Alt+R che applica
solo i cambiamenti), file accanto all'eseguibile e cartella di sola lettura (appDirInfo
sostituibile nei test, TestMain con GOFM_CONFIG temporaneo), pulsante predefinito di Canc,
domanda Merge/Cancel con F5/F6 reali, archiveTopFolders, dimensioni delle icone; compareSides (tutti i casi della tabella,
2 s, 1 ora, data zero), foldersWithSubfolders/subfolderWarning, riepilogo senza tasti della
barra, focus che resta sul pannello attivo dopo la chiusura di finestre (newFM reale); i test che
dipendono da Linux (cestino freedesktop, socket Unix, symlink senza privilegi) si saltano
o tollerano Windows. Fixture 7z generate con py7zr (single.7z, multi.7z, secret.7z con
password "pw").
Compila: GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" (nessuna build ARM64). Consegna
gofm.exe, la cartella windows-terminal, README in inglese e sorgenti come
repository open source: LICENSE MIT "Copyright (c) 2026 rives", THIRD_PARTY_NOTICES.md
(tabella e testi completi delle licenze delle dipendenze e della libreria standard Go),
CHANGELOG.md, .gitignore, .github/workflows/ci.yml (sui rami e le pull request: go mod
verify, vet, test su windows-latest e ubuntu-latest, -race su Linux, pacchetto come artifact),
.github/workflows/release.yml (al push di un tag v*: verifiche, bash scripts/build-release.sh
"$GITHUB_REF_NAME", gh release create con zip e .sha256, note da dist/release-notes.md,
permissions contents: write; in entrambi i workflow env GO_VERSION '1.27.3' e
GOTOOLCHAIN local, setup-go con go-version: ${{ env.GO_VERSION }}), scripts/build-release.sh
(versione da main.go, controllo tag = v<versione>, sezione nel CHANGELOG e go env GOVERSION
uguale al toolchain di go.mod; risorse Windows con "go tool go-winres make --arch
amd64 --product-version <v> --file-version <v>" da winres/winres.json, .syso
cancellati alla fine e ignorati da git; build x64, dist/gofm-<v>-windows.zip con
cartella gofm-<v>/ contenente l'exe, README, CHANGELOG, LICENSE, THIRD_PARTY_NOTICES e
windows-terminal/, file .sha256, note di rilascio con compilatore, commit e SHA-256 degli
exe). RISORSE WINDOWS (winres/winres.json): manifest identity "rives.gofm", execution-level
"as invoker", ui-access false, auto-elevate false, long-path-aware true, minimum-os win10;
versione con ProductName gofm, CompanyName rives, FileDescription "gofm - dual-pane file
manager", InternalName gofm, OriginalFilename gofm.exe, LegalCopyright "Copyright (c) 2026
rives", Comments "Open source (MIT): https://github.com/rives1/goFm_src"; icona originale a
due pannelli (bordo sinistro #FFE14D, destro #5A6E9A, righe nei colori delle famiglie, sfondo
#0A1946) a 256, 48, 32 e 16 px; 32 e 48 disegnate a pixel da scripts/make-small-icons.py
(Pillow), per Esplora risorse nelle viste medie e grandi. go.mod: "tool github.com/tc-hib/go-winres" (v0.3.3). docs/,
third_party/go4/README.md; go.mod senza replace tranne go4.org => ./third_party/go4.
````
