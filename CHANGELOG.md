# Changelog

All notable changes to **cast** are recorded here. Format inspired by
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); cast follows
semantic versioning (see `CLAUDE.md` → *Versioning*).

Each entry is keyed by the value of `version.Current`
(`internal/version/version.go`) at the time the change shipped. Newest
versions on top.

## [Unreleased]

### Fixed

- Fixed the execution queue silently dropping commands enqueued after `q` was
  pressed mid-run. The quit sentinel was stored as a real slot at the position
  where `q` was pressed, so a command added afterwards landed *behind* it and
  never ran, even though the sidebar rendered `quit` last. New steps are now
  inserted before a trailing quit sentinel, keeping the internal order in sync
  with the display.

## [0.28.0] – 2026-06-29

### Changed

- Command output in the OUTPUT panel (and the expanded/fullscreen popup) now
  uses a three-tier coloring model:
  - Lines that already carry native ANSI colors (docker, kubectl, pytest, …)
    pass through untouched.
  - A recognized log level at the start of a line is rendered as a compact
    4-letter colored tag — `TRAC DEBU INFO WARN ERRO FATA` — in level color
    (text only, no background), replacing the previous 5-char `DEBUG`/`ERROR`
    badges.
  - Plain lines (no ANSI, no level) are now tokenized and colored — numbers,
    quoted strings, paths, URLs, `key=value` pairs, IPs and timestamps stand
    out — instead of rendering as one flat dim block.

## [0.27.0] – 2026-06-29

### Changed

- While a command is running, the main commands view now zooms the logs: the
  center detail panel collapses and the output/logs panel expands to fill all
  the space to the right of the sidebar. The sidebar (its width and contents)
  stays untouched, and the view reverts to the three-panel layout once the run
  finishes.

## [0.26.1] – 2026-06-23

### Changed

- The default (non-deployed) environment now presents as `dev` everywhere a
  user sees it — `cast config`, the confirmation modal, run history, and the
  Theme-tab preview — matching the `DEV` env pill and the `cast init` template.
  Previously these surfaces showed `local` while the pill showed `DEV`. `local`
  is still accepted as an alias (`cast -env local`, `[env] name = "local"`), and
  an unset env continues to resolve to this default.

## [0.26.0] – 2026-06-23

### Added

- Run cast against an alternate Makefile (e.g. `Makefile.personal`) instead of
  the default `Makefile`. Selectable three ways, layered
  `[source] path` (local) < `CAST_MAKEFILE` (env) < `-f`/`--file` (flag), and
  honoured by **every** subcommand — the flag works in any position
  (`cast -f X ai annotate` and `cast ai annotate -f X` are equivalent).
  Selection is always explicit; cast never auto-prefers an alternate file.

  ```shell
  cast -f Makefile.personal                 # launch the TUI on it
  cast --file Makefile.personal ai annotate # subcommands honour it too
  CAST_MAKEFILE=Makefile.personal cast      # via environment
  ```

  ```toml
  # .cast.toml
  [source]
  path = "Makefile.personal"
  ```

### Changed

- The runner now invokes `make -C <dir> -f <file> <target>` (it previously
  omitted `-f`). cast executes exactly the file it parsed, which also removes
  the silent `GNUmakefile` > `makefile` > `Makefile` precedence mismatch when
  several makefiles share a directory.

## [0.25.0] – 2026-06-19

### Added

- `cast ai annotate`: autocomplete missing Makefile doc-lines and category
  tags with an LLM (Groq `llama-3.3-70b-versatile` by default). Dual surface
  — CLI and TUI. The new `[ai]` config section configures the backend; the
  API key is read from the env var named by `api_key_env` (default
  `GROQ_API_KEY`) and is never stored in TOML.

  ```shell
  export GROQ_API_KEY=gsk_...
  cast ai annotate --dry-run        # preview the proposed diff, write nothing
  cast ai annotate                  # asks "Apply N annotation(s)? [y/N]"
  cast ai annotate --target build   # only the build target
  cast ai annotate --all            # re-annotate, overwriting existing doc-lines
  cast ai annotate --json           # machine-readable Plan for scripts
  ```

  ```toml
  [ai]
  provider     = "groq"
  model        = "llama-3.3-70b-versatile"
  api_key_env  = "GROQ_API_KEY"
  endpoint     = "https://api.groq.com/openai/v1/chat/completions"
  max_targets  = 40
  timeout_secs = 30

  [ai.tags]
  allowed = ["build", "test", "deploy", "lint", "db", "docker", "dev", "clean", "release", "docs", "ci"]
  ```

- Commands tab: new `ctrl+i` keybinding opens the AI annotate popup. Pick
  `t` (this target), `a` (targets without a doc-line), or `A` (all,
  overwriting); a spinner shows while the model is queried, then the proposed
  diff is shown — `⏎` applies and reparses the Makefile so the sidebar updates
  without a restart, `esc` cancels.

### Changed

- New internal `internal/ai/` package (LLM provider, prompt, Makefile target
  filter, diff renderer, atomic apply). It imports only the stdlib and
  `internal/source`; the diff renderer is the only part that touches lipgloss.

## [0.24.1] – 2026-05-13

### Added

- Added handling of the `QuitAlt` key in the output popup, allowing the global `ctrl+x` quit shortcut to close the expanded view.
- Implemented a fullscreen expand mode for the output popup, triggered by pressing `ctrl+e` twice.
- Added a `y` key binding that copies the output buffer to the system clipboard via OSC52.

### Changed

- Replaced the `showOutputExpand` boolean with the `outputExpandMode` enum to represent the popup’s state more explicitly.

### Fixed

- Auto-shortcut assignment now skips letters reserved by global TUI hotkeys (`q`, `g`, `G`, `s`, `r`, `y`), so Makefile targets whose name starts with one of them (e.g. `query:`) no longer hijack quit/top/bottom/etc. User-assigned shortcuts via `[sc=X]` or `.cast.toml` are unaffected.

## [0.24.0] – 2026-05-12

### Added

- **Output popup: fullscreen mode.** A second press of `ctrl+e` while
  the expand popup is open promotes it to fullscreen, covering the
  header and body but keeping the bottom status bar visible. A third
  press closes it. `esc` always closes from any mode.

  ```
  ctrl+e   →  popup centered overlay
  ctrl+e   →  fullscreen (status bar still pinned)
  ctrl+e   →  hidden
  ```

- **Output popup: OSC52 copy with `y`.** Pressing `y` inside the
  expand popup copies the full output buffer (ANSI-stripped) to the
  system clipboard via the OSC52 escape sequence emitted by
  `tea.SetClipboard`. Works over SSH because the terminal — not the
  remote host — owns the clipboard write. Buffers larger than 100 KB
  are truncated to the most recent slice; a status-bar notice
  reports how many lines were copied.

### Fixed

- **Output popup: `ctrl+x` now quits cast from inside the popup.**
  Previously the global quit binding (`keys.QuitAlt`) was swallowed
  by the popup handler, forcing users running long log-following
  commands to `esc` out before being able to quit.

## [0.23.0] – 2026-05-03

### Changed

- **Progress bar now reflects real progress.** The previous fake
  animation that crept to 90% on a fixed timer is gone. The bar now
  uses a hybrid signal:
  - When the running target has a successful entry in history, the
    bar advances proportional to `elapsed / lastDuration`, so a
    repeated run visibly tracks against its previous time.
  - When there is no history, the bar bumps on every output line
    (each line covers 5% of the remaining gap, asymptote ~95%) so it
    always reflects activity rather than a clock.
  - Streaming commands (`[stream]`) keep the bar pinned at 100% as
    before — indeterminate runs have no ETA to estimate.
  - On completion the bar snaps to 100%, same as before.

  No new keybindings or config; the change is automatic and only
  affects the existing run progress indicator.

## [0.22.0] – 2026-05-03

### Changed

- **Commands tab: Makefile preview follows the sidebar cursor.** Moving
  the selection in the command list (↑/↓, `g`/`G`, search results, or a
  shortcut hit) now scrolls the inline Makefile preview to the top of
  the highlighted target's `## name: …` doc-line so the recipe is
  visible without manual paging. The `MakefilePageUp/Down` keys still
  work between selection changes; the next navigation snaps the
  preview back to the cursor.

## [0.21.0] – 2026-04-28

### Added

- **Delete a Makefile target from the TUI.** From the `commands` tab,
  press `ctrl+d` on the highlighted target to open a confirmation popup
  styled like the run-confirm modal. Confirming rewrites the Makefile on
  disk (the target's `## name: …` doc-line, the rule, and its recipe are
  removed) and refreshes the sidebar in place. The popup is disabled
  while a command is running, while the chain builder is active, and in
  chain mode. The commands-tab sidebar hints row now lists `ctrl+d`
  alongside the other bindings.

  ```text
  ctrl+d   on a target in the commands tab → open delete-confirm popup
  ⏎ / y    confirm   esc / n   cancel   ←/→   move focus
  ```

### Changed

- `views.Modal` is now a thin wrapper over a generic
  `views.ConfirmModal(p, props)`. Both the run-confirm and the new
  delete-command popup share the same border, button, and hint layout
  (accented `[key]` chips matching the sidebar hint style) so
  destructive flows always look familiar.

## [0.20.0] – 2026-04-28

### Added

- **`ctrl+x` is now an alias of `q`** (Quit / cancel-chain). Useful when
  the search input has focus and `q` would be typed as text — `ctrl+x`
  always exits regardless of where the cursor is, the same way `ctrl+c`
  always cancels.

### Changed

- **`ExtractSnippet` moved from `ctrl+x` to `ctrl+y`** to free up
  `ctrl+x` for the new Quit alias. The behaviour is unchanged: from the
  `commands` tab, `ctrl+y` extracts the highlighted target and saves it
  to the global snippets library.

  ```text
  ctrl+y   on a target in the commands tab → save it to the library
  ctrl+x   exit cast (synonym of q)
  ```

## [0.19.1] – 2026-04-26

### Changed

- **Quit (`q`) is now queued mid-run instead of killing the TUI on the
  spot.** Pressing `q` while a command is running no longer abruptly tears
  down cast and orphans the child process. The new behaviour mirrors how
  `Enter` mid-run extends the active chain:
  - **Non-stream commands**: `q` appends a synthetic *quit* step to the
    end of the chain. Cast keeps running every queued step (whether
    enqueued before or after the `q`) and exits cleanly once the chain
    drains. The status bar shows `quit queued — exits when chain
    finishes` and a dimmed `⏻ quit` chip is rendered under the
    sidebar's `CHAIN (N)` block (the chip is **not** counted in `N`).
  - **`[stream]` commands** (e.g. `docker logs -f`): cancellation is
    immediate (SIGINT → SIGKILL via the same watchdog `ctrl+c` uses)
    because streams typically never end on their own. The cancelled run
    is recorded in history as `interrupted`, then cast exits.
  - Double-tapping `q` is idempotent — it does **not** escalate to a
    process kill on a non-stream run.
  - `ctrl+c` keeps its existing behaviour: cancel the active command
    without exiting cast.

## [0.19.0] – 2026-04-26

### Added

- **Theme tab live preview.** The right side of the Theme tab now renders
  the focused theme's palette into mock UI surfaces (sidebar card, tag
  chips, status bar, status dots, full token grid) so users can judge
  contrast and accent choices before committing. Falls back to a single
  column when the terminal is narrower than 60 cols.

## [0.18.2] – 2026-04-26

### Changed

- **Theme tab is now full-width.** The commands sidebar and the live output
  panel are hidden while the Theme tab is active, mirroring the Library
  layout. Picking a theme is a focused, transient action and the swatches
  read better with the freed horizontal space.

## [0.18.1] – 2026-04-26

### Changed

- **RECENT pane uses a compact table.** The output-panel "RECENT" list
  now renders as a header-underlined, non-interactive table (status,
  COMMAND, DUR, TIME) mirroring the History tab's column layout —
  previously each row was a free-form line. Same fixed slot height as
  before (`recentMax = 4` rows + label + header + separator).

## [0.18.0] – 2026-04-26

### Changed

- **History tab is now full-width.** The left sidebar (commands in single
  mode, saved chains in chain mode) is hidden while the History tab is
  active so the runs table can use the freed horizontal space. The live
  output panel still renders on the right.

### Added

- **Re-run from the History table.** `↑`/`↓` move a row cursor (and `g`/`G`
  jump to top/bottom); `⏎` on a row re-runs that entry. In single mode it
  dispatches the highlighted command (auto-queues it if another run is in
  progress); in chain mode it replays the full saved chain. Targets
  removed from the Makefile show a status-bar notice instead of erroring.

## [0.17.2] – 2026-04-26

### Fixed

- **Library tab hints clipped off-screen** (real cause of the 0.17.1
  symptom). `renderLibraryList` was packing each two-line card into a
  single slice element joined by `\n`, while `padRows` reasoned in
  *element* count rather than *line* count. The list ended up rendering
  more lines than its `bodyH` budget, pushing the hint past the panel
  bottom; `fitFrame` then cropped it. `renderLibraryRow` now returns
  two separate strings (one per row) and the caller appends each as its
  own slice entry so element count == line count.

## [0.17.1] – 2026-04-26

### Fixed

- **Status bar disappears on narrow terminals.** When the header pills
  (notice + mode + env) plus the logo/tabs exceeded the terminal width,
  the wrapped header pushed everything below out of the viewport.
  `renderMain` now hard-fits the header, body, and status bar to their
  budgeted slots (`headerH`, `bodyH`, `statusH`) — over-wide lines are
  ANSI-truncated rather than wrapped, so the status bar is always
  visible regardless of terminal size.
- **Library tab hints not visible / off-style.** Replaced the single
  muted line with the same `[key] label` row style the sidebar uses
  (accent-bold key brackets + dim labels, packed greedily). Also fixed
  a 1-row off-by-one in the inner height budget so the hint row sits at
  the bottom of the panel without leaving a blank gap above the status
  bar.

## [0.17.0] – 2026-04-26

### Changed

- **Library tab is now full-width.** The sidebar (commands list) and the
  output panel are hidden while the library tab is active so the snippet
  list and preview have the whole terminal width.
- **Toast moved from the status bar to a header pill.** Internal events
  (snippet saved, theme persisted, etc.) now appear as a rounded-border
  pill on the right side of the header, immediately to the left of the
  mode pill (`SINGLE`/`CHAIN`). Severity glyphs: `✓` success (green),
  `⚠` error (red), `·` info (accent). Long messages truncate at 48
  columns; the pill auto-fades after 4 seconds.

## [0.16.1] – 2026-04-26

### Fixed

- **Snippet extraction was capturing `.PHONY` continuation lines instead
  of the real recipe** (regression in 0.16.0). When a Makefile declared
  `.PHONY: build run … \` followed by space-indented continuations,
  `findTargetIndex` matched a continuation line as the target itself and
  the saved `.mk` ended up empty (no recipe). Fixed by hardening
  `findTargetIndex` to reject any indented line and to require the name
  to appear as a whole token before the `:`. Regression test added.

## [0.16.0] – 2026-04-25

### Added

- **Snippets library** (`library` tab — the 5th tab). A per-user
  collection of reusable Makefile targets stored under
  `~/.config/cast/snippets/<name>.mk` (one file per snippet, plain Make).

  Usage:

  ```text
  ctrl+x   on a target in the commands tab → save it to the library
           (extracts the doc-line, target line and recipe verbatim)
  Tab→library  →  browse with fuzzy search and a side-by-side preview
  Enter   on a snippet  →  append to the current Makefile
                          (aborts with ErrTargetExists on conflict)
  d (×2)  on a snippet  →  delete the .mk file
  ```

  ```bash
  # The on-disk format is just plain Make:
  cat ~/.config/cast/snippets/deploy.mk
  ## deploy: Despliega un servicio [pick=services/*]
  deploy:
  	@./deploy.sh $(CAST_PICK_1)
  ```

- New keybinding `ctrl+x` (`KeyMap.ExtractSnippet`) — extracts the
  highlighted target to the global library.

- Public Makefile helpers in `internal/source/makefile.go`:
  `MakefileTargetLines`, `AppendMakefileTarget`, `ExtractMakefileTarget`,
  plus typed errors `ErrTargetExists` / `ErrTargetNotFound`.

## [0.15.5] – 2026-04-25

### Changed

- **TUI is now transparent over the terminal background.** All structural
  surfaces (panels, dividers, header bands, hint rows, pills) drop their
  explicit `Background()` so they show the user's terminal bg directly.
  Selection (`BgSelected`), shortcut/tag chips, and modal overlays remain
  opaque on purpose. Eliminates the multi-tone banding that was
  particularly visible on Nord.

## [0.15.4] – 2026-04-25

### Fixed

- Unified all panel surfaces to `BgPanel` (output, detail, env, expanded
  popups). Previous mix of `BgPanel` / `BgDeep` / `Bg` produced visible
  horizontal stripes between header, term area, hint row, and RECENT.

## [0.15.3] – 2026-04-25

### Fixed

- Output panel: replaced `BgDeep` with `BgPanel` everywhere so header,
  term, hint, and RECENT rows share one surface.

## [0.15.2] – 2026-04-25

### Fixed

- Wrapped the entire frame in `Background(p.Bg)` and forced dividers to
  `Background(p.Bg)` so empty cells and `│` separators no longer show the
  terminal default colour through panel gaps.

## [0.15.1] – 2026-04-25

### Fixed

- **Nord theme:** `Border` (`#3B4252`) was identical to `BgPanel`,
  rendering every separator and rounded box invisible. Bumped to
  `#4C566A` (Nord polar-night-3).
- Env pill (`DEV/STG/PRD`) uses palette tokens (`p.Green`, `p.Orange`,
  `p.Red`) instead of hard-coded Catppuccin hex. Each theme now provides
  its own variant.

## [0.15.0] – 2026-04-25

### Added

- **Theme tab is fully implemented.** Live preview as you navigate; press
  `Enter` to persist `theme = "<name>"` in the local `.cast.toml`.

  ```toml
  # .cast.toml at the project root
  theme = "nord"
  ```

- New TOML field `theme` in `LocalFile`, plus `WriteLocalTheme(path,
  theme)` writer that preserves comments and other sections.

### Changed

- Config priority for `Theme`: CLI flag > local `.cast.toml` > global
  per-env override > global default.

## [0.14.0] – 2026-04-25

### Added

- **Confirm modal is keyboard-navigable.**

  ```text
  ←/→ or h/l   move focus between [cancel] and [confirm]
  tab          toggle
  ⏎            commit the focused button
  y            yes (direct hotkey)
  n / esc      no  (direct hotkey)
  ```

  Default focus is `confirm` so existing single-press `Enter` flows still
  work. The focused button shows a `▸` cursor and bold weight; the other
  reserves the same column so layout doesn't jump on movement.

## [0.13.2] – 2026-04-25

### Changed

- When a chain (≥2 steps) finishes — including auto-queued chains created
  via shortcuts while another command was running — the full intent
  (`chainCommands`) is now persisted as both the sequence record AND the
  rerun card target. `Ctrl+R` and the rerun card replay the entire chain,
  even if a middle step failed.

## [0.13.1] – 2026-04-25

### Changed

- **Per-project last-run state moved from `.cast.last.json` to SQLite.**
  New table `project_last_runs(project_dir, commands, extra_vars,
  updated_at)` keyed by absolute Makefile dir. Removed the file-system
  side-channel and its `.gitignore` entry.

## [0.13.0] – 2026-04-25

### Added

- Rerun card now supports **chains** in addition to single commands.
  Single dispatches show `↻ build · last command`; chains show
  `↻ a › b › c · last chain (3)`. `Ctrl+R` and `Enter` on the card
  replay the saved sequence.
- `state.LastRun` schema: `Commands []string` (replaces `Command
  string`), with backward-compat read for files written by 0.12.0.

## [0.12.0] – 2026-04-25

### Added

- **Pinned "rerun" card** at the top of the command sidebar with a yellow
  accent. Persists across CLI restarts so the first `Ctrl+R` after
  reopening cast in a project replays the last command without
  re-prompting.

  ```text
  ↑ from the first command  →  focus the rerun card
  ⏎ on the card             →  rerun (skips picker if extras cached)
  ```

## [0.11.0] – 2026-04-25

### Added

- `Ctrl+R` now repeats the last command, **including pick-typed
  commands** — the previous picker selections are reused, the modal does
  not reopen.

### Fixed

- `Ctrl+R` was being intercepted by the `Run/RunAlt` key case before
  reaching `RerunLast`. Re-ordered the switch so `RerunLast` wins when
  the bindings collide.

## [0.10.0] – 2026-04-25

### Added

- **Configurable icon set.** New `[ui] icons` field in
  `~/.config/cast/cast.toml`:

  ```toml
  [ui]
  icons = "nerdfont"   # default; "emoji" for terminals without Nerd Font
  ```

- Central `IconSet` registry in `internal/tui/views/icons.go`. Every new
  icon must be added here (Nerd Font codepoint canonical, emoji
  fallback) and consumed via `Icons(style).<Field>` — no inline glyphs
  in views.

## [0.9.0] – 2026-04-25

### Added

- **`[pick=...]` Makefile tag.** Opens a folder picker before running
  commands that require directory input. Each `*` is one picker step.

  ```make
  ## test:    Run Odoo tests           [pick=./*~addons/*] [as=ROOT,MOD]
  ## deploy:  Deploy a service         [pick=services/*]
  ## sync:    Two independent picks    [pick=./*~odoo; configs/*]
  test:
  	cd $(ROOT) && python -m pytest $(MOD)
  ```

  Selections are exposed both as Make variables (`$(CAST_PICK_1)` /
  `$(ALIAS)`) and as environment variables. Cancel with `esc`; `←` /
  empty-buffer backspace steps back to the previous pick. The picker is
  a fzf — type to filter — and rows show content-aware glyphs (Odoo
  modules, Git repos, Makefiles, `package.json`, …).
