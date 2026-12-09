# Quiet

A local website blocker for Apple Silicon Macs running Sonoma 14 or newer. The installed command is **quietly**. The development command **quiet** still opens the isolated preview unless you pass `--system`.

## Start here

Read [system scope and recovery](docs/SYSTEM.md) first. Use a trusted checkout and a native terminal with Go 1.24+, CGO and the Xcode Command Line Tools. Run make as your daily user.

```sh
make install
```

Answer **yes** to add `quietly` to your PATH. The installer creates a user-owned link to the root-owned program. If needed it offers to append ~/.local/bin to PATH in your zsh or Bash profile. Open a new terminal or run `export PATH="$PATH:$HOME/.local/bin"` in the current one. If you decline, use `/private/var/db/quiet/bin/quietly`. For other shells add ~/.local/bin manually. Existing commands are never overwritten.

### Set up a week

```sh
quietly create afternoons youtube.com --days daily --from 2pm --to 4pm --enable
quietly create work instagram.com --days weekdays --from 10am --to 1pm --enable
quietly
```

These examples immediately enable the schedules and lock any window already underway. Omit `--enable` to review first. Run `quietly enable work` when ready. Times use the Mac's time zone at creation. Supply `--timezone America/Sao_Paulo` to pin it explicitly. Use daily, weekdays, weekends, mon-fri or mon,wed,fri. The start is inclusive and the end exclusive. Overnight windows belong to the starting day. The daemon evaluates the union every five seconds.

```sh
quietly schedule list work
quietly schedule add work --days weekdays --from 14:00 --to 16:00
quietly schedule set work 2 --days mon,wed,fri --from 2:30pm --to 4pm
quietly schedule remove work 2
quietly show work
```

Only unlocked sessions can be edited. Numbers are one-based and can change after removal. Replace the last window using set. Omitted days default to daily. Avoid recurring windows covering the entire week because they never become editable.

### Start a timer

```sh
quietly create focus reddit.com youtube.com --manual --enable
quietly start focus --duration 90m
quietly extend focus --duration 30m
quietly doctor
```

Use `quietly status --json` for scripts or `NO_COLOR=1 quietly` for plain text. Run `quietly completion --help` for shell completions. Status displays the next change in each schedule's pinned zone. Doctor lists verified hosts records. Browser coverage depends on name resolution and existing connections.

### Maintenance

Use `make update` from a reviewed new checkout. **Do not uninstall to upgrade.** The updater refuses active or pending locks, including permanent sessions. It keeps the UID and session database in place and attempts rollback on startup failure. See [maintenance and clock limits](docs/SYSTEM.md#updates). Use `make uninstall` to archive an inactive installation. A fresh install starts empty.

## Try the preview

Use Go 1.24+ with CGO enabled, a C compiler (Xcode Command Line Tools on macOS), and make. Run as your normal user.

```sh
make test
make smoke
bin/quietd
```

The smoke test builds both binaries and uses a temporary home. Leave the daemon running for this example in a second terminal from the same checkout.

```sh
bin/quiet create social --always
bin/quiet add social instagram.com threads.net
bin/quiet enable social
bin/quiet create streaming --days mon-sun --from 22:00 --to 19:00 --timezone America/Sao_Paulo
bin/quiet add streaming netflix.com
bin/quiet enable streaming
bin/quiet create focus --manual
bin/quiet add focus youtube.com netflix.com
bin/quiet enable focus
bin/quiet start focus --duration 1h30m
bin/quiet status --json
bin/quiet request-change social --remove threads.net
bin/quiet pending social
```

Use `schedule add NAME --days mon-fri --from 08:00 --to 10:00` while inactive. Windows include the start and exclude the end. Weekdays identify the start day. Use 00:00 to 24:00 for a full day. Supply an explicit IANA zone if the system symlink cannot be resolved. Enable manual sessions before starting them. Only a positive extension can move an active manual deadline. A replacement permanent change starts a fresh 48 hours.

## Boundaries

Both modes serialize mutations and persist SQLite snapshots. Preview uses user-owned state and never edits networking. System mode has a separate root-owned database and verifies the connecting UID. Cross-reboot clock integrity, migration tooling, audit history and import/export remain open. A recurring schedule covering the entire week may never become editable.

Stop the foreground daemon with Ctrl-C. All preview data lives in ~/.quiet-preview. Move that directory aside after stopping the daemon to archive it. No system recovery is necessary for preview.

[Requirements](PRD.md) · [Mac validation](docs/MAC-VALIDATION.md)
