# kb: terminal kanban, build spec

Dec 12, 2026 · @David Z

## Purpose and principles

`kb` is a terminal-first kanban board and time tracker for one developer's self-directed work. It runs inside tmux, edits cards in the user's own `$EDITOR` (neovim), and keeps everything in plain text files. This document is the build spec: an engineer or agent should be able to implement it without the conversation that produced it.

Principles, in priority order:

1. **Plain text is the database.** Everything lives in readable files the user can open in nvim and grep. No hidden binary store.
2. **Minimal and unobtrusive.** The core is small. Every other feature is a switch that is off by default, and when a feature is off the tool never mentions it.
3. **Keyboard first, vim motions throughout.** No mouse requirement. Card editing happens in `$EDITOR`, so the user's own vim setup applies.
4. **Never lose time or data.** Sessions survive closing the TUI. Writes are atomic. Outside edits to the files are picked up, never overwritten.
5. **Rules help the user decide what not to do.** The value is gentle constraints (priority order, an Active cap, a time budget per card), not tracking for its own sake.

An interactive HTML mockup exists and the user can show it to you. It is a visual reference only. Where it and this spec disagree, this spec wins. Behavior that exists only in the mockup is listed at the end of this document.

## Scope, constraints and non-goals

v1 is one binary, one user, no network. Constraints:

| Area | Requirement |
| --- | --- |
| Platforms | Linux and WSL2 first. macOS is nice to have. |
| Terminal | Truecolor. Minimum 80 columns. |
| tmux | 3.2 or newer (`display-popup`). The tool must also work outside tmux, minus the bar and popups. |
| Performance | `kb status` under 30 ms. TUI starts in under 150 ms with 500 cards. |
| Network | None. No telemetry, no sync, no update checks. |
| Data boundary | A work profile and a personal profile never share a data directory, and nothing syncs between them. Work notes may be employer data. |

Non-goals for v1:

- Team features, sharing, comments, or reminders.
- Calendar views, recurring tasks, or subtasks beyond the next-up list.
- A built-in text editor or vim emulation. Editing is delegated to `$EDITOR`.
- Mouse support.
- Any sync or integration (Asana import is future work, see the last section).

## Files and formats

Each profile has one data directory (default `~/notes/<profile>/`) and one state directory (`~/.local/state/kb/<profile>/`).

| File | Purpose | Write mode |
| --- | --- | --- |
| `board.md` | All cards that are not completed, grouped by column | Rewritten atomically, changed cards only |
| `done.md` | Completed cards | Append-only |
| `dropped.md` | Cards deleted with `x`, kept as a safety net | Append-only |
| `sessions.log` | Audit log of starts, stops, adjustments and extensions | Append-only |
| `<state>/session.json` | The running session, so it survives closing the TUI | Rewritten atomically |

### board.md

```markdown
## Inbox
- [ ] try sqlite-vec for log search id:k3f9a added:2026-12-10 type:experiment

## Active (max 3)
- [ ] migrate log triage to ripgrep id:a81bc added:2026-11-30 type:automation p:1 due:2026-12-18 spent:4h30m appetite:6h
  Replace the grep pipeline in triage.sh. Benchmark against last week's logs.
  next:
    - date-range filter in filters.sh
    - port the 3rd and 4th filters

## Review
- [ ] evaluate nvim LSP on legacy svc id:q92dd added:2026-12-01 type:experiment p:1 spent:8h30m appetite:8h original:6h
```

Parsing rules:

1. A line `## <Name>` starts a column. Names are Inbox, Next, Active, Review, Someday, matched case-insensitively. Anything after the name (such as `(max 3)`) is ignored on read. Missing columns are created on demand.
2. A card is a line starting ` - [ ]  `. After the title come trailing `key:value` tags. Parse tags right to left and stop at the first token that is not a known tag, so titles may contain colons. Known keys: `id`, `added`, `type`, `p`, `due`, `spent`, `appetite`, `original`.
3. Lines indented two spaces under a card are its description, up to a line that is exactly `   next: `. Lines under `next:` indented four spaces and starting ` -  ` are the next-up items.
4. **Round trip must be lossless.** Preserve unknown lines, blank lines, comments and ordering. Rewrite only cards that changed. Untouched lines stay byte-identical. When writing a changed card, emit tags in the order `id added type p due spent appetite original`.
5. `id` is 5 characters of base36, generated when a card is created or first read without one, and written back. The logs refer to cards by id. It is never shown in the TUI. `added` is the creation date, written once.
6. Durations are stored as exact minutes in compact form: `4h30m`, `4h`, `45m`. On input also accept decimals (`4.5h`, `4.5`) and minutes (`90m`). The TUI displays hours with one decimal (`4.5h`). The mockup wrote one-decimal hours in files, which loses minutes, so do not copy that.
7. Dates are `YYYY-MM-DD` in local time.

### done.md and dropped.md

One line per card, same tags, with the completion date after the checkbox:

```markdown
- [x] 2026-12-11 patch cron email alerts id:b7c01 type:fix p:2 spent:1h35m appetite:2h original:2h
```

`dropped.md` uses the same shape with `- [-]` and the drop date. Both include description and next-up lines when the card had them.

### sessions.log

```text
2026-12-12 12:06 start  #a81bc
2026-12-12 13:36 stop   #a81bc 90m
2026-12-12 13:40 adjust #a81bc spent 4h30m -> 4h
2026-12-12 13:41 adjust #a81bc appetite 6h -> 8h
2026-12-12 13:50 extend #q92dd +2h (6h -> 8h)
```

The `spent:` tag on the card is the authoritative total. The log is an audit trail and the source for weekly statistics: time in a week is the sum of `stop` minutes plus the deltas of `adjust ... spent` lines in that week, grouped by the card's type.

### session.json

```json
{ "id": "a81bc", "start": "2026-12-12T12:06:00-05:00", "alerted_warn": false, "alerted_over": false }
```

Elapsed time is always computed from the wall clock against `start`, never from a running counter.

## Board, columns and movement rules

Columns, left to right:

| Column | Meaning |
| --- | --- |
| Inbox | Captured ideas waiting for triage. Triage means sending a card to Next, or parking it in Someday. |
| Next | Committed, not started. |
| Active | What the user is working on now. Sessions run only here. |
| Review | Cards that used up their time budget and need a decision. Shown only when the overrun feature is on or the column holds cards. |
| Someday | Parked. Rendered dimmed so it does not read as completed. It is the rightmost column. |

**Ordering.** Within a column, cards display sorted by priority (`p1` first, cards without a priority last, ties keep file order). Sorting is display-only: the file order is not rewritten. A card that moves into a column is appended to the end of that column in the file.

**Priority.** `p1`, `p2`, `p3`. Set with `1`, `2`, `3`, cleared with `0`, or in the card editor. The label is always shown on the card.

### Movement

| Key | Effect |
| --- | --- |
| `L` / `H` | Move the card one column right or left along Inbox, Next, Active, Review. Review is skipped when hidden. At either end, show a message and do nothing. |
| `H` on a Someday card | Send it back to Inbox for triage. `L` on Someday does nothing. |
| `p` | Park in Someday from any column, Inbox included. |
| `d` | Mark done from Next, Active, Review or Someday: remove from `board.md`, append to `done.md`. Not allowed from Inbox. |
| `x` | Drop from Inbox, Review or Someday: remove from `board.md`, append to `dropped.md`. From Next or Active show "park it or finish it" and do nothing. |
| `c` | In Review only. See the overrun feature. |
| `a` | Capture a new idea: one-line title prompt, then a one-line type picker over `[types] list` with `[types] default` preselected (arrows or `h`/`l` to move, a digit to pick directly, Enter to confirm, Esc back to the title). Appended to the end of Inbox, then selected. |
| `t` | Change the selected card's type with the same picker. |

**Gates** (apply only when the related feature is on, see Optional features):

- Entering Next from Inbox or Someday, with appetite on: if the card has no appetite, prompt for hours and set it, then move. A blank or `0` answer sets `appetite:0` (no limit), so the card is not asked again.
- Entering Active, with the cap on: refuse with a message if Active already holds the cap.

**Running session.** Moving, parking, completing or dropping a card that has the running session stops the session first, without the next-up prompt.

**Selection.** The cursor follows a card moved with `H`/`L`. After done, drop or park, stay in the same column: select the next card, else the previous one, else the nearest non-empty column, trying the left side first. `p` on a card already in Someday does nothing.

## TUI layout, look and key bindings

### Layout, top to bottom

1. **Board.** One equal-width column per visible column, each with a header: `NAME count`, or `ACTIVE 2/3` when the cap is on (amber when full). If the terminal is too narrow for all columns at 20 characters each, scroll horizontally so the cursor column stays visible.
2. **Detail pane** for the selected card: title (bold); a meta line (`type · pN · due MM-DD · 4.5h spent`, or `4.5h of 6h (was 4h)` when appetite is on); the first line of the description; up to three next-up items (`› item`, with `(+N more)` on the third) when that feature is on; a dim hint line listing the keys that apply to this column.
3. **Message line.** One line, colored by kind (ok green, warning peach, info blue, dim). It clears on the next keypress.
4. **Prompt line,** only while asking something (capture, hours).
5. **Status line.** Left: `board.md · sorted by priority`. Right: `inbox N · done this week N · ? help`.

The running session is shown in the tmux bar, not in the app. See tmux integration.

### Card row

`● p1 title`. The dot (green) shows only on the card with the running session. The priority label is red for p1, yellow for p2, dim for p3. Titles truncate with an ellipsis. With appetite on, a second line shows a six-cell burn bar and hours: `▰▰▰▰▱▱ 4.5h/6h`, amber once spent reaches the appetite. Next and Active cards with no limit show `4.5h · no limit`.

### Palette (Catppuccin Mocha)

| Use | Hex |
| --- | --- |
| Background | `#1e1e2e` |
| Status and bar background | `#181825` |
| Selection and surface | `#313244` |
| Text | `#cdd6f4` |
| Dim text | `#9399b2` |
| Selection accent, info | `#89b4fa` |
| OK, running | `#a6e3a1` |
| Warning, 80% | `#fab387` |
| p2 | `#f9e2af` |
| p1, over limit | `#f38ba8` |
| Tmux session tag | `#cba6f7` |

The palette must live in one theme struct so it can be swapped.

### Keys

| Key | Action |
| --- | --- |
| `h j k l`, arrows | Move the cursor. `j`/`k` within a column, `h`/`l` across columns, skipping empty ones. |
| `H` `L` | Move the card left or right (see movement rules). |
| `1` `2` `3` `0` | Set priority, or clear it. |
| `s` | Start or stop the session on the selected Active card. |
| `e`, `i`, `Enter` | Edit the card in `$EDITOR`. |
| `a` | Capture an idea. |
| `d` `p` `x` `c` | Done, park, drop, continue (Review). |
| `w` | Weekly review view, if enabled. |
| `D` | Completed view. |
| `f` | Open `board.md` in `$EDITOR`. |
| `?` | Help overlay listing these keys. |
| `q` | Close an open view. Otherwise quit. |
| `Esc` | Close an open view or cancel a prompt. |

Views (`?`, `w`, `D`) are full-pane overlays. Pressing the same key, `Esc` or `q` closes them, and pressing another view key switches directly.

## Sessions and time tracking

A session is a timed stretch of work on one card.

- **One at a time, only in Active.** `s` on an Active card starts a session. `s` on the card with the running session stops it. `s` on any other card while one runs shows "A session is running on \<title>. Stop it first." `s` on a card outside Active shows "Sessions run on cards in Active. Send this one there first."
- **Start.** Write `session.json`, append a `start` line to `sessions.log`, refresh the tmux bar (`tmux refresh-client -S`). With the next-up feature on and a non-empty list, show `Picking up: item · item · item (+N)` in the message line.
- **Stop.** Elapsed minutes = now minus `start`, rounded to the nearest minute. Add it to the card's `spent`, append a `stop` line, delete `session.json`, refresh the tmux bar. Then, in this order: the next-up editor (if that feature is on), then the overrun check (if that feature is on).
- **Survives the TUI.** Quitting the TUI never stops a session. Starting the TUI with a session already running just shows it.
- **Forgotten sessions.** On TUI start, if the running session is older than `sessions.stale_hours` (default 4), ask: `Session on <title> has run H:MM. Stop at (HH:MM, empty = now)>`. Stopping at an earlier time logs the shorter duration. This is a small addition beyond the mockup and is recommended.
- **Fixing time by hand.** Edit `spent` in the card editor, or edit `board.md` directly. The editor path appends an `adjust` line to the log. A direct file edit is also valid and is not logged.
- **Display.** Elapsed time as `H:MM`. Totals as hours with one decimal.
- **Only the card's own session counts.** Moving a card off Active, parking, finishing or dropping it ends its session as a stop (see movement rules).

## Editing cards and next-up lists

The TUI never edits text itself. It writes a temporary file, suspends, runs the user's editor, then reads the file back and validates it.

**Editor selection:** `editor` in config, else `$VISUAL`, else `$EDITOR`, else `vi`. Use the TUI framework's suspend-and-exec facility so the terminal state is restored on return. For vim and nvim, pass `+startinsert!` and `+$` in the next-up case only (see below).

**Temp file:** `$XDG_RUNTIME_DIR` or `$TMPDIR`, named `kb-<id>.kbedit`. The distinct extension lets the user key their own editor config to it.

### Card editor

```text
title: migrate log triage to ripgrep
type: automation
p: 1
due: 2026-12-18
appetite: 6
spent: 4.5
---
Replace the grep pipeline in triage.sh. Benchmark against last week's logs.
--- next
- date-range filter in filters.sh
- port the 3rd and 4th filters
```

| Field | Rule |
| --- | --- |
| `title` | Required. |
| `type` | One of `[types] list`, shown in a `# type is one of: …` comment under the field. The card's existing type is always accepted, so off-list types survive an edit. |
| `p` | `1`, `2`, `3`, or empty. |
| `due` | `YYYY-MM-DD` or empty. |
| `appetite` | Hours. Shown only when appetite is on. Empty or `0` means no limit. |
| `spent` | Hours, `>= 0`. Always shown. |
| after `---` | Description, free text, until a `--- next` line. |
| after `--- next` | One next-up item per line, ` -  ` prefix optional. Shown only when next-up is on. |

**Side effects on save.**

- Changed `spent`: append `adjust #id spent <old> -> <new>` to the log.
- Changed `appetite`: append `adjust #id appetite <old> -> <new>`. If the card has no time spent yet, or no `original`, set `original` to the new value.
- Everything else only rewrites the card.

**Validation errors.** Reopen the editor with the same content and a first line `# error: <message>`, as git does for commit messages. Remove that line before parsing.

**Cancel.** The editor exits non-zero (`:cq` in vim) or the file is unchanged: change nothing.

### Next-up editor (on stopping a session)

Opened with the card's existing items as `- item` lines plus one empty ` -  ` line, cursor at the end in insert mode. The question it answers: what do you plan to do next time? Delete what you finished, add what is left.

- Saved list = non-empty lines with any leading `-`, `*`, or `- [ ]` removed.
- Cancel or unchanged: keep the earlier list and continue. Show "Skipped. The earlier list is unchanged."
- Saving an empty file clears the list.

### Optional nvim snippet for the user's own config

The mockup let the user press `q` to cancel. The real tool cannot change the user's editor, but this mapping in their nvim config gives the same behavior in kb buffers:

```lua
vim.api.nvim_create_autocmd({ "BufRead", "BufNewFile" }, {
  pattern = "*.kbedit",
  callback = function()
    vim.bo.filetype = "markdown"
    vim.keymap.set("n", "q", "<cmd>cq<cr>", { buffer = true })
  end,
})
```

## Optional features and their rules

Five features, all off by default and set under `[features]` in config. A feature that is off is invisible: no columns, labels, prompts or file tags appear for it, and the tool never mentions it. The mockup's "Minimal" preset is the all-off state.

| Feature | Config | Needs |
| --- | --- | --- |
| Next-up list | `next_up = true` | none |
| Appetite and burn | `appetite = true` | none |
| Cap on Active | `active_cap = 3` (0 means no cap) | none |
| Overruns go to Review | `overrun_review = true` | appetite |
| Weekly review view | `weekly_review = true` | none |

### Next-up list

When a session stops, open the next-up editor. When a session starts, show the list in the message line. The detail pane shows up to three items. The editor and `board.md` carry the list (`next:` block). With the feature off, existing `next:` blocks are preserved in the file but not shown.

### Appetite and burn

Appetite is the hours a card deserves, decided before starting, as in Shape Up: cut scope rather than extend time.

- Show the burn bar and `spent/appetite` on cards, and the `of` figure in the detail pane.
- Apply the hours prompt into Next under movement rules.
- An appetite that is unset or `0` means no limit: sessions still add to `spent`, and cards show `4.5h · no limit` instead of a burn bar. No alerts, no overrun to Review.
- Drive the tmux alerts at `alerts.warn_at` (default 0.8) and `alerts.over_at` (default 1.0) of the appetite. Spent includes the running session's elapsed time.
- `original` records the first appetite. It is written only when the appetite differs from it.

### Cap on Active

With `active_cap = N`, a card cannot enter Active when Active already holds N. The header shows `ACTIVE n/N`, amber at N. Message: "Active is full (3/3). Park or finish something first." The cap also applies to `c` (continue) from Review.

### Overruns go to Review

After a session stops (and after the next-up editor closes), if the card is in Active and `spent >= appetite`, move it to Review with the message "Used 8.5h of 8h. Moved to Review for a decision." The Review column appears.

In Review, the user decides:

- `c` continue: prompt `continue with how many more hours>` (default 2). New appetite = spent + the hours entered. Set `original` to the old appetite if absent. Append `extend #id +2h (6h -> 8h)` to the log. Move to Active, unless the cap is full, in which case refuse. The final file line keeps `original:` next to the new `appetite:` so the user can compare the first estimate to the last.
- `p` park, `x` drop, `d` done, as in any column.

### Weekly review view

See the views section.

## Completed view and weekly review

Both are read-only, full-pane, monospaced text views, scrollable with `j`/`k` and closed with `Esc` or `q`. Weeks are ISO weeks, Monday to Sunday. All times come from `done.md`, `board.md` and `sessions.log`.

### Completed view (`D`, always available)

Sections, in order:

1. **Header:** `COMPLETED  N tasks, X.Xh tracked`.
2. **By type:** per type, task count, total hours, average hours per task. Sorted by total hours, descending.
3. **Finished per week:** one row per week, newest first, a bar and a count.
4. **Estimates vs. actual** (only with appetite on): how many finished within the original estimate (spent no more than 110% of `original`) out of those with an original; how many were extended at least once; the average of (spent divided by original) minus one, as a signed percentage.
5. **All completed, newest first:** date, type, priority, title, time spent, and with appetite on `est 2h` or `est 2h -> 4h` when extended.

### Weekly review (`w`, needs `weekly_review`)

Sections, in order:

1. **Time this week:** hours per type for the current week, with bars scaled to the largest.
2. **Needs a decision (over appetite):** cards in Review with spent and appetite, and the keys `c p x`.
3. **Stale:** cards outside Inbox with no `stop` event in `review.stale_days` (default 14). A card with no stop events counts from its `added` date.
4. **Inbox:** the count of ideas waiting to be triaged.
5. **Due within 7 days:** cards with a `due` date inside the next seven days, excluding Someday, soonest first.

If the feature is off, `w` shows "The weekly review page is switched off."

## CLI commands

The binary is `kb`. Global flag: `--profile <name>` (also `KB_PROFILE`).

| Command | Behavior |
| --- | --- |
| `kb` | Open the TUI. |
| `kb add [--type T] <text...>` | Append an idea to Inbox (type `[types] default` or `--type`, which must be in the list; new `id` and `added`), print nothing, exit 0. Works while the TUI is open: take the file lock, append, release. |
| `kb capture` | Read one line from the terminal with a short prompt (` idea:  `), then do the same as `kb add`. Empty input adds nothing. Used by the tmux popup binding. |
| `kb status` | Print one line for the tmux status bar and exit. Never starts the TUI. See tmux integration. |
| `kb completed` | Print the completed view as plain text. |
| `kb review` | Print the weekly review as plain text, if the feature is on. |
| `kb doctor` | Validate `board.md` against the grammar and report problems with line numbers. Also report a running session older than `sessions.stale_hours`. |
| `kb config path` | Print the config file location. |

Exit codes: 0 success, 1 runtime error, 2 usage error. All commands read config from `~/.config/kb/config.toml` (or `$XDG_CONFIG_HOME`).

Not in v1 but worth leaving room for: `kb start <id>` and `kb stop` so a session can be stopped from a tmux key without opening the board.

## tmux integration and alerts

The user wants the running session visible at the top of the terminal in every window, an alert at 80% of the appetite, and two shortcuts that work from anywhere. tmux provides all four. Suggested `~/.tmux.conf` (the user will review it; none of this has been run yet):

```tmux
set -g status-position top
set -g status-interval 5
set -g status-right-length 120
set -g status-right '#(kb status) %H:%M'

# open the board over whatever is on screen
bind -n M-k display-popup -E -w 90% -h 85% 'kb'
# capture an idea from anywhere, one-line popup
bind -n M-a display-popup -E -w 60 -h 4 -T ' idea ' 'kb capture'
```

`bind -n` is the root table, so `Alt+k` and `Alt+a` work in every window and also inside nvim. If they collide with the user's nvim mappings, use a prefix binding instead.

### `kb status`

Prints one line of tmux-formatted text and exits. It must be fast and must never fail loudly: on any error print nothing.

| State | Output |
| --- | --- |
| No session | `#[fg=#9399b2]no session` |
| Session, under 80% or appetite off | `#[fg=#a6e3a1]● <title> 1:30  ▰▰▰▱▱▱ 4.5h/6h` (bar and hours only with appetite on) |
| At or past `warn_at` | The same text on background `#fab387`, foreground `#1e1e2e` |
| At or past `over_at` | The same text on background `#f38ba8`, foreground `#1e1e2e` |

Escape every `#` in the title as `##`. Truncate long titles to about 40 characters. End with `#[default]`.

### Alerts

`kb status` runs every 5 seconds from tmux, so it is also the alert trigger. That works even when the board is closed.

1. Read `session.json` and compute spent plus elapsed against the appetite. Skip if appetite is off or the card has none.
2. At `warn_at` and `alerted_warn` is false: set it true in `session.json`, then show a toast on every attached client: `tmux display-message -c <client> -d 8000 'kb: "<title>" is at 80% of its appetite (4.8h of 6h)'`. Get the clients from `tmux list-clients -F '#{client_name}'`.
3. At `over_at` and `alerted_over` is false: the same, with the text `used its full appetite`. If a session starts already past a threshold, fire the highest one once.
4. Also print a terminal bell (`\a`) to the client tty for each alert, if the user enables it with `alerts.bell = true`.
5. Optional `alerts.notify_command` (for example a Windows toast from WSL) runs once per alert with the message as its last argument. Off by default.

The TUI also runs `tmux refresh-client -S` after starting or stopping a session so the bar updates immediately. Ignore failures when not inside tmux.

## Config, profiles and sync

`~/.config/kb/config.toml`:

```toml
profile  = "work"           # or "personal"; overridden by --profile / KB_PROFILE
data_dir = "~/notes/work"
editor   = ""               # empty = $VISUAL, $EDITOR, then vi
theme    = "catppuccin-mocha"

[features]
next_up        = false
appetite       = false
active_cap     = 0          # 0 = no cap
overrun_review = false      # requires appetite
weekly_review  = false

[alerts]
warn_at        = 0.8
over_at        = 1.0
bell           = false
notify_command = ""

[sessions]
stale_hours    = 4

[review]
stale_days     = 14
```

If `overrun_review` is true and `appetite` is false, treat appetite as on and warn once in `kb doctor`.

### Profiles and sync

- Profiles are fully separate: own data directory, own state directory, no shared files. A profile lives on exactly one machine. The same machine may hold both profiles.
- The tool does no syncing, and no data directory is ever a git repository (see Version control and data handling). Moving a profile to another machine is a manual copy.
- Work-profile data is potentially employer data. It stays on the work machine, and is copied elsewhere only to a place the employer allows.

### Concurrency and safety

- Writes to `board.md` take an advisory lock (`<data_dir>/.lock`), write a temp file in the same directory, then rename it over the original.
- Before every write, re-read the file. If it changed since the last read (for example the user edited it in nvim, or `kb add` ran), merge by card `id`: keep the outside change and re-apply this operation.
- While the TUI runs, watch `board.md` (inotify or a one-second mtime poll) and reload on change, keeping the cursor on the same card `id`.
- If `board.md` fails to parse, show the first error with its line number and refuse to write. Never truncate or reformat a file that does not parse.

## Version control and data handling

The `kb` source code lives in a git repository. The user's data never does: no profile's data directory, state directory or config file is ever committed, to any remote, by this project or by the tool.

### Layout

| What | Where | In git? |
| --- | --- | --- |
| Source code, docs, tests, synthetic fixtures | the repo, for example `~/src/kb` | Yes |
| Cards, logs, done list | `~/notes/<profile>/` | Never |
| Running session, snapshots | `~/.local/state/kb/<profile>/` | Never |
| Config | `~/.config/kb/config.toml` | Never |

The tool must not create, require or suggest a git repository for the data directory. It never runs `git` on it and never writes a `.git` or `.gitignore` there.

### Guardrails

1. **Repo `.gitignore`** lists the data file names (`board.md`, `done.md`, `dropped.md`, `sessions.log`, `session.json`, `*.kbedit`, `config.toml`) and a scratch directory `.dev-data/`, so an accidental local run with a data directory inside the repo cannot be staged.
2. **Pre-commit hook and CI check** fail if any staged file matches those names outside `testdata/`.
3. **Warn on a data directory inside a git work tree.** On TUI start and in `kb doctor`, walk up from `data_dir` looking for a `.git` entry. If found, show a one-time warning in the message line and make `kb doctor` exit 1. Do not block, because the user may have a reason.
4. **Fixtures are synthetic.** Everything under `testdata/` uses invented card titles. Development and tests point `KB_DATA_DIR` at a temporary directory, never at a real profile.
5. **The building agent must not read, copy, print or commit the contents of the user's real data directories.** Develop against fixtures only. This matters most for the work profile, which may hold employer data.

### Repository practices

- Trunk-based: `main` always builds and passes tests. Short-lived branches per feature or phase, small commits, one logical change each.
- Semantic version tags (`v0.1.0` and up) and a `CHANGELOG.md`. `kb --version` prints the version and commit, injected at build time.
- CI runs unit tests, the linter, and the hygiene check from guardrail 2.
- File-format changes must stay readable by older data. Readers ignore unknown tags and lines. A change that needs a rewrite ships as `kb migrate`, which first copies the files to `<state>/snapshots/` and prints what it will change.

### Backups (decision for the user)

Because the data is not in git, it has no history. Atomic writes, `dropped.md` and the append-only logs cover accidents, but not a bad edit discovered next week or a dead disk. Suggested default: once a day, when the TUI starts, copy the data files into `<state>/snapshots/YYYY-MM-DD/` and keep the latest 14. This stays on the same machine and out of git. Off-machine backup is left to the user, and for the work profile only to somewhere the employer allows.

## Architecture and build plan

**Recommended stack.** Go, with Bubble Tea, Lip Gloss and Bubbles for the TUI. It builds to one static binary, starts fast enough for `kb status` every 5 seconds, and handles suspending to `$EDITOR` (`tea.ExecProcess`). Rust with ratatui is an equal alternative. Avoid Python for the `status` path because interpreter startup would be paid every 5 seconds. This is the user's call; see open decisions.

**Modules.**

| Module | Responsibility |
| --- | --- |
| `store` | Parse and write `board.md`, `done.md`, `dropped.md`, `sessions.log`. Locking, atomic writes, lossless round trip. |
| `rules` | Pure functions: sorting, movement gates, overrun check, time math, weekly statistics. No I/O. |
| `session` | `session.json`, elapsed time, stale-session recovery. |
| `editor` | Temp files, card-edit and next-up formats, validation, running `$EDITOR`. |
| `tui` | Board, detail pane, overlays, key handling, theme. |
| `tmuxint` | `kb status` formatting, alert thresholds, `display-message`, `refresh-client`. |
| `cli` | Subcommands and config loading. |

Keep `rules` free of terminal and file dependencies so every behavior in this spec can be tested with plain unit tests.

**Phases.** Each phase should end with something the user can run daily.

| Phase | Deliverable |
| --- | --- |
| 1. Core | `store` with golden round-trip tests; board view; movement; priority; capture (`kb add`, `kb capture`); `$EDITOR` card editing; sessions with `session.json` and `sessions.log`; `kb status`; `done.md` and the completed view; `f` opens the file. |
| 2. Features | Next-up list and editor; appetite and burn; alerts; Active cap; overrun to Review with continue and `original`; weekly review. |
| 3. Polish | Stale-session recovery; external-change reload; `kb doctor`; `dropped.md`; tmux config docs; narrow-terminal scrolling. |

Ask the user to confirm the open decisions below before starting phase 1.

## Acceptance checks

Each item should be covered by an automated test unless marked manual.

**Files**

- [ ] Parsing then writing an unchanged `board.md` is byte-identical, including unknown lines and blank lines.
- [ ] Editing one card rewrites only that card's lines.
- [ ] A title containing a colon (`fix: retry logic p:1`) parses with `p` as a tag and the rest as title.
- [ ] A token with an unknown key stops tag parsing and stays in the title.
- [ ] `4.5h`, `4.5`, `270m` and `4h30m` all parse to 270 minutes and are written as `4h30m`.
- [ ] A card without `id` gets one on first load, and the same one afterwards.

**Board**

- [ ] Cards display sorted by priority with unprioritized last, and the file order is unchanged.
- [ ] `H`/`L` follow Inbox, Next, Active, Review (Review only when visible). `H` on Someday goes to Inbox. `L` on Someday does nothing.
- [ ] `p` parks from every column, including Inbox.
- [ ] `x` works from Inbox, Review and Someday, appends to `dropped.md`, and is refused from Next and Active.
- [ ] `d` moves the card to `done.md` with the date, and is refused from Inbox.

**Sessions**

- [ ] Starting is refused outside Active and while another session runs.
- [ ] Stopping adds the rounded elapsed minutes to `spent` and writes `stop` to the log.
- [ ] Kill the TUI mid-session and restart: the session is still running with the correct elapsed time.
- [ ] Moving, parking, finishing or dropping the running card stops its session first.
- [ ] A session older than `stale_hours` triggers the stop-at prompt on TUI start.

**Editing**

- [ ] A validation error reopens the editor with a `# error:` first line, and the content is preserved.
- [ ] A non-zero editor exit, or an unchanged file, changes nothing.
- [ ] Changing `spent` writes an `adjust` log line, and the weekly total moves by the difference.

**Optional features**

- [ ] With every feature off, no appetite, next-up, cap or Review UI appears, and files written have no `appetite` or `original` tags for new cards.
- [ ] Cap: a fourth card cannot enter Active, and `c` from Review is also refused when full.
- [ ] Overrun: stopping a session past the appetite moves the card to Review, after the next-up editor if that is on.
- [ ] Continue: sets `original` once, writes an `extend` log line, and the file shows both `appetite:` and `original:`.

**tmux and CLI**

- [ ] `kb status` finishes in under 30 ms and prints each state in the tmux section, with `#` escaped.
- [ ] Each alert fires exactly once per session, even when `kb status` runs hundreds of times.
- [ ] `kb add` while the TUI is open adds the card within a second and keeps the cursor on its current card.
- [ ] Twenty parallel `kb add` calls lose no lines.
- [ ] Completed and weekly views match hand-computed numbers on a fixture.
- [ ] Manual: the popup bindings, the toast, and the editor round trip work in the user's real tmux and nvim.
- [ ] The binary makes no network connections.

**Repository**

- [ ] The pre-commit hook and CI check fail when a file named `board.md`, `done.md`, `dropped.md`, `sessions.log` or `session.json` is staged outside `testdata/`.
- [ ] `kb doctor` exits 1 and the TUI warns once when `data_dir` is inside a git work tree.
- [ ] The tool never creates `.git` or `.gitignore` in a data directory, and never runs `git` there.
- [ ] Any format migration copies the data files to the snapshots directory before changing anything.
- [ ] Every test uses fixtures under `testdata/` or a temporary `KB_DATA_DIR`.

## Open decisions and future work

### Decisions to confirm with the user before phase 1

| Decision | Spec's default | Alternative |
| --- | --- | --- |
| Language and stack | Go with Bubble Tea | Rust with ratatui |
| Visible `id:` and `added:` tags in `board.md` | Yes, because logs and merges need stable ids. The mockup showed none. | Keep ids in a sidecar file, at the cost of fragile matching |
| `H` on a Someday card | Back to Inbox for triage | Straight to Next |
| `x` (drop) | Immediate, with a copy in `dropped.md` | Ask for confirmation |
| `q` | Quits the app when no view is open | Only closes views |
| Feature defaults | All off | Some on |

### Mockup-only behavior (do not implement)

- `t` advances a demo clock by 30 minutes.
- The simulated tmux bar, the fake nvim window, and the `Alt+a` / `Alt+k` chips are illustrations of the real tmux bindings.
- The in-page vim editor with `:w`, `:wq` and `q` imitates `$EDITOR`. The real tool delegates to the user's own editor.
- The features panel stands in for the `[features]` config table.
- `f` showed the raw file in an overlay. The real tool opens it in `$EDITOR`.
- The mockup's `q` closed the board popup. In the real tool the popup closes when `kb` exits.
- Files in the mockup show hours with one decimal. Real files store exact minutes.

### Future work

- **Asana import.** The user's company uses Asana. A later `kb import asana` could pull tickets assigned to the user into Inbox, tagged `ref:asana:<gid>`, deduplicated by that tag. It should be one-way (never write back), run only in the work profile, and read its token from the environment or a keychain, never from the config file. The user should confirm the company allows personal API tokens first.
- `kb start <id>` and `kb stop` for stopping a session from a tmux key.
- Operating-system notifications through `alerts.notify_command`.
- Per-type filters and a search view.
