# Using Quiet

## Weekly schedules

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

## Manual sessions

```sh
quietly create focus reddit.com youtube.com --manual --enable
quietly start focus --duration 90m
quietly extend focus --duration 30m
quietly doctor
```

Use `quietly status --json` for scripts or `NO_COLOR=1 quietly` for plain text. Run `quietly completion --help` for shell completions. Status displays the next change in each schedule's pinned zone. Doctor reports configured domains, expanded and verified hosts records, the last system DNS cache flush, and a bounded local resolver check. It cannot prove browser coverage or terminate connections already open.

## Domain coverage

Adding a registrable domain includes common hostnames such as www, m, app, web and api without needing to list them individually. Additional subdomains can be listed explicitly. Automatic expansion is best-effort; it does not discover every hostname or block URL paths. See [system scope](SYSTEM.md#scope-and-failure-behavior).

## Maintenance

Use `make update` from a reviewed new checkout. **Do not uninstall to upgrade.** Compatible updates work while sessions are active or changes are pending. The updater keeps the UID, database, boot-clock anchor and current hosts rules in place, atomically exchanges the binaries and checks the restarted daemon before committing. If startup fails, it attempts to restore the previous binaries without restoring old session data. Active locks still prevent normal uninstall. See [maintenance and clock limits](SYSTEM.md#updates). Use `make uninstall` to archive an inactive installation. A fresh install starts empty.


## Permanent sessions

Create and inspect the session before enabling it.

```sh
quietly create social instagram.com --always
quietly show social
quietly enable social
```

Enabling a permanent session locks it immediately. To disable it, run `quietly request-change social --disable`. Quiet keeps blocking for 48 hours from the request. Use `quietly pending social` to see the deadline, or `quietly cancel-change social` to keep the block.
