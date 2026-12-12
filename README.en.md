# claude-status-line

A status line for [Claude Code](https://claude.com/claude-code) that runs on **Windows, macOS and Linux**. It is a single executable with no dependencies (no Node, Python or .NET required).

[Versão em português](README.md)

```
my-project │ ⎇ main │ Opus 5.5 │ ctx 42% ███░░░ 83.5k/200k │ cache 42.5k expires 3m20s │ 5h 23% resets 2h10m │ 7d 61% resets 3d0h │ $1.23 │ $2.46/h │ ↓ 182k ↑ 41.5k
```

| Segment | What it shows |
|---|---|
| `dir` | Working directory (folder name only, or the full path with `~`) |
| `git` | Current branch (short hash on detached HEAD), `↑N` commits to push and `↓N` to pull from the remote (e.g. `⎇ main ↑2 ↓1`); optional `*` when there are changes |
| `model` | Model in use, colored by family (Opus / Sonnet / Haiku) |
| `ctx` | % of the context window used, progress bar and used/total tokens (e.g. `ctx 13% █░░░░░ 132.8k/1M`). Green below 50%, yellow below 80%, red above |
| `cache` | Tokens in the *prompt cache* and **how long until it expires**. Turns yellow in the last minute and, once expired, shows in **bold red** (`⚠ expired`): the next message will cost more |
| `five_hour` | 5-hour usage limit and time until reset |
| `seven_day` | Weekly (7-day) usage limit and time until reset |
| `cost` | Accumulated session cost in USD |
| `cost_rate` | Cost per hour (`$2.46/h`), computed over the total session duration (including pauses); only shown after 1 minute |
| `tokens` | Input (`↓`) and output (`↑`) tokens accumulated in the session |
| `duration` | Session duration |
| `lines` | Lines added / removed in the session |
| `version` | Claude Code version |
| `width` | Diagnostic: detected terminal width (`↔ 120`). See [Responsive mode](#responsive-mode-adapts-to-the-terminal-size) |

By default `dir`, `git`, `model`, `ctx`, `cache`, `five_hour`, `seven_day`, `cost`, `cost_rate` and `tokens` are shown; `duration`, `lines` and `version` are extras you enable in the config. You pick which segments appear and in what order. Segments whose data is not available (for example usage limits, when your plan does not report them) are simply omitted.

## Installation

### 1. Download the binary

From the [Releases](../../releases) page, get the file for your system:

| System | File |
|---|---|
| Windows (Intel/AMD) | `claude-status-line_<version>_windows_amd64.zip` |
| Windows (ARM) | `claude-status-line_<version>_windows_arm64.zip` |
| macOS Apple Silicon (M1–M4) | `claude-status-line_<version>_darwin_arm64.tar.gz` |
| macOS Intel | `claude-status-line_<version>_darwin_amd64.tar.gz` |
| Linux x86_64 | `claude-status-line_<version>_linux_amd64.tar.gz` |
| Linux ARM64 | `claude-status-line_<version>_linux_arm64.tar.gz` |

Not sure which Mac you have? Run `uname -m`: `arm64` = Apple Silicon, `x86_64` = Intel.

Extract it (`tar -xzf file.tar.gz` on macOS/Linux; right-click → Extract All on Windows).

### 2. Run the built-in installer

**macOS / Linux**

```sh
./claude-status-line install
```

> **macOS:** if you see *"Apple could not verify…"*, see [the fix below](#macos-apple-could-not-verify-warning). In short: `xattr -d com.apple.quarantine ./claude-status-line`.

**Windows (PowerShell)**

```powershell
.\claude-status-line.exe install
```

`install`:

1. copies the executable to `~/.claude/claude-status-line/` (on Windows, `%USERPROFILE%\.claude\claude-status-line\`);
2. adds the `statusLine` key to `~/.claude/settings.json`, **preserving** your other settings;
3. backs up the original `settings.json` (`settings.json.bak-YYYYMMDD-HHMMSS`).

If a `statusLine` from another tool already exists it **refuses** and tells you; use `install --force` to replace it (the backup is still created).

### 3. Restart Claude Code

Done. To try it without opening Claude Code: `./claude-status-line --demo`.

### macOS: "Apple could not verify…" warning

When opening or installing the downloaded binary, macOS may show:

> *Apple could not verify "claude-status-line" is free of malware that may harm your Mac or compromise your privacy.*

**This is expected and does not mean anything is wrong with the program.** macOS flags every file downloaded by a browser as "quarantined" and only opens without a warning what is signed and notarized by Apple (which requires a paid Apple Developer account). This project is open source, so you can inspect the code and the release's `checksums.txt`. Pick **one** of the options below.

**Option 1: Terminal (fastest)**

In the folder where you extracted the archive:

```sh
xattr -d com.apple.quarantine ./claude-status-line
./claude-status-line install
```

If the warning persists (or `xattr` complains), clear the flag from everything extracted:

```sh
xattr -cr .
```

**Option 2: System Settings (no Terminal)**

1. Try to open/run `claude-status-line` once, so macOS records the block and you can dismiss the dialog.
2. Open **System Settings → Privacy & Security**.
3. Scroll to the **Security** section. You will see a message saying `claude-status-line` was blocked: click **Open Anyway** and confirm with your password or Touch ID.
4. Run `./claude-status-line install` again and confirm if macOS asks.

> On older macOS versions the path is **System Preferences → Security & Privacy → General → Open Anyway**.

**Option 3: download from the Terminal (no warning)**

Files downloaded with `curl` do not get the quarantine flag. Replace `v1.0.0` with the version you want, and use `darwin_amd64` on Intel Macs (`uname -m` shows `x86_64`):

```sh
curl -LO https://github.com/isaahmdantas/claude-status-line-multiplataforma/releases/download/v1.0.0/claude-status-line_v1.0.0_darwin_arm64.tar.gz
tar -xzf claude-status-line_v1.0.0_darwin_arm64.tar.gz
./claude-status-line install
```

`install` already clears the quarantine flag on the copy it places in `~/.claude/claude-status-line/`, so once installed Claude Code runs it without a warning. Finished installing? You can delete the `.tar.gz` and the extracted folder: the program lives in `~/.claude/claude-status-line/`.

### Manual installation

If you prefer not to use the installer, put the executable anywhere and add this to `settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "/path/to/claude-status-line"
  }
}
```

On Windows use forward slashes (`C:/Users/you/.claude/claude-status-line/claude-status-line.exe`) and quote the path if it contains spaces.

### Build from source

Requires [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/isaahmdantas/claude-status-line-multiplataforma.git
cd claude-status-line-multiplataforma
go build -o claude-status-line .
./claude-status-line install
```

To build packages for every platform: `scripts/build.sh v1.0.0` (output in `dist/`).

### Update

> **Tip: command not found?** The installer puts the program in `~/.claude/claude-status-line/`, which is not on your `PATH`. In the examples below, use the full path (macOS/Linux: `~/.claude/claude-status-line/claude-status-line`; Windows: `%USERPROFILE%\.claude\claude-status-line\claude-status-line.exe`) or create an alias:
>
> ```sh
> # macOS (zsh)
> echo "alias claude-status-line='~/.claude/claude-status-line/claude-status-line'" >> ~/.zshrc && source ~/.zshrc
> # Linux (bash)
> echo "alias claude-status-line='~/.claude/claude-status-line/claude-status-line'" >> ~/.bashrc && source ~/.bashrc
> ```

```sh
claude-status-line update --check   # only checks whether a newer version exists
claude-status-line update           # downloads and installs the latest version
```

The command queries the latest release on GitHub, downloads the package for your system, **verifies its SHA-256** against the release's `checksums.txt` and replaces the binary installed in `~/.claude/claude-status-line/`. Your `settings.json` and your config are not touched, and the new version takes effect on the next status line refresh (no need to restart Claude Code). If the checksum verification fails, nothing is changed. Use `update --force` to reinstall the current version.

Details:

- `update` requires the tool to be already installed (`install`);
- on macOS, the binary downloaded by `update` does not get the quarantine flag, so the Gatekeeper warning does **not** appear;
- on Windows a `claude-status-line.exe.old` file may be left behind (a running executable cannot be deleted); it is removed on the next update.

> **If you are on v1.0.0:** the `update` command exists from v1.1.0 on. For that transition, update manually once: download the new package from the [Releases](../../releases) page, extract it and run `./claude-status-line install` (it replaces the installed binary and keeps your settings). After that, always use `update`.

### Uninstall

```sh
claude-status-line uninstall
```

Removes the `statusLine` entry from `settings.json` (only if it is this tool's), the binary and the cache state file. Your config file is kept.

## Configuration

Everything is optional. To create an example file:

```sh
claude-status-line init-config
```

It creates `~/.claude/claude-status-line.json`:

```json
{
  "segments": ["dir", "git", "model", "ctx", "cache", "five_hour", "seven_day", "cost", "cost_rate", "tokens"],
  "separator": " │ ",
  "language": "en",
  "cache_ttl_seconds": 300,
  "dir_style": "base",
  "ctx_style": "full",
  "responsive": true,
  "git_ahead_behind": true,
  "git_dirty": false
}
```

| Field | Values | Default | Description |
|---|---|---|---|
| `segments` | list of names from the table above | see above | Which segments to show and in what order |
| `separator` | text | `" │ "` | Separator between segments |
| `language` | `"pt-BR"`, `"en"` | detected from `LC_ALL`/`LANG`; else `en` | Label language (`expires`/`expira`, `resets`/`reseta`) |
| `color` | `true`, `false` | `true` | ANSI colors. The `NO_COLOR` variable always disables them |
| `cache_ttl_seconds` | number | `300` | Prompt cache lifetime: `300` (5 min) or `3600` (1 h) |
| `dir_style` | `"base"`, `"full"` | `"base"` | Folder name only, or the full path (with `~`) |
| `ctx_style` | `"full"`, `"compact"` | `"full"` | `full`: percentage + bar + tokens (`13% █░░░░░ 132.8k/1M`); `compact`: percentage only |
| `git_ahead_behind` | `true`, `false` | `true` | Shows `↑N`/`↓N` next to the branch (only if it has an upstream). Runs `git status` on every refresh (0.8 s limit); turn off in very large repositories |
| `git_dirty` | `true`, `false` | `false` | Shows `*` when there are changes. Runs `git status` on every refresh (0.8 s limit); leave off in very large repositories |

> **Upgraded from an earlier version and have a config file?** The new segments (`cost_rate`, `tokens`) only show if they are in your `segments` list; just add them. Without a config file they show by default.

### Responsive mode (adapts to the terminal size)

The full line is about 160 columns wide. So it is not cut off in smaller terminals, the program detects the terminal width and **adapts the line**, in this order:

1. **reduces details**: drops the tokens from `ctx` (`83.5k/200k`) and `cache`, and the reset time of the limits;
2. **simplifies `ctx`** to the percentage only;
3. **drops segments**, from least to most important: `version`, `lines`, `duration`, `tokens`, `cost_rate`, `seven_day`, `five_hour`, `cost`, `cache`, `git`, `dir`, `ctx`. The model is the last to go;
4. as a last resort, truncates the text with `…`.

Example (same data at different widths):

```
200 columns: my-project │ Opus 5.5 │ ctx 42% ███░░░ 83.5k/200k │ cache 42.5k expires 4m59s │ 5h 23% resets 2h09m │ 7d 61% resets 2d23h │ $1.23 │ $2.46/h │ ↓ 182k ↑ 41.5k
110 columns: my-project │ Opus 5.5 │ ctx 42% │ cache expires 5m00s │ 5h 23% │ 7d 61% │ $1.23 │ $2.46/h │ ↓ 182k ↑ 41.5k
 70 columns: my-project │ Opus 5.5 │ ctx 42% │ cache expires 5m00s │ $1.23
 30 columns: Opus 5.5 │ ctx 42%
```

When you resize the window, the line adjusts on the next status line refresh.

**How the width is detected.** Claude Code does not report the width to the program, so it queries the terminal directly (`/dev/tty` on macOS/Linux, `CONOUT$` on Windows), falling back to the `COLUMNS` variable. A 6-column margin (`width_margin`) is reserved because Claude Code uses part of the row. If the width cannot be detected, the line is **left unchanged** (previous behavior).

**Check that it works in your terminal:**

```sh
~/.claude/claude-status-line/claude-status-line --width
# terminal width: 120 columns (source: controlling terminal)
```

To confirm detection also works *inside* Claude Code, temporarily add the `"width"` segment to your `segments` list: the bar will show `↔ 120`. If it shows `↔ ?`, the width was not detected there; in that case set `max_width` manually.

Options (all optional, in the JSON config):

| Field | Default | What it does |
|---|---|---|
| `responsive` | `true` | `false` turns adaptation off |
| `max_width` | `0` (detect) | Fixes the maximum width in columns (no margin). Can also be set with the `CLAUDE_STATUS_LINE_WIDTH` variable |
| `width_margin` | `6` | Columns reserved when using the detected width. Increase it if Claude Code still cuts the line; decrease it to use more space |

To preview the line at another width: `CLAUDE_STATUS_LINE_WIDTH=80 claude-status-line --demo`.

### Environment variables

| Variable | Effect |
|---|---|
| `CLAUDE_STATUS_LINE_CONFIG` | Alternative path to the config file |
| `CLAUDE_STATUS_LINE_LANG` | Forces the language (`pt-BR` or `en`) |
| `CLAUDE_STATUS_LINE_WIDTH` | Forces the width in columns (for testing or when detection does not work) |
| `CLAUDE_CONFIG_DIR` | Claude Code config directory (default `~/.claude`) |
| `NO_COLOR` | Disables colors |

A compact line, for example:

```json
{ "segments": ["dir", "git", "model", "ctx", "cost"], "separator": " · " }
```

## How it works

Claude Code runs the command configured in `statusLine` whenever the UI refreshes, sending a JSON document on **stdin** (model, directory, context usage, cost, limits…). Whatever is printed to **stdout** becomes the status line. This program only reads the JSON, builds the line and prints it. The status line itself never uses the network (only the `update` command, when you run it, queries GitHub) and **never fails**: on invalid input it prints a minimal line so your session is not disturbed.

To test by hand:

```sh
echo '{"model":{"display_name":"Opus"},"context_window":{"used_percentage":42}}' | claude-status-line
```

### The cache countdown

Anthropic's prompt cache expires after a period without use (5 minutes by default). Claude Code does not report that deadline, so the program **infers** it: it stores, per session, how many tokens were cached; when that number changes there was a new API call and the clock restarts. State lives in `~/.claude/claude-status-line-cache-state.json` (entries older than 24 h are discarded).

Two caveats:

- the countdown only updates when Claude Code redraws the status line, so it is not a live timer;
- after `⚠ expired`, the next message rebuilds the cache (costing more tokens), so keep an eye on it if you often leave a session idle.

## Troubleshooting

| Symptom | What to check |
|---|---|
| The line is cut off or wraps in the terminal | See [Responsive mode](#responsive-mode-adapts-to-the-terminal-size): run `--width`, use the `width` segment and tune `width_margin` or `max_width` |
| The bar does not appear | Restart Claude Code; confirm `statusLine` is in `settings.json`; run the command by hand |
| Odd characters (`⎇`, `│`) | Use a Unicode-capable font/terminal, or change `separator` in the config |
| Strange colors or `[38;5;…` codes | Set `"color": false` or `NO_COLOR=1` |
| `5h` / `7d` missing | Claude Code only sends these when available for your plan |
| `cache` missing | It only shows after the first response of the session that uses cache |
| macOS: "Apple could not verify…" | See [the macOS section](#macos-apple-could-not-verify-warning) (3 options) |
| `install` says another statusLine exists | Use `install --force` (a backup is created) |

## Development

```sh
go vet ./...
go test ./...
go run . --demo
```

Tests never touch your real `settings.json` (they use temp directories via `CLAUDE_CONFIG_DIR`). CI runs on Linux, macOS and Windows; pushing a `vX.Y.Z` tag makes GitHub Actions build and publish the binaries on the Releases page:

```sh
git tag v1.0.0 && git push origin v1.0.0
```

To add a new segment: implement a `segXxx` method in `render.go`, register its name in `segment()` and in `allSegments` (`config.go`), and document it in the table above.

## License

[MIT](LICENSE)
