# Development preview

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

Further reading includes the [product requirements](../PRD.md), [hosts engine decision](ADR-001.md) and [macOS validation notes](MAC-VALIDATION.md).
