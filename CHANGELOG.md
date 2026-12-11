# Changelog

All notable changes to gofm. Versions follow the order in which features were added.

## 1.30 — 2026-12-11

- **Text in the fields of the dialogs** (Rename, Go to, Find, …): select part of the text with Shift+arrows or the mouse, then **Ctrl+C** copies it and **Ctrl+X** cuts it to Windows' clipboard, so it can be pasted in any program; **Ctrl+V** pastes text from Windows' clipboard (one line). Before, the field kept its own clipboard, with Ctrl+Q.

## 1.29 — 2026-12-11

- **Ctrl+C, Ctrl+X, Ctrl+V**: copy, cut and paste files and folders with the usual Windows keys. Ctrl+O, Ctrl+I and Ctrl+P keep working and do the same; the key bar and the key summary (Ctrl+F2) show the new keys.
- **Windows' clipboard, shared with Explorer**: items copied or cut in gofm can be pasted in Explorer or on the desktop, and files copied or cut in Explorer are pasted by gofm (a cut is a move, and the clipboard is emptied after it, as in Explorer). Copying something else afterwards replaces them. When Windows' clipboard is busy, gofm keeps its own copy.
- Windows Terminal and the console keep Ctrl+V for pasting: gofm now receives their paste and takes it as Ctrl+V on the panels (the files come from the clipboard, not from the pasted text). In a dialog a paste inserts the text into the field.
- Ctrl+C in a dialog no longer closes gofm (it could in the classic console).

## 1.28 — 2026-12-10

- **Order of the operations queue**: in the operations pane (F8) the waiting copies, moves and pastes can be reordered. **Up** / **Down** (or **Shift+↑/↓** in the list) move the chosen operation; **Run now** (or **Ctrl+Enter**) moves it to the front and starts it at once: the operation that was running is **suspended** immediately — also in the middle of a file — and put right after it, and it goes on from where it stopped when its turn comes back. Several operations can be suspended at the same time; the list shows them as *suspended at N%*. A suspended operation asks its questions (files that already exist) only when it runs again.
- Remove on a suspended operation cancels it (its half-written file is removed); quitting cancels the suspended operations too.
- While the running operation is still checking the folders or asking its questions, Run now waits (a message says so).

## 1.27 — 2026-12-07

- **Click on the path** in the top border of a panel to go to that folder; the cursor lands on the folder you came from. Works inside archives too (folders of the archive, the archive root, the folders above it). The current folder and the part in brackets do nothing; on a path cut on the left, a click on `…` opens *Go to* (Alt+L) with the whole path.
- **Movable divider**: drag the border between the two panels with the mouse to resize them; a double click puts it back in the middle. Each side keeps at least 34 columns; the width follows a resized window, works with the tree and Ctrl+U, and lasts until gofm is closed. When the left panel shows a scroll bar its right border stays the scroll bar, and the left border of the right panel is the handle.
- The key summary (Ctrl+F2) lists both.

## 1.26 — 2026-12-07

Faster with large archives, same behaviour. Measured on Linux with a ZIP of 200 000 files in 200 folders (new benchmarks in `bench_test.go`):

- **Folder totals inside an archive** are computed once, in one pass, the first time they are needed, instead of going through every entry for each folder. Sorting the root of the archive by size (every folder measured, 1.22): **about 1.2 s → about 20 ms** the first time, then about 8 ms. Marked folders and F3 on a folder use the same totals.
- **Extracting the marked items** (F5 inside an archive): each entry is checked against the marked items through a set instead of one comparison per item; with the 200 folders marked, choosing what to extract goes from about 290 ms to about 21 ms. During the extraction each folder is created once, instead of being checked again for every file (one call to the system less per file, a round trip on a share).
- **Alt+U** reads the archive once to propose the destination and find the folders already there, instead of twice (the extraction itself reads it again, as before).
- Opening an archive and moving between its folders were already fast enough (about 80 ms to open, a few ms per folder) and are unchanged.

## 1.25 — 2026-12-07

Faster on large trees and network shares, same results.

- **Search for a text** (Alt+F7, *Containing text*): up to 4 files are read at the same time, and the buffers are reused from file to file instead of being allocated for every file and every chunk. 10 000 small files on a local disk: about 800 ms → **about 40 ms**, memory allocated 2.7 GB → 9 MB. The results and their order are the same as before.
- **Flat view** (Ctrl+B) and **preparation of copies and moves**: up to 8 folders are read at the same time. On a network share every folder listing is a round trip, and now several are on the way at once; on a local disk the gain is smaller (10 000 files in 200 folders: about 26 → 20 ms for the flat view, 29 → 21 ms for the preparation of a copy, measured on a 2-core machine). The list and the files that already exist at the destination (asked in the same order) are the same as before. When a flat view reaches its limit of 200 000 files, which files make the cut can differ from before.
- **Tree** (Ctrl+T): → on a folder never opened reads its subfolders in the background: the branch shows `…` meanwhile and gofm keeps answering (before, a slow share froze the program until the folder was read). When the read ends the branch opens; the cursor stays where it is by then.

## 1.24 — 2026-12-07

Faster with large listings, same behaviour.

- **Virtual table**: a panel no longer builds the cells of every row each time something changes; it builds only the rows on screen, when they are drawn. Marking an item (Space, Ins, Shift+arrows, right click) in a flat view of 200 000 files, with the redraw that follows, takes about **8 ms instead of about 400 ms**, and allocates 0.2 MB instead of 357 MB (measured on Linux with `BenchmarkMarkAndDraw200k`). The same gain applies to every redraw of the rows: automatic refresh, folder totals arriving, sort, filter, colour scheme, icons.

## 1.23 — 2026-12-07

- **Folder history**: each panel remembers the folders it has shown during the session, like a web browser. **Alt+←** goes back, **Alt+→** forward, and the cursor returns to the item it was on; a new move after going back drops the folders ahead. Folders inside archives are included (the archive is opened again). If a folder no longer exists (or cannot be opened), a message says so, the folder is removed from the history and the panel stays where it is. At the ends of the history the status bar says *no previous* / *no next folder*. The history is not kept after quitting (at most 100 folders per panel). In the tree Alt+←/→ do nothing.
- **Faster quick search in the flat view**: typing a letter in a flat view of 200 000 files takes about 7 ms instead of 31 ms, with almost no memory allocated (the file name is taken from the lower-case path already kept with each entry).
- **Portable copy** (used on Linux and macOS, not on Windows, which copies with `CopyFileExW`): the 1 MB buffer is reused from file to file and actually used — until now each file allocated 1 MB that the copy never touched, copying 32 KB at a time. 200 small files: 216 MB → 0.2 MB allocated.
- Colours and icons of the rows are computed from the entry in place instead of a copy of it (no measurable change: the time of a full redraw goes to building the table cells, which the next version addresses).

## 1.22 — 2026-12-07

- **Folders sorted by size**: with the size sort (Alt+O) every folder is measured in the background (its files and subfolders, at most three folders at a time) and takes its place among the folders by its total; the size column shows the total (`…` while measuring) and the folders move into place as the totals arrive, with the cursor staying on its item. Folders are still listed before files, and by name and by date they already followed the active sort. Leaving the size sort stops the measurements. Inside an archive the totals are known at once; drive and share lists and the flat view (files only) are not measured. Before, every folder counted as size 0 and stayed in name order.
- **Ctrl+L** refreshes everything and redraws the whole screen: re-reads `gofm.ini`, both panels (or the tree and the right panel), the folder totals and the free space, then repaints the terminal from scratch (useful when the screen is garbled by another program or a resize). Marks, cursor and scroll position are kept, and copies in the queue go on. It works from the panels, the tree and the operations pane; with a dialog open it only repaints. Also in the key bar (`C+l Refresh`) and in the summary (Ctrl+F2).

## 1.21 — 2026-11-11

- **Tree view (Ctrl+T) under hidden folders**: opening the tree from a folder under a hidden one (e.g. inside `AppData`) now reaches that folder. The hidden folders on the way are listed, dimmed like every hidden folder, even when hidden files are not shown; the other hidden folders still follow Alt+H. Before, the tree stopped at the last visible folder (the user folder) and the right panel moved there.
- **Tree view and 8.3 short names**: a folder whose path is written with short names (`C:\PROGRA~1\...`) opens the tree down to it under the long names, and the right panel shows the long names too. Before, the tree stopped at the last folder whose name matched.
- **Tests and CI**: the automatic tests pass again on GitHub (they had failed since 1.15, while the release builds were fine): files are checked out with LF line endings (`.gitattributes`), so a build from a Windows clone is reproducible too, and the tests no longer depend on the temporary folder of the machine.

## 1.20 — 2026-11-11

Faster with large listings, same behaviour. Measured on Windows (Ryzen 9 9900X) with the benchmarks in `bench_test.go`:

- **Sorting** moves indexes instead of whole entries, then puts each entry in its place once: 200 000 names 145 → 62 ms, by size 126 → 47 ms, with no extra memory. The order is exactly the same as before (checked by a test).
- **Building the rows** of a panel or of the tree skips the colour-tag escaping for names without `[` (nearly all of them): 20 000 rows 27 → 22 ms, 60 000 fewer allocations. This is the work done after every mark (Ins, Space, Ctrl+A) and every automatic refresh.

## 1.19 — 2026-11-05

- **Operations pane and queue**: copies, moves and pastes (F5, F6, Ctrl+P) no longer open a progress window. They run in a pane at the bottom of the window, under the two panels (which get shorter), so you can keep browsing and start other operations meanwhile. A new copy, move or paste waits in a **queue** and starts when the previous one ends, one at a time; its questions (conflicts, folders to merge, items copied onto themselves) are asked when its turn comes. The pane shows the running operation (bar, bytes, speed, time left, current file) and up to 3 waiting ones; it closes by itself when the queue is empty.
- **F8** moves the focus to the pane (F8 or Esc goes back to the panels): **Pause**/*Resume* and **Cancel** act on the running operation, **Remove** takes the selected waiting one out of the queue; ↑↓ choose in the list, Tab moves to the buttons. The mouse works on the buttons too. Ctrl+F2 and quitting still work from the pane.
- **Quitting** with operations running or queued asks first (*Cancel* is the default); *Quit* cancels the running one and drops the queue.
- Marks are cleared as soon as an operation is queued, so you can mark the next items at once; Ctrl+P after a cut empties the clipboard at once.
- **Colours**: audio/video files are now **green** and programs **red** (the two colours were swapped).
- The key summary (Ctrl+F2) shows the **version** of gofm in its title and first line.
- **No ARM build any more**: the package contains only `gofm.exe` (x64). Windows 11 on ARM runs it through its x64 emulation; the install script says so on an ARM PC.

## 1.18 — 2026-11-02

- **Cursor on the first item**: entering a folder, a drive or an archive, closing the flat view or the tree view puts the cursor on the first item instead of `..` (an empty folder keeps it on `..`). Going up with ← or Backspace still puts it on the folder you came from.
- **Double click** on a file or folder works like Enter.
- **Ctrl+R** capitalizes each word of the names of the marked items (or of the one under the cursor): a word starts at the beginning and after a space, `_` or `-`; the other letters and the extension are left as they are (`rapporto_IVA-q3.pdf` → `Rapporto_IVA-Q3.pdf`). A dialog shows the new names first; existing names are skipped.
- **Flat view, files with the same name**: instead of refusing, F5/F6 (and Ctrl+P) ask about each extra file with that name, like a conflict — Skip (keeps the file chosen so far), Skip all, Overwrite (takes this one instead), Overwrite all, Cancel.
- **Ctrl+U** swaps the two panels, with everything they show; the highlight stays on the same side.
- **Pause and Resume** in the progress window of copies, moves and pastes; a pause also stops a file in the middle, and the speed and time left start again on Resume.

## 1.17 — 2026-11-02

Faster, measured with the benchmarks added in `bench_test.go` (`go test -run XXX -bench .`):

- **Copy and move preparation**: one walk instead of three; each source folder read once and, when the same folder exists at the destination, that folder read once with the names compared in memory, instead of two checks per file. The copy reuses what was read. Linux benchmark, 10 000 files with half already at the destination: 30 106 → 15 105 stat calls, 76.6 → 21.3 ms; on Windows the folder listings already carry sizes and dates, so no per-file check is left (not yet measured on Windows). A move to a free name on the same drive is not read at all. New folders are created with one call.
- **Marked folders** are measured at most 3 at a time (Ctrl+A on hundreds of folders no longer starts hundreds of scans), and the panel is redrawn once for a burst of results.
- **Sorting** computes each lower-case name once: 200 000 names 545 → 148 ms, allocations 9.9 M → 0.2 M.
- **Totals on the borders and in the status bar** are computed once per change instead of at every frame: 200 000 entries, 1 000 marked, 3.1 → 1.05 ms per frame; the file type of each row is computed once.
- **Key bar**: Ctrl is written as `C` with the letter in lower case (`C+a`, `C+F7`), so more shortcuts fit.

## 1.16 — 2026-11-02

- **Copy, cut and paste**: Ctrl+O copies and Ctrl+I cuts the marked items (or the one under the cursor) to gofm's own clipboard; Ctrl+P pastes them into the folder of the active panel, with the same questions as F5/F6. Cut items are pasted once. (Ctrl+C/X/V cannot be used: the terminals keep Ctrl+V for pasting text.)
- **Ctrl+W quits**; F10 no longer does anything; Alt+Q still quits.
- **Ctrl+K** proposes the last prefix used in the session (not kept after quitting).
- **Right click** marks or unmarks the item under the pointer and puts the cursor on it.
- **Shift+Del** deletes without confirmation (Recycle Bin; permanently on network drives); the warning about folders with subfolders stays.

## 1.15 — 2026-10-30

- **Scroll bar** on the right border of the panels and of the tree, only when the list is longer than the box; click or drag on it to jump to that point of the list.
- **Copying onto itself** (same folder on both sides, or a folder into one of its subfolders) no longer stops the whole operation: one question per item, *Skip* (default), *Skip all*, *Cancel*; the other items are copied or moved.
- **Shift+↑/↓** mark while moving (the item under the cursor is inverted, then the cursor moves); **Shift+PgUp/PgDn/Home/End** invert every row passed, Shift+Home/End including the first/last row.
- The context summary for continuing in a new chat is also kept in the repository: `docs/contesto-chat.md`.

## 1.14 — 2026-10-30

- **Tree view (Ctrl+T)**: the left panel becomes the folder tree of the current drive, opened down to the current folder; the right panel shows the folder under the tree cursor, 150 ms after the cursor stops. → and ← open and close branches, Enter or Tab go to the files on the right, Shift+letter shows another drive, Alt+H shows hidden folders. Ctrl+T again goes back to two panels, both on the highlighted folder. Copy, move and compare need two panels and are refused meanwhile; not available from the drive list, share lists, archives or the flat view.
- **Add a prefix (Ctrl+K)**: puts a text before the names of the marked files and folders (or of the item under the cursor), with a preview of the new names. An empty text cancels; invalid characters cannot be typed; items whose new name already exists are skipped and listed. Nothing stays marked afterwards.
- Key bar and key summary (Ctrl+F2) list Ctrl+T and Ctrl+K.

## 1.13 — 2026-10-30

- **Portable**: the settings and the remembered state now live **next to `gofm.exe`** (`gofm.ini`, `state.json`) instead of `%APPDATA%\gofm`, so the program folder can be copied anywhere with its settings. If that folder is not writable (e.g. `C:\Program Files`) gofm saves nothing and says so at start. The old `%APPDATA%\gofm\state.json` is not imported.
- **Settings file `gofm.ini`**: a commented text file, created at the first start, never rewritten by gofm. Settings: `editor` (F4), `colorScheme`, `icons`, `showHidden`, `sortBy`, `deleteDefault`, `networkDelete` (`permanent` or `off`), `networkDeleteDefault`. Read at start and again with **Alt+R**, which applies only the values changed in the file. `GOFM_EDITOR` still wins over `editor`.
- **Folders with the same name** at the destination of a copy, move (F5/F6) or extraction: gofm lists them and asks *Merge* or *Cancel*; *Cancel* stops the whole operation. After *Merge* the questions about existing files follow as before.
- **Delete confirmations**: the button selected at first (Enter) is now the delete button, also for permanent deletion on network drives and for the warning about folders with subfolders; `gofm.ini` can set *Cancel* instead, separately for local and network drives.
- **Icon**: added 32 and 48 pixel versions, drawn pixel by pixel, used by Explorer in the medium and large views (before, only 16 and 256 pixels).

## 1.12 — 2026-10-30

- **Keys**: Ctrl+A marks everything, or inverts the marks (`*` and Alt+A removed); **F4** edits the file with an external editor (Notepad, or the one in `GOFM_EDITOR`); **F8 no longer deletes** (Del only); find moves to **Alt+F7**, filter to **Ctrl+F7**, the key summary to **Ctrl+F2**, now listing every key; **Alt+D** reverses the sort, with an arrow in the title (`sort: name ↑`); **Ctrl+F9** cycles three colour schemes.
- **Key bar**: shows as many shortcuts as fit the window, operations first; F2, F3, F5, F7 and F10 are no longer shown; **click** a shortcut to run it.
- **Colour schemes**: navy (the default, unchanged), dark and light, remembered in `state.json`; every scheme is tested for readable contrast.
- **Copy/move conflicts**: one question per existing file, also inside merged folders, showing both copies: Skip (default), Skip all, Overwrite, Overwrite all, Cancel. The other files are copied or moved anyway; skipped files stay where they are. (Before, a single question covered only the top-level items, and files inside merged folders were overwritten.)
- **Network drives**: Del deletes permanently, with an explicit warning, instead of going through the Recycle Bin (network folders have none). Read-only files are deleted too.
- **Drive list**: local, network, removable (USB sticks and disks, memory cards) and CD/DVD drives have their own icon and label.

## 1.11 — 2026-10-28

- **Compiler updated**: releases are built with **Go 1.27.3**, pinned in `go.mod` (`toolchain go1.27.3`) and in both workflows. 1.10 had been built with Go 1.24.0, because the workflows took the minimum version from `go.mod`; the Go 1.24 series no longer receives security fixes. A test keeps the workflows and `go.mod` in step, and the build script refuses any other compiler.
- **Windows metadata** in `gofm.exe` and `gofm-arm64.exe`: version information (product, version, description, copyright, link to the source), an application manifest (*asInvoker*: never asks for administrator rights; long-path aware) and an icon. Made by go-winres (0BSD), pinned as a `tool` in `go.mod`, from `winres/winres.json`. Unsigned executables without metadata are more often reported by antivirus heuristics.
- The release notes list the compiler, the commit and the SHA-256 of both executables; the README explains how to check a download and what to do about antivirus warnings.
- 1.10 (built from the same kind of source) was reported by Microsoft Defender as `Trojan:Win32/Bearfoos.B!ml`, a machine-learning detection that also hits other Go programs. The published 1.10 executables were rebuilt byte for byte from the public commit: they contain nothing but the source code.

## 1.10 — 2026-10-28

- **Fix**: closing any dialog (progress, confirmation, message, preview) opened from the right panel moved the focus to the left panel — most visible with Ctrl+B. The active panel is now kept.
- **F8 / Del**: when the items include folders that contain subfolders, a second confirmation lists them; its default button is *Cancel*.
- **Alt+F1**: summary of the shortcuts that are not in the key bar.
- **F12 compares name, size and date** (±2 s, the resolution of FAT/exFAT and many NAS). On each side it marks the files missing on the other side and, for files on both sides, the **newer** copy; same date but different size marks both. F5 after F12 copies only what is new or newer.
- **GitHub releases**: pushing a tag `v<version>` builds the Windows package and publishes it as a Release with a SHA-256 checksum (`.github/workflows/release.yml`, `scripts/build-release.sh`). The CI builds the same package as an artifact.
- The 1.9 files missing from the repository (documentation, Windows Terminal profile, install script, CI workflow, `.gitignore`) are included.

## 1.9 — 2026-10-28

- **File-type icons** before each name: one per colour family (archive, program, image, document, audio/video, code, system), plus folder, plain file, `..`, drive and share. Folders lose the `\` prefix.
- Icons are **Nerd Font** glyphs (needs a font such as *Cascadia Mono NF*); **Alt+I** switches to basic symbols that every console font has. The choice is saved in `state.json` (`basicIcons`).
- The icon keeps the family colour when the item is marked; on the cursor row of the active panel it takes the cursor text colour (family colours are unreadable on the cyan cursor).
- The Windows Terminal profile uses **Cascadia Mono NF**; the install script warns if the font is missing. The README explains how to install it.
- The mark (`*`) and the icon are separate columns: the name column is 2 cells narrower.

## 1.8 — 2026-10-27

- Drives switch with **Shift+letter** (an upper-case letter) instead of Ctrl+letter; the quick search uses lower-case letters. With Caps Lock on, letters switch drive.
- Flat view moves from Alt+D to **Ctrl+B**.
- The bottom border also shows the files listed in the panel and their size, and the free space in compact form: ` 12 files 3.4 MB │ 28.5G free (11%) `.

## 1.7 — 2026-10-27

- **Remembered folders**: both panels, the active panel and the last folder per drive are saved in `%APPDATA%\gofm\state.json` and restored at start-up (command-line folders win; missing folders fall back to their nearest parent, unresponsive network folders to the current folder after 3 s).
- **Free space** of the drive or share shown on the bottom border of each panel.
- **Flat view (Alt+D)**: all files of a folder tree in one list, with every operation available; copy/move put the files directly into the destination and refuse duplicate names.
- The **drive list** moves from Alt+D to **Alt+V**.
- Open-source release: MIT licence, third-party notices, CI workflow, clean module files.

## 1.6 — 2026-10-26

- Recursive total in the size column of marked folders.
- File names coloured by type; yellow reserved for marked items.
- After a move or delete the cursor goes to the next item.
- Selection total on the panel's top border.
- `*` marks everything / unmarks everything.
- Blinking underscore text cursor.
- Status bar with fixed columns and a flexible name column.
- Dark-blue theme.
- Windows Terminal profile (Cascadia Mono) and install script.
- Automatic refresh with file-system change notifications.

## 1.5 — 2026-10-23

- Files copied with the Windows copy engine (`CopyFileExW`): server-side copy where supported, unbuffered I/O for files ≥ 256 MB, long paths.
- Parallel copy engine shared by the whole selection: 4 files at a time, one big file (≥ 64 MB) at a time.
- Moves rename what they can and copy the rest in one batch.

## 1.4 — 2026-10-23

- F12 compares the two panels by name and marks the files missing on the other side.
- The help screen (F1) was removed; the README is the reference.

## 1.3 — 2026-10-23

- Ctrl+→ / Ctrl+← show the current location in the opposite panel.
- F5/F6 copy and move straight to the other panel's folder (no destination prompt).
- Cumulative selection total, with folders measured in the background.

## 1.2 — 2026-10-22

- UNC paths and share lists; Ctrl+letter drive switching; commands on Alt+letter.
- Type-to-jump quick search.
- Progress bar with speed and time left.
- Compact dates and an adaptive name column.
- Browsing inside ZIP/7z archives and extracting the selection.

## 1.1 — 2026-10-22

- ←/→ navigation; English interface; 7z preview and extraction.

## 1.0 — 2026-10-22

- First version: dual panels, copy/move/rename/new folder, Recycle Bin, ZIP, search, filter, preview.
