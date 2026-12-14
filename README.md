# kb

A terminal-first kanban board and time tracker for one developer's
self-directed work. Plain-text storage, vim-driven card editing, runs
inside (or outside) tmux. See `kb build spec.md` for the full design
spec this implements.

## Install

Requires Go 1.24+.

```sh
go install ./cmd/kb
```

or build locally and copy the binary somewhere on your `PATH`:

```sh
go build -o kb ./cmd/kb
cp kb ~/.local/bin/kb   # or wherever is on $PATH
```

## Quick start

```sh
kb add "try sqlite-vec for log search"   # drop an idea in Inbox
kb                                       # open the board
```

On first run `kb` creates its data directory (default
`~/notes/<profile>/`) and writes `board.md`, `done.md`, etc. there as
you use it. Nothing is committed to git, synced, or sent over the
network.

## Data and config

| What | Where |
| --- | --- |
| Cards, logs, done list | `~/notes/<profile>/` (`board.md`, `done.md`, `dropped.md`, `sessions.log`) |
| Running session | `~/.local/state/kb/<profile>/session.json` |
| Config | `~/.config/kb/config.toml` |

`board.md`, `done.md` and `dropped.md` are plain markdown — open them in
your editor, grep them, whatever. `kb` only rewrites the cards that
actually changed.

Pick a profile with `--profile <name>` or `KB_PROFILE=<name>`. Profiles
are fully separate (own data dir, own state dir) — handy for keeping
`work` and `personal` apart. For development/testing, point
`KB_DATA_DIR` / `KB_STATE_DIR` at a scratch directory instead of editing
your real config.

### config.toml

```toml
profile  = "work"
data_dir = "~/notes/work"
editor   = ""              # empty = $VISUAL, then $EDITOR, then vi
theme    = "catppuccin-mocha"

[features]
next_up        = false
appetite       = false
active_cap     = 0         # 0 = no cap
overrun_review = false     # requires appetite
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

[types]                    # the card types pickers offer
list    = ["idea", "feature", "fix", "chore", "automation", "experiment", "learning", "enabler", "doc"]
default = "idea"           # preselected on capture; must be in the list
show_icons = true          # Nerd Font icons per type; false if your font lacks them

[types.icons]              # optional: override or add icons ("" hides one)
# fix = ""
```

Leave out `[types]` to get the list above. The baseline types have icons
(idea , feature , fix , chore , automation , experiment ,
learning , enabler , doc ); a type with no icon shows a blank so
titles line up. Cards whose type isn't in the list keep it; only new
choices are checked.

Run `kb config path` to see where `kb` is looking for this file.

All five `[features]` are off by default. Flip one on to get its UI;
when a feature is off, `kb` never mentions it — no extra columns,
labels, or prompts.

| Feature | What it adds |
| --- | --- |
| `next_up` | A "next time" list per card, edited when you stop a session, shown in the detail pane. |
| `appetite` | A time budget per card (Shape Up style): burn bars and an hours prompt when a card enters Next. A blank or `0` appetite means no limit: sessions still add to `spent`, but there is no burn bar, alert or overrun. |
| `active_cap` | Caps how many cards can be in Active at once. |
| `overrun_review` | When a session stops and a card has used its full appetite, it moves to Review for a decision (`c`/`p`/`x`/`d`). Implies `appetite`. |
| `weekly_review` | The `w` overlay: time by type this week, cards needing a decision, stale cards, inbox count, upcoming due dates. |

## The board

Columns, left to right: **Inbox** → **Next** → **Active** → *Review*
(only shown once it's relevant) → **Someday**.

- `h j k l` / arrows — move the cursor (`j`/`k` within a column, `h`/`l`
  across columns, skipping empty ones)
- `H` / `L` — move the **card** left/right along Inbox → Next → Active
  → Review. `H` on a Someday card sends it back to Inbox for triage;
  `L` does nothing on Someday.
- `1` `2` `3` — set priority; `0` clears it
- `s` — start/stop a session on the selected card (only works in
  Active)
- `e`, `i`, `Enter` — edit the card in `$EDITOR`
- `a` — capture a new idea into Inbox: type the title, Enter, then pick
  a type (`←`/`→` or `h`/`l`, a number key to pick directly, Enter to
  confirm, Esc to go back to the title)
- `t` — change the selected card's type with the same picker
- `d` — mark done (not from Inbox)
- `p` — park in Someday (from anywhere)
- `x` — drop (Inbox/Review/Someday only; refused from Next/Active —
  park it or finish it instead)
- `c` — continue, in Review only: prompts for more hours and sends the
  card back to Active
- `w` — weekly review overlay (if enabled)
- `D` — completed view
- `f` — open `board.md` directly in `$EDITOR`
- `?` — help overlay
- `q` — close an open overlay, else quit
- `Esc` — close an overlay or cancel a prompt

Card editing always goes through your own `$EDITOR`/`$VISUAL` (or `vi`
as a last resort) — `kb` writes a temp `*.kbedit` file, suspends, and
reads it back when you save and quit. A validation error reopens the
editor with a `# error: ...` line at the top so you can fix and
continue.

## CLI commands

| Command | Does |
| --- | --- |
| `kb` | Open the TUI |
| `kb add [--type T] <text...>` | Append an idea to Inbox and exit — safe to run while the TUI is open. `--type`/`-t` must be in `[types] list`; default is `[types] default` |
| `kb capture` | Two-line popup: type a title, Enter, pick a type (used by the tmux popup) |
| `kb session` | Quick start/stop popup (used by `Alt+s`): with no session running, pick an Active card to start one; with one running, stop it and show a short review where you can edit the "left off" (next-up) list |
| `kb status` | Print one tmux-formatted status line and exit (fast, never fails loudly) |
| `kb completed` | Print the completed view as plain text |
| `kb review` | Print the weekly review as plain text (if enabled) |
| `kb doctor` | Validate `board.md`, flag a stale running session, warn if your data dir is inside a git repo |
| `kb config path` | Print the config file location |

Exit codes: `0` success, `1` runtime error, `2` usage error.

## tmux integration

Add to `~/.tmux.conf` (adjust if you use a non-default prefix table or
your terminal already binds `Alt+k`/`Alt+a`/`Alt+s`):

```tmux
set -g status-position top
set -g status-interval 5
set -g status-right-length 120
set -g status-right '#(kb status) %H:%M'

# open the board over whatever is on screen
bind -n M-k display-popup -E -w 90% -h 85% 'kb'
# capture an idea from anywhere, one-line popup
bind -n M-a display-popup -E -w 60 -h 4 -T ' idea ' 'kb capture'
# start a session (picker) or stop the running one (review), from anywhere
bind -n M-s display-popup -E -w 70 -h 18 -T ' session ' 'kb session'
```

`kb status` runs every 5 seconds from the status bar and doubles as the
alert trigger — it fires a toast (`tmux display-message`) once each
time a running session crosses `warn_at` or `over_at` of its appetite,
even if the board isn't open. Needs tmux 3.2+ for `display-popup`; `kb`
itself works fine outside tmux too, you just lose the bar and popups.

### Optional nvim mapping

The real editor is whatever `$EDITOR`/`$VISUAL` is — `kb` doesn't ship
its own vim emulation. This mapping in your nvim config makes `q` cancel
a `kb` edit buffer (`:cq`), mirroring what the design mockup showed:

```lua
vim.api.nvim_create_autocmd({ "BufRead", "BufNewFile" }, {
  pattern = "*.kbedit",
  callback = function()
    vim.bo.filetype = "markdown"
    vim.keymap.set("n", "q", "<cmd>cq<cr>", { buffer = true })
  end,
})
```

## Development

```sh
go build ./...
go vet ./...
go test ./...
```

Tests and local runs should never point at a real data directory — use
`KB_DATA_DIR` / `KB_STATE_DIR` env vars pointed at a temp dir, or the
fixtures under `testdata/`. `board.md`, `done.md`, `dropped.md`,
`sessions.log`, `session.json`, `*.kbedit` and `config.toml` are
gitignored outside `testdata/` on purpose — none of your actual notes
should ever end up in this repo's history.

## What's not here yet

Per the build spec's phase 3 (polish), not yet implemented: stale
running-session recovery prompt on TUI start, live reload when
`board.md` changes on disk while the TUI is open, `kb migrate` /
format-migration snapshots, and daily backup snapshots. The
git-work-tree check (`kb doctor`, and a warning before the TUI starts)
is in; it prints to the terminal before the board takes over the
screen rather than as a message-line toast once inside.
