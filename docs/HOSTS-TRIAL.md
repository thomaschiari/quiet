# Five-minute hosts experiment

The purpose is to find gaps before choosing a backend. This helper runs independently from session locks. There is no claim of browser-wide protection. Use an isolated Apple Silicon Sonoma or newer test Mac with console access. Read [recovery](RECOVERY.md) before proceeding. Never elevate quietd or run make with sudo.

## Preflight (ordinary account)

```sh
make verify-macos
./bin/quiet-trial plan
before=$(mktemp)
cp /private/etc/hosts "$before"
sh scripts/probe-macos.sh www.instagram.com example.org
sh scripts/probe-macos.sh www.youtube.com example.org
```

The probes make direct HTTPS requests without proxy settings. Skip them on networks requiring a proxy. Confirm the sites and control are reachable. Keep the terminal open. Do not proceed if another tool manages hosts, there are custom ACLs or file flags, or any other process might edit hosts concurrently. The helper checks for changes before atomic replacement, but independent writers can race the final rename. No global cache or firewall flush occurs.

## Opt-in administrator test

After reviewing the code and recovery process, run `sudo ./bin/quiet-trial start` and type `start`. This adds the displayed exact mappings for every local user. The unspecified addresses can reach local listeners on some systems. Use a test machine without local web listeners. For the first rehearsal interrupt with Ctrl-C and verify removal. Then repeat and wait for the full five minutes.

During each phase repeat the probes in a second terminal. Try fresh navigation to both www names in Little Arc, Safari and a private window. Check example.org and an already open video separately. Repeat after removal and compare `diff -u "$before" /private/etc/hosts` in the first terminal. No diff is expected unless unrelated changes occurred.

Record separate results for each client and IP family. A working control and a previously reachable target are essential. An HTTP response, even a 403, indicates reachability. Cached pages, established connections, secure DNS, proxies and unlisted subdomains can bypass this candidate. If it fails, record the gap rather than expanding to shared IP ranges.
