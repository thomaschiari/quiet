# Quiet

Quiet blocks distracting websites on your Mac. Set a focus timer, choose weekly hours, or keep a site blocked around the clock. Active sessions lock automatically.

## Install

You'll need an Apple Silicon Mac running macOS Sonoma 14 or later, Go 1.24 or later with CGO enabled, and the Xcode Command Line Tools.

```sh
git clone https://github.com/thomaschiari/quiet.git
cd quiet
make install
```

Run `make install` as your usual user. It asks for administrator access to install the background service, then offers to add `quietly` to your PATH. Choose yes and open a new terminal.

## Start a focus session

```sh
quietly create focus youtube.com --manual --enable
quietly start focus --duration 25m
quietly status
```

YouTube stays on the blocklist until the timer expires. For a recurring session, use the hours you want to block.

```sh
quietly create work reddit.com --days weekdays --from 10am --to 1pm --enable
```

Quiet uses system-wide hosts entries and includes common subdomains. Existing browser connections may remain active. [Schedules, permanent blocks and CLI commands](docs/USAGE.md) · [Updates, uninstall and recovery](docs/SYSTEM.md) · [Development preview](docs/DEVELOPMENT.md) · [Roadmap](ROADMAP.md) · [MIT license](LICENSE)
