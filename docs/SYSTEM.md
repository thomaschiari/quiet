# System daemon alpha

The five-minute trial worked in Little Arc on macOS 14.5. Access returned immediately after Ctrl-C. The preceding system build completed a manual Instagram session, removed its managed entries at expiry and uninstalled on Sonoma 14.5. This release still needs native validation of the clock, maintenance workflows and reboot behavior. Start on an isolated Apple Silicon Mac or VM with console administrator access. Read recovery instructions first.

## Install and verify

Use a reviewed checkout in a native arm64 terminal as the intended daily user. Have Go 1.24+, CGO and Apple Command Line Tools available. Stop any standalone trial. Avoid machines with other hosts managers, custom ACLs or flags, local HTTP listeners, or managed networking. The trial and daemon should never run together.

```sh
make install-dry-run
before=$(mktemp)
cp /private/etc/hosts "$before"
sh scripts/probe-macos.sh www.instagram.com example.org
sh scripts/probe-macos.sh www.youtube.com example.org
make install
q() { /private/var/db/quiet/bin/quiet --system "$@"; }
q doctor
```

The dry run builds and tests locally, including a temporary user-only preview. It makes no system installation. The optional probes make direct HTTPS requests and bypass configured proxies. Skip them where direct access is inappropriate. Run make as yourself. Only the installation step requests sudo. The initial policy is empty. No preview sessions are imported. To use the checkout CLI instead, run `./bin/quiet --system status`. With no flag it always contacts the preview socket.

## First real session

```sh
q create check --manual
q add check instagram.com youtube.com
q enable check
q start check --duration 5m
q status
q delete check
```

The deletion should fail with exit 3. Closing Terminal leaves this session running. Test fresh Little Arc and Safari windows, a previously open tab and the unrelated control. After the timer expires allow up to five seconds for reconciliation, then run the following in the original shell.

```sh
q doctor
diff -u "$before" /private/etc/hosts
q delete check
```

Expect no verified names, restored browsing, an empty diff and successful deletion. Test reboot and recovery on a disposable installation before using permanent sessions. Smoke test launchd restart during a second session with `sudo launchctl kickstart -k system/local.quiet.daemon` and repeat the status and browsing checks. Neither reboot nor crash recovery has been proven by the standalone trial.

## Scope and failure behavior

- The root daemon validates the local socket peer against the UID recorded at install. Anyone running as that user can create restrictions. Entries affect all users. Administrative ownership is retained.
- A registrable domain (for example, example.org or example.co.uk) includes the exact name plus common subdomains: www, m, mobile, app, web, api, login, accounts, auth and about. YouTube also includes youtu.be. Explicit subdomains remain exact. These are deterministic candidates, not an exhaustive discovery of live DNS records; no third-party lookup of blocklists is performed. List other hostnames individually. The engine does not block by shared IP address, change DNS settings, capture packets or send telemetry. Encrypted DNS, cached connections, unlisted hosts, proxies and IP access may bypass these rules. Unspecified addresses can reach local listeners on some systems.
- After a verified hosts rewrite (including expiry, repair and removal), and once on daemon startup, system mode invalidates the macOS DNS cache using dscacheutil and a HUP to mDNSResponder. Unchanged policies do not trigger repeated flushes. A failed flush is reported and retried on the next reconciliation. This does not clear browser-private caches or terminate established connections. Administrative cleanup still completes if the hosts removal is verified but cache invalidation fails; a warning is printed.
- HEALTHY indicates that the hosts records match the policy and no DNS flush failure is pending; it does not certify browser access. A daemon read checks the file without changing it. Every five seconds and at startup the daemon reconciles one union. It stages a copy, verifies content and basic metadata, then renames it. A foreign writer can race the last check. Conflicting aliases and ambiguous records stop replacement. The limit is 4096 expanded names and 4 MiB total file size.
- The SQLite snapshot commits first. Exit 7 on a mutation means the policy was saved, possibly locked, but hosts enforcement or DNS cache invalidation failed. The daemon retries. Inspect `q doctor --json` before any retry. Old rules may persist during failures. System mode uses the boot clock described below. Root can ultimately remove Quiet.
- Files live under /private/var/db/quiet with bin, a private state directory and quiet.sock. The service definition is /Library/LaunchDaemons/local.quiet.daemon.plist. Hosts records end with a reserved comment, # quiet-managed-v1. No shared firewall state is touched.

## Diagnostics

`quietly doctor` distinguishes configured active domains, expanded and verified hosts entries, and the most recent system DNS cache invalidation. It also samples up to 64 verified names via the CLI's local resolver, concurrently and with a two-second deadline. Only unspecified addresses (0.0.0.0 and/or ::) count as a blocking result; no addresses, errors, and timeouts are inconclusive. Any unexpected address produces exit 7. The output lists skipped names and explains that browser coverage is not verified. No HTTP requests are made. `quietly doctor --json` exposes the same evidence, including DNSCacheStatus, DNSCacheFlushedAt and Resolver. Preview makes no system probes. Status, ticks and administrative installation checks do not perform resolver probes.

## Updates

Run `make update` as the installing user. It verifies the build, stages the new binaries and checks locks twice, including once after launchd stops. A schedule that becomes active before the second check cancels the update. The database and authorized UID stay in place. A changed LaunchDaemon definition requires a separate migration. The installer asks about PATH after success if the link is missing. An existing link follows the new release.

A failed startup check triggers an attempt to restore the previous binaries and restart the service. No database rollback is performed. If killed midway, inspect the root-only state/release.* staging directory and service before retrying. If the maintenance guard survives a crash, first verify no installation, update or removal is running. An administrator can then use `sudo rmdir /private/var/run/local.quiet.maintenance` to clear the empty guard. Reboot also normally clears transient run data.

Permanent sessions prevent routine updates and uninstall until a delayed change takes effect. For example, `quietly request-change social --disable` begins the 48-hour wait. For a temporary block, wait for expiry or an inactive window. There is no force flag.

## Clock behavior

The system daemon and offline administrative checks share a persistent SQLite anchor for the macOS boot UUID and CLOCK_MONOTONIC_RAW. Sleep counts toward elapsed time. Wall-clock changes during a boot do not advance or rewind timers, weekly policy time or pending changes, even across daemon restarts. A difference over five seconds is shown in status. If the clock source fails the command fails closed. Preview uses wall time.

A new boot establishes a fresh wall-time reference. A deliberately incorrect clock across reboot can still change the result. This release does not use trusted external time. Initial installation or upgrade from a build without an anchor also trusts the current time.

## Removal

Run `make uninstall` from the checkout and type UNINSTALL. The user-level link is removed only when it still targets Quiet. The shared ~/.local/bin PATH entry is retained. It checks for active locks before stopping the service and again while holding the daemon lock. Active sessions prevent normal removal. A successful removal archives the installation under a new root-only /private/var/db/quiet-archive.* directory. Reinstallation over an existing installation is refused.

## Administrative recovery

If the service fails, run the following from an administrator account. It works independently of the CLI and database. Confirm ARCHIVE and then RECOVER QUIET. This stops the service, removes only recognized Quiet records and archives its state.

```sh
sudo /bin/sh /private/var/db/quiet/state/remove.sh recovery
```

If the script is missing, startup failed partway through installation, or markers are ambiguous, inspect `sudo launchctl print system/local.quiet.daemon`. If loaded, stop it using `sudo launchctl bootout system/local.quiet.daemon`. Verify it is unloaded. Move only the Quiet plist out of /Library/LaunchDaemons before reboot. Use `sudoedit /private/etc/hosts` to remove only verified Quiet mappings ending in the reserved comment. Preserve unrelated lines. Compare with the preflight copy, check access and archive the Quiet directory in a root-only location. Never replace the whole hosts file with a stale copy.
