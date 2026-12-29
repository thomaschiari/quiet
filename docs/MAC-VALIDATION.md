# Phase 0 validation and recovery gate

Sonoma 14.5 (23F79), arm64, Go 1.27.4 passed the original two-binary preview verification, restart smoke test and manual five-minute lock test. The separate [hosts trial](HOSTS-TRIAL.md) was exercised on the same Mac. See the observations below. Run make smoke first. Record OS build, architecture, browser versions, network, VPN and secure DNS settings. The optional probe sends unauthenticated HTTPS requests to the two hosts supplied and prints resolver and curl observations locally.

```sh
sh scripts/probe-macos.sh instagram.com example.org
sh scripts/probe-macos.sh www.instagram.com example.org
```

Record a reachable baseline before testing a candidate. Repeat during enforcement and after removal. An HTTP error still demonstrates reachability. A timeout or an unavailable IPv6 route alone proves nothing. Compare with the same network and a working unrelated control.

| Scenario | Evidence required | Result |
|---|---|---|
| Arc, Little Arc, Safari, Chrome, Firefox | Fresh navigation, private profile, warm tab and existing stream in each applicable mode | Pending |
| Apex, www, unseen subdomain, shared address neighbor | Explicit coverage and unrelated site intact | Pending |
| DNS and transport | IPv4/6, encrypted DNS, HTTP/3, direct IP, proxy, VPN, network switch | Pending |
| Developer tools | Git, SSH, Docker, package installs, localhost and sign-in work | Pending |
| Lifecycle | Sleep, kill, reboot, overlapping expiry, clock jump, interrupted apply | Pending |
| Recovery | CLI and daemon unavailable, foreign rules and concurrent hosts edits survive | Pending |
| Compatible update | Atomic bundle exchange, active locks and original deadlines, new recurring window, failed restart rollback, unchanged unrelated hosts entries | Native CI exchange and simulated control flow; installed Sonoma test pending |

## Before any privileged change

Obtain explicit authorization on a disposable Mac with console admin access. Inventory existing configuration, ownership and hashes. Prepare an independently executable, reviewed recovery tool for the specific backend and test it against fixtures first. Require authentication and confirmation. Stop only Quiet's service, remove only its uniquely identified entries and anchor, preserve foreign edits, validate configuration and compare against inventory. Never flush global PF state or blindly restore an old hosts file. Verify control and target reachability and record recovery locally. If ownership is ambiguous, stop and inspect the diff. This is a design checklist. A verified backend-specific recovery procedure remains a prerequisite for installation.

## Apple Silicon release matrix

Run `make verify-macos` on each OS. Record the exact build and chip. Verify Little Arc manually using the scenarios above on each supported major version. Repeat on new macOS releases before claiming compatibility. A deployment target alone cannot prove runtime behavior.

| Native arm64 OS | Build and socket smoke | Browser and recovery |
|---|---|---|
| 14 Sonoma (minimum) | All three binaries passed verification on 14.5 | Little Arc trial passed, both sites restored after Ctrl-C |
| 15 Sequoia | Pending | Pending |
| 26 Tahoe | Pending | Pending |

GitHub [retired the macOS 14 hosted image](https://github.blog/changelog/2026-10-01-github-actions-macos-14-runner-image-retirement/). Keep a separate Sonoma release check. Do not run privileged network experiments on shared CI runners.

## Sonoma trial observations · 2026-12-08

User report for 6f72a4d on macOS 14.5 (23F79), arm64, Go 1.27.4. The helper installed its entries and the user confirmed that the tested sites were blocked. Ctrl-C triggered the removal message. Running recover afterward returned without a reported error. This exercised recovery with no expected entries remaining.

The user confirmed Little Arc was tested and both Instagram and YouTube were immediately accessible after Ctrl-C. Still open are an unrelated control, automatic expiry and a clean hosts diff. Recovery from an interrupted process with entries still present remains unverified on macOS.
