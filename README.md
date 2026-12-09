# Quiet

Quiet is a macOS website blocker under development. This branch provides a local **policy preview**. The preview daemon never changes networking. A separate [opt-in hosts experiment](docs/HOSTS-TRIAL.md) can change system networking for five minutes and requires [recovery preparation](docs/RECOVERY.md). A lock protects a simulated session through the API only. Engine health is always UNAVAILABLE, including in JSON.

## Supported target

Apple Silicon MacBooks running macOS 14 Sonoma or newer. Run `make verify-macos` in a native arm64 terminal to check the build, deployment metadata, race tests and daemon restart. Compatibility is pending native validation. See the [release matrix](docs/MAC-VALIDATION.md).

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

The daemon serializes mutations and persists a version-one preview JSON snapshot in SQLite. It evaluates recurring windows on request and checks due changes every five seconds. The private directory limits socket access. The owner can still edit state. There is no privileged installation, peer authentication, clock hardening, network backend, production schema migration, audit trail, import/export, service catalog or schedule removal yet. Doctor currently reports preview state only. A full-week recurring schedule may never become editable. See the [decision record](docs/ADR-001.md) before working on enforcement.

Stop the foreground daemon with Ctrl-C. All preview data lives in ~/.quiet-preview. Move that directory aside after stopping the daemon to archive it. No system recovery is necessary for this build.

[Requirements](PRD.md) · [Mac validation](docs/MAC-VALIDATION.md)
