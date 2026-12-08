# System daemon alpha

The five-minute trial worked in Little Arc on macOS 14.5. Access returned immediately after Ctrl-C. The installed service uses the same mappings and file replacement strategy. Its launchd lifecycle, automatic expiry, recovery and behavior after a real reboot still require native verification. Start on an isolated Apple Silicon Mac or VM with console administrator access. Read recovery instructions first.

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
- Instagram and YouTube apex rules also cover www and m. YouTube includes youtu.be. Other names are exact. List additional names individually. No PF, DNS reconfiguration, wildcard matching, cache flush, packet capture or remote telemetry. Encrypted DNS, cached connections, unlisted hosts, proxies and IP access may bypass these rules. Unspecified addresses can reach local listeners on some systems.
- HEALTHY verifies the managed hosts records only. A read checks the file without changing it. Every five seconds and at startup the daemon reconciles one union. It stages a copy, verifies content and basic metadata, then renames it. A foreign writer can race the last check. Conflicting aliases and ambiguous records stop replacement. The limit is 4096 expanded names and 4 MiB total file size.
- The SQLite snapshot commits first. Exit 7 on a mutation means the policy was saved, possibly locked, but file verification failed. The daemon retries. Inspect `q doctor --json` before any retry. Old rules may persist during failures. Deadlines currently use wall time. A clock change can affect them. Root can ultimately remove Quiet.
- Files live under /private/var/db/quiet with bin, a private state directory and quiet.sock. The service definition is /Library/LaunchDaemons/local.quiet.daemon.plist. Hosts records end with a reserved comment, # quiet-managed-v1. No shared firewall state is touched.

## Removal

Run `make uninstall` from the checkout. It checks for active locks before stopping the service and again while holding the daemon lock. Active sessions prevent normal removal. A successful removal archives the installation under a new root-only /private/var/db/quiet-archive.* directory. Reinstallation over an existing installation is refused.

## Administrative recovery

If the service fails, run the following from an administrator account. It works independently of the CLI and database. Confirm ARCHIVE and then RECOVER QUIET. This stops the service, removes only recognized Quiet records and archives its state.

```sh
sudo /bin/sh /private/var/db/quiet/state/remove.sh recovery
```

If the script is missing, startup failed partway through installation, or markers are ambiguous, inspect `sudo launchctl print system/local.quiet.daemon`. If loaded, stop it using `sudo launchctl bootout system/local.quiet.daemon`. Verify it is unloaded. Move only the Quiet plist out of /Library/LaunchDaemons before reboot. Use `sudoedit /private/etc/hosts` to remove only verified Quiet mappings ending in the reserved comment. Preserve unrelated lines. Compare with the preflight copy, check access and archive the Quiet directory in a root-only location. Never replace the whole hosts file with a stale copy.
