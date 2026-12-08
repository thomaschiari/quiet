# PRD — Quiet
### A minimal, persistent and tamper-resistant macOS website blocker

**Version:** 1.0  
**Status:** Ready for implementation  
**Platform:** macOS  
**Interface:** Command-line interface (CLI)  
**Distribution:** Local binary  
**Language:** Go

---

## 1. Product overview

Quiet is a lightweight, CLI-first website blocker for macOS designed to eliminate digital distractions through persistent, independently scheduled and non-interruptible blocking sessions.

The product is inspired by SelfControl but expands its functionality through multiple concurrent sessions, recurring schedules, permanent blocklists and stronger configuration immutability during active sessions.

Quiet must operate at the operating system level, independently of browser extensions, browser windows or browser-specific integrations.

The product is intended for technically proficient users who voluntarily want to restrict their own access to distracting websites while preserving the functionality of their professional computing environment.

### Product philosophy

- Easy to activate.
- Difficult to interrupt.
- Impossible to interrupt through normal application commands.
- Persistent across restarts.
- Independent of browsers.
- Minimal in implementation and interaction.
- Completely local.
- Predictable and reliable.

The user should spend as little time interacting with Quiet as possible. Once configured, the application should require virtually no maintenance.

---

## 2. Problem statement

Existing digital distraction blockers have several limitations:

- Browser extensions can be disabled.
- Browser-specific integrations may fail to cover alternative browser windows, such as Little Arc.
- Some applications allow active sessions to be interrupted.
- Some blockers require manual activation every day.
- Permanent restrictions and temporary restrictions cannot always coexist.
- Many products require subscriptions, accounts or unnecessary graphical interfaces.

SelfControl provides a strong foundation for persistent blocking but lacks the desired orchestration of multiple independently scheduled sessions.

Quiet should combine the persistence of SelfControl with a flexible scheduling and session management system.

---

## 3. Product goals

### Primary goals

1. Block websites independently of the browser.
2. Support multiple simultaneous blocking sessions.
3. Support permanent, recurring and manually initiated sessions.
4. Prevent active sessions from being edited, disabled or deleted.
5. Persist blocking state across application termination, logout and system restart.
6. Automatically enforce recurring schedules without user intervention.
7. Maximize friction against impulsive attempts to bypass restrictions.
8. Preserve normal access to unrelated websites and professional tools.
9. Provide a minimal, intuitive CLI.
10. Avoid external services, subscriptions and dependencies on cloud infrastructure.

### Non-goals

- Graphical user interface.
- Mobile application.
- Cross-device synchronization.
- User accounts.
- Analytics or productivity dashboards.
- Browsing history collection.
- Browser extensions.
- Application usage tracking.
- AI-powered recommendations.
- Protection against a determined administrator with unrestricted system access.
- Kernel modifications or disabling macOS security protections.

---

## 4. Core user stories

### Permanent blocking

As a user, I want Instagram and other selected social networks to remain blocked indefinitely, without having to activate a new session every day.

### Recurring blocking

As a user, I want streaming platforms to remain inaccessible during working hours and become available automatically during designated leisure periods.

### Manual blocking

As a user, I want to initiate a three-hour focus session and be unable to interrupt it until the timer expires.

### Concurrent blocking

As a user, I want permanent social media restrictions and temporary entertainment restrictions to coexist independently.

### Configuration immutability

As a user, I want to be unable to edit or remove restrictions while they are active, even if I change my mind.

### Persistence

As a user, I want restarting my computer, closing my terminal or terminating the CLI to have no effect on active restrictions.

### Deliberate reconfiguration

As a user, I want to retain the ability to make intentional configuration changes without creating an immediate escape mechanism for active restrictions.

---

## 5. Session model

A session is an independently configured collection of blocked domains and an associated activation policy.

Quiet must support an arbitrary number of sessions.

### 5.1. Permanent sessions

Permanent sessions remain active continuously.

Example:

```yaml
name: social
enabled: true
schedule:
  type: always
domains:
  - instagram.com
  - facebook.com
  - threads.com
  - tiktok.com
  - x.com
```

Permanent sessions do not have a normal expiration date.

Because they never become naturally inactive, they require a dedicated delayed reconfiguration mechanism, described in Section 8.

### 5.2. Recurring sessions

Recurring sessions activate automatically according to a weekly schedule.

Example:

```yaml
name: entertainment
enabled: true
schedule:
  type: recurring
  timezone: America/Sao_Paulo
  days:
    - mon
    - tue
    - wed
    - thu
    - fri
  windows:
    - start: "00:00"
      end: "19:00"
    - start: "22:00"
      end: "24:00"
domains:
  - netflix.com
  - primevideo.com
  - disneyplus.com
```

Requirements:

- Support multiple daily windows.
- Support different days of the week.
- Support overnight windows crossing midnight.
- Support schedules covering weekends.
- Support explicit IANA time zones.
- Automatically handle overlapping windows.
- Support schedules covering 24 hours.

The default time zone should be captured from the system when creating a session and stored explicitly.

Changing the system time zone must not prematurely terminate an active session.

### 5.3. Manual sessions

Manual sessions activate when explicitly started by the user.

Example:

```yaml
name: deep-work
enabled: true
schedule:
  type: manual
domains:
  - youtube.com
  - reddit.com
```

Activation:

```bash
quiet start deep-work --duration 3h
```

Once activated, the session must remain locked until its expiration.

Supported duration formats:

- `30m`
- `2h`
- `1h30m`
- `24h`
- `7d`

Invalid or ambiguous durations must be rejected.

---

## 6. Session states

Each session must expose one of the following states:

| State | Description |
|---|---|
| DISABLED | Session exists but is not enabled |
| INACTIVE | Session is enabled but outside its active window |
| LOCKED | Session is active and cannot be modified |
| CHANGE_PENDING | Permanent session remains locked while a delayed change is pending |

`CHANGE_PENDING` must retain the same enforcement and immutability guarantees as `LOCKED`.

### Runtime health

Enforcement health must be tracked independently from session state.

Possible health values:

- HEALTHY
- DEGRADED
- UNAVAILABLE

A session may be logically locked while enforcement is degraded.

Quiet must never report that a domain is effectively blocked when the blocking engine has failed.

---

## 7. Session immutability

Session immutability is a fundamental product invariant, not an optional feature.

All mutation rules must be enforced by the privileged daemon.

The CLI must not be trusted to enforce security-sensitive behavior.

### Operation matrix

| Operation | Inactive | Active |
|---|---|---|
| View configuration | Allowed | Allowed |
| View status | Allowed | Allowed |
| Add domains | Allowed | Denied |
| Remove domains | Allowed | Denied |
| Modify schedule | Allowed | Denied |
| Rename session | Allowed | Denied |
| Disable session | Allowed | Denied |
| Delete session | Allowed | Denied |
| Shorten duration | N/A | Denied |
| Extend duration | N/A | Allowed |
| Create another session | Allowed | Allowed |

Extending a session must never cause its effective expiration to occur earlier.

Recurring sessions with overlapping or adjacent windows must remain continuously locked throughout the combined active interval.

There must be no normal-purpose override flag, including:

- `--force`
- `--ignore-lock`
- `--skip-validation`

Administrative recovery must be a separate operation from normal session management.

### Atomicity

Every mutation must be validated against the authoritative current session state at the moment it is committed.

The daemon must prevent race conditions between scheduled activation and configuration changes.

Starting multiple CLI processes simultaneously must not enable a bypass.

---

## 8. Permanent session reconfiguration

Permanent sessions present a unique challenge because they never naturally expire.

Quiet must implement a mandatory cooling-off mechanism.

### Default cooling-off period

48 hours.

### Behavior

When a user requests a change to a permanent session:

1. The daemon records the proposed change.
2. The existing session remains fully active.
3. A mandatory 48-hour waiting period begins.
4. The existing restrictions cannot be reduced during the waiting period.
5. Once the waiting period expires, the daemon atomically applies the previously approved change.
6. The event is recorded in the local audit log.

The pending configuration must not be mutable after submission.

Replacing a pending request must restart the full cooling-off period.

Cancelling a pending request is allowed because it preserves existing restrictions.

### Example

```bash
quiet request-change social \
  --remove instagram.com
```

Expected output:

```text
Change scheduled.

Session: social
Current restrictions: unchanged
Effective change: remove instagram.com
Cooldown: 48 hours

The change cannot take effect early.
```

The same mechanism must apply to disabling or deleting a permanent session.

There must be no immediate permanent-session unlock command.

For additional restrictions, the user can create another session without modifying the active permanent session.

---

## 9. Concurrent session enforcement

The blocking engine must enforce the union of all active session blocklists.

Formally:

```text
effective_blocklist =
  UNION(domains of all active sessions)
```

Example:

```text
social:
  instagram.com
  reddit.com

deep-work:
  reddit.com
  youtube.com

Effective blocklist:
  instagram.com
  reddit.com
  youtube.com
```

When `deep-work` expires, `reddit.com` must remain blocked because the `social` session is still active.

The blocking engine must never maintain conflicting independent copies of network rules for each session.

The daemon owns a single authoritative effective blocklist, computed from all active sessions.

Updates must be applied without temporarily clearing unrelated active restrictions.

---

## 10. CLI specification

Executable name:

```text
quiet
```

All commands, flags, errors and technical documentation should be written in English.

### 10.1. Installation and diagnostics

```bash
quiet version
quiet doctor
quiet help
```

`quiet doctor` must report:

- Daemon availability.
- Daemon version.
- Database accessibility.
- Scheduler health.
- Blocking engine health.
- Active enforcement rules.
- Configuration inconsistencies.
- Potential networking conflicts.

Diagnostics must be read-only.

### 10.2. Session creation

```bash
quiet create social --always

quiet create entertainment \
  --from 08:00 \
  --to 19:00 \
  --days mon-fri

quiet create deep-work --manual
```

New sessions should be disabled by default, allowing configuration before activation.

Permanent sessions become locked immediately upon being enabled.

### 10.3. Domain management

```bash
quiet add social instagram.com
quiet add social threads.com

quiet add entertainment \
  netflix.com \
  primevideo.com \
  disneyplus.com

quiet remove entertainment netflix.com

quiet domains social
```

Domain management operations must be rejected when the target session is active.

### 10.4. Session management

```bash
quiet enable social
quiet disable entertainment

quiet start deep-work --duration 3h

quiet extend deep-work --duration 1h

quiet delete entertainment

quiet list
quiet show social
quiet status
```

Disabling or deleting an active session must fail.

### 10.5. Schedule management

```bash
quiet schedule add entertainment \
  --from 08:00 \
  --to 19:00 \
  --days mon-fri

quiet schedule add entertainment \
  --from 22:00 \
  --to 08:00 \
  --days mon-sun

quiet schedule list entertainment
quiet schedule remove entertainment <window-id>
```

Schedule modification must be allowed only when the session is inactive.

### 10.6. Permanent session changes

```bash
quiet request-change social --remove instagram.com
quiet request-change social --disable
quiet request-change social --delete

quiet pending social
quiet cancel-change social
```

### 10.7. Configuration portability

```bash
quiet export --output quiet.yaml
quiet import --file quiet.yaml
```

Import operations must respect all session locking rules.

Configuration imports must not overwrite, reset or replace active sessions.

Import validation must complete before any mutations are committed.

### 10.8. Machine-readable output

Relevant read-only commands should support:

```bash
quiet status --json
quiet list --json
quiet show social --json
```

This enables future scripting and integrations without requiring a GUI.

---

## 11. CLI experience

The default output should be concise, readable and actionable.

Example:

```text
$ quiet status

QUIET

Daemon:    running
Engine:    healthy
Sessions:  3
Domains:   18 blocked

SESSION         STATE       NEXT TRANSITION
social          LOCKED      Permanent
entertainment   LOCKED      Today, 19:00
deep-work       INACTIVE    Manual activation

All active sessions are immutable.
```

Example of a rejected mutation:

```text
$ quiet remove entertainment netflix.com

Error: session "entertainment" is locked.

Unlocks at: 19:00
Remaining:  3h 24m

Active sessions cannot be modified.
```

### Exit codes

Define stable exit codes for automation:

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Unexpected internal error |
| 2 | Invalid arguments |
| 3 | Session locked |
| 4 | Session not found |
| 5 | Daemon unavailable |
| 6 | Insufficient permissions |
| 7 | Enforcement failure |
| 8 | Configuration conflict |

No unnecessary animations, interactive dashboards or decorative terminal elements.

---

## 12. Technical architecture

Quiet must use a client-daemon architecture.

```text
                 User
                   |
                   v
             quiet (CLI)
                   |
             Unix socket
                   |
                   v
          quietd (root daemon)
                   |
       +-----------+-----------+
       |           |           |
   Scheduler    Session      State
                Manager      Store
       |           |           |
       +-----------+-----------+
                   |
            Policy Engine
                   |
           Blocking Engine
                   |
          macOS Networking
```

### 12.1. Technology stack

- Go.
- Cobra for CLI commands.
- SQLite for persistent state.
- JSON-based IPC.
- Unix domain sockets.
- launchd for daemon lifecycle management.
- Native macOS networking primitives.
- Makefile for build and installation workflows.
- Go standard testing framework.

Prefer minimal dependencies and reproducible builds.

No runtime dependency on Homebrew should be required after installation.

### 12.2. CLI client

The CLI must:

- Run without root privileges for normal operations.
- Parse and validate command arguments.
- Communicate with the daemon.
- Render daemon responses.
- Contain no authoritative session state.
- Have no direct access to protected network configuration.

Replacing or deleting the CLI executable must not affect active enforcement.

### 12.3. Privileged daemon

Executable:

```text
quietd
```

Responsibilities:

- Session lifecycle management.
- Schedule evaluation.
- Mutation validation.
- Persistent state management.
- Effective blocklist computation.
- Network enforcement.
- Enforcement integrity checks.
- Local audit logging.
- Recovery after crashes and restarts.

The daemon should expose a narrowly scoped IPC interface.

It must not expose arbitrary shell execution or generic privileged filesystem operations.

### 12.4. IPC security

- Use a local Unix domain socket.
- Authenticate clients using operating system peer credentials.
- Restrict access to the explicitly authorized local user.
- Validate all incoming requests.
- Apply request size limits.
- Reject unknown commands and malformed payloads.
- Serialize conflicting mutations.
- Do not expose TCP listeners or remote management endpoints.

---

## 13. Blocking engine

The blocking engine is the most important technical component of Quiet.

### 13.1. Functional requirement

Blocking must occur independently of browser extensions or browser integrations.

A blocked domain must remain inaccessible through:

- Arc.
- Little Arc.
- Safari.
- Chrome.
- Firefox.
- Private and incognito browsing.
- Alternative browser profiles.
- Command-line HTTP clients.

Browser independence must be demonstrated through integration tests, not assumed from the chosen architecture.

### 13.2. SelfControl reference

The implementation agent should study the existing SelfControl project before implementing the blocking engine.

Repository:

https://github.com/SelfControlApp/selfcontrol

CLI documentation:

https://github.com/SelfControlApp/selfcontrol/wiki/Running-SelfControl-from-the-Terminal

Study specifically:

- Privileged daemon architecture.
- Network blocking implementation.
- Hosts file management.
- Packet Filter integration.
- Domain and address resolution.
- Persistent block state.
- Recovery after reboot.
- Enforcement integrity checks.
- Removal and restoration of network rules.

SelfControl is a reference implementation, not necessarily a runtime dependency.

Its single-active-block model must not constrain Quiet's multi-session architecture.

Respect the project's GPL-3.0 license. If implementation code is reused or adapted, comply with all applicable licensing requirements.

### 13.3. Initial implementation strategy

Investigate a hybrid approach using:

1. Managed entries in `/etc/hosts`.
2. Dedicated macOS Packet Filter rules where appropriate.
3. Domain resolution and refresh mechanisms.
4. Explicitly isolated Quiet-owned network configuration.

The implementation agent must validate this strategy on the target macOS version before committing to it.

If it proves insufficient, investigate a local DNS filtering mechanism or Apple's Network Extension framework.

Do not implement browser extensions as a workaround.

### 13.4. Domain matching

Support:

- Exact domains.
- Apex domains and their subdomains.
- Domain wildcard semantics.
- Domain normalization.
- Internationalized domain names.
- IPv4 and IPv6, where applicable.

For example:

```text
instagram.com
```

Should cover:

```text
instagram.com
www.instagram.com
Relevant subdomains of instagram.com
```

The implementation must clearly distinguish supported domain patterns from unsupported ones.

The hosts file alone does not provide wildcard matching.

Do not silently treat wildcard entries as fully enforced if the underlying engine cannot implement them.

### 13.5. Service blocklists

A website may depend on multiple domains and content delivery networks.

Quiet should support optional built-in service bundles:

```bash
quiet add social --service instagram

quiet add entertainment --service netflix
```

Service bundles must consist of explicitly documented domain lists.

Avoid indiscriminately blocking shared CDN addresses that could affect unrelated services.

Service bundle updates must respect active-session immutability.

### 13.6. Network compatibility

Quiet must avoid interfering with:

- Corporate VPNs.
- SSH connections.
- Git operations.
- Docker networking.
- Package managers.
- Local development servers.
- Existing firewall configurations.
- Authentication providers.
- Unrelated websites.
- macOS system services.

Do not flush the entire system firewall ruleset.

Do not overwrite unrelated hosts file entries.

Do not disable system networking to enforce a website block.

Direct IP access, encrypted DNS, HTTP/3, existing network connections, proxies and VPN behavior must be included in the threat model and compatibility testing.

If a bypass cannot be addressed safely in the MVP, document it explicitly.

---

## 14. Tamper resistance

Quiet is a voluntary self-restriction tool.

The goal is maximum practical friction against impulsive circumvention, not permanent control over the computer.

### 14.1. Threat model

The expected user:

- Is technically proficient.
- Has access to Terminal.
- May have administrator privileges.
- Understands how software and operating systems work.
- May attempt to bypass restrictions impulsively.
- Retains legitimate ownership and control of the computer.

Quiet should withstand ordinary circumvention attempts without attempting to become impossible to remove.

### 14.2. Required protections

| Attempt | Expected behavior |
|---|---|
| Close Terminal | No effect |
| Terminate CLI | No effect |
| Delete CLI executable | No effect |
| Quit browser | No effect |
| Open Little Arc | Restrictions remain enforced |
| Switch browser | Restrictions remain enforced |
| Open incognito window | Restrictions remain enforced |
| Restart Mac | Active sessions are restored |
| Log out | Restrictions remain active |
| Modify user-level configuration | No effect on authoritative state |
| Disable active session through CLI | Rejected |
| Delete active session through CLI | Rejected |
| Import replacement configuration | Active restrictions preserved |
| Shorten active timer | Rejected |
| Run multiple concurrent CLI commands | Locking rules preserved |

### 14.3. Daemon persistence

The daemon must be registered as a system LaunchDaemon.

Use documented launchd lifecycle management, including automatic startup and recovery from unexpected daemon termination.

The daemon should operate independently of:

- Terminal sessions.
- Logged-in desktop sessions.
- CLI executable availability.
- Browser state.

All installed privileged components must be explicitly documented and visible to the administrator.

### 14.4. Protected state

Authoritative state must reside in a root-owned directory.

Ordinary users must not be able to edit, delete or replace:

- Session database.
- Active-session snapshots.
- Effective blocklist state.
- Privileged executable.
- LaunchDaemon configuration.
- Administrative recovery configuration.

Use appropriate filesystem permissions and ownership.

Do not rely on hidden filenames, obfuscation or undocumented system modifications.

### 14.5. Integrity reconciliation

The daemon must periodically verify that its expected enforcement state matches actual operating system state.

If Quiet-owned rules are unexpectedly missing, the daemon should attempt to restore the intended restrictions while running.

Suggested reconciliation interval: 5–10 seconds.

Reconciliation must:

- Be idempotent.
- Avoid excessive CPU usage.
- Preserve unrelated system configuration.
- Log enforcement failures.
- Avoid infinite destructive retries.
- Expose degraded enforcement through diagnostics.

### 14.6. Administrative friction

Normal operation must not require sudo.

Administrative operations must be clearly separated from ordinary CLI functionality.

Official update and uninstall workflows must refuse to proceed during active sessions, except through explicit administrative recovery.

No convenient pause button, instant unlock command, grace period or temporary bypass should be included.

The implementation must acknowledge that an unrestricted root user can ultimately remove the software or change network configuration.

Do not attempt to defeat macOS Recovery, System Integrity Protection, administrator access or operating system security mechanisms.

---

## 15. Time integrity and scheduling

Quiet must account for attempts to manipulate session expiration by changing the system clock.

### Requirements

- Persist activation timestamps and expiration deadlines.
- Use UTC for absolute timestamps.
- Use monotonic or continuous elapsed time where available.
- Account for sleep and wake events.
- Detect significant wall-clock changes.
- Recompute scheduled state after waking.
- Restore active sessions following reboot.
- Preserve the original activation policy when a time zone changes.
- Prevent ordinary clock changes from prematurely ending an active session.

### Clock anomalies

During the same boot session, elapsed-time measurements should prevent forward wall-clock changes from immediately expiring an active manual session.

Across restarts, monotonic clock continuity cannot be assumed.

Persist sufficient information to detect suspicious clock discontinuities and expose them through diagnostics.

If expiration cannot be established reliably, preserve the last known active restrictions within a documented, bounded recovery policy.

Never silently convert a temporary block into a permanent restriction.

Perfect clock-tampering resistance without a trusted external time source is not an MVP guarantee.

No network time service should be required for Quiet to operate.

---

## 16. Persistence model

Use SQLite as the authoritative state store.

Suggested tables:

### sessions

```text
id
name
enabled
schedule_type
timezone
created_at
updated_at
version
```

### domains

```text
id
session_id
domain
match_type
created_at
```

### schedule_windows

```text
id
session_id
days_of_week
start_time
end_time
```

### activations

```text
id
session_id
started_at
expires_at
activation_type
state
policy_snapshot
```

### pending_changes

```text
id
session_id
requested_at
effective_at
proposed_change
state
```

### audit_events

```text
id
timestamp
event_type
session_id
details
```

Active-session snapshots must preserve the exact policy applied at activation time.

Use transactional writes, schema migrations and database integrity validation.

Configuration exports are not authoritative runtime state.

On startup, the daemon must reconcile persisted session state with actual enforcement before reporting healthy status.

---

## 17. Installation and filesystem layout

Suggested paths:

```text
/usr/local/bin/quiet

/Library/Application Support/Quiet/
    bin/quietd

/Library/LaunchDaemons/
    local.quiet.daemon.plist

/private/var/db/quiet/
    quiet.db
    state/

/private/var/run/quiet/
    quiet.sock

/var/log/quiet/
    quiet.log

/etc/pf.anchors/
    local.quiet
```

These paths are proposals and may be adjusted to follow current macOS conventions.

Privileged paths must not reside inside user-writable directories.

### Build targets

```bash
make build
make test
make install
make uninstall
```

### Installation requirements

- Validate operating system compatibility.
- Validate architecture compatibility.
- Support Apple Silicon and Intel where feasible.
- Require administrator approval for privileged installation.
- Detect conflicting installations.
- Validate proposed network modifications.
- Preserve existing network configuration.
- Install and register the LaunchDaemon.
- Verify daemon health.
- Provide a dry-run option.

Installation must not activate restrictive default sessions without the user's explicit configuration.

---

## 18. Administrative recovery and removal

Although Quiet must introduce substantial friction, legitimate recovery must remain possible.

A broken network configuration must never require reinstalling macOS.

### Normal uninstall

Normal uninstallation must:

- Refuse removal during active sessions.
- Explain the reason for refusal.
- Display the relevant expiration deadlines.
- Proceed normally when all sessions are inactive.

### Administrative recovery

Provide a separately documented recovery workflow requiring deliberate administrator action.

Recovery must:

- Be explicitly distinguished from ordinary CLI usage.
- Require administrator authentication and confirmation.
- Restore the network configuration affected by Quiet.
- Remove only Quiet-owned firewall rules and hosts entries.
- Preserve unrelated networking configuration.
- Work if the primary CLI or daemon is unavailable.
- Be documented before the first real installation.
- Record an administrative recovery event when feasible.

Administrative recovery must not be advertised as an everyday escape hatch.

Do not hide recovery instructions from the computer owner.

The user may optionally maintain a separate administrative account and use a standard account for daily activity, but Quiet must not change account privileges automatically.

---

## 19. Failure handling

### Daemon crash

- Preserve persisted session state.
- Retain existing enforcement rules where possible.
- Restart through launchd.
- Reconcile enforcement upon restart.

### Database failure

- Detect corruption or inaccessible state.
- Preserve the last valid known policy when safe.
- Reject potentially destructive configuration changes.
- Expose an actionable diagnostic.
- Provide administrative recovery.

### Network engine failure

- Report degraded enforcement.
- Retry safely.
- Preserve the last known valid configuration.
- Never block all internet access as a fallback.

### System update

- Preserve session state.
- Revalidate engine compatibility.
- Detect broken enforcement.
- Provide diagnostic and recovery instructions.

### Rule application failure

Configuration and enforcement updates must be coordinated so that a failed network update cannot be silently committed as a successful activation.

Maintain sufficient information to reconcile interrupted operations.

---

## 20. Privacy and security

Quiet must operate completely locally.

Prohibited:

- Telemetry.
- Analytics.
- Advertising.
- External account authentication.
- Remote configuration.
- Browsing history collection.
- Collection of visited URLs.
- Collection of network payloads.
- HTTPS interception or installation of trusted interception certificates.
- Background communication with developer-controlled infrastructure.

Local logs may contain:

- Session activation and expiration.
- Configuration mutations.
- Rejected operations.
- Enforcement errors.
- Recovery events.
- Clock anomalies.

Logs must not contain browsing activity.

Implement bounded log rotation to prevent indefinite disk usage.

---

## 21. Performance requirements

Quiet should consume negligible system resources while idle.

Suggested targets:

| Metric | Target |
|---|---|
| Idle CPU usage | Below 0.5% on average |
| Daemon memory | Below 50 MB |
| CLI status response | Below 200 ms locally |
| Scheduled transition | Within 5 seconds while awake |
| Reconciliation interval | 5–10 seconds |
| Manual activation | Within 2 seconds under normal conditions |

These are initial engineering targets, not reasons to compromise correctness.

Prefer event-driven timers with periodic integrity reconciliation over unnecessary high-frequency polling.

---

## 22. Testing strategy

### 22.1. Unit tests

Cover:

- Domain normalization.
- Domain matching.
- Schedule parsing.
- Overnight schedules.
- Multiple daily windows.
- Overlapping sessions.
- Adjacent schedules.
- Day-of-week evaluation.
- Session state transitions.
- Mutation validation.
- Duration parsing.
- Time zone handling.
- Daylight saving time transitions.
- Permanent-session cooling-off periods.
- Effective blocklist calculation.
- Concurrent mutations.

Use an injectable clock to test scheduling without real waiting periods.

### 22.2. Integration tests

Cover:

- CLI-to-daemon communication.
- IPC authentication.
- Persistent database operations.
- Configuration imports.
- Atomic session activation.
- Rule application failures.
- Daemon restart and state reconstruction.
- Network configuration preservation.
- Administrative recovery.

### 22.3. macOS end-to-end tests

The following acceptance scenarios are mandatory:

| ID | Scenario | Expected result |
|---|---|---|
| E2E-01 | Block Instagram | Instagram inaccessible |
| E2E-02 | Open Instagram through Little Arc | Still inaccessible |
| E2E-03 | Open through Safari or Chrome | Still inaccessible |
| E2E-04 | Open private browser window | Still inaccessible |
| E2E-05 | Access through curl | Block enforced |
| E2E-06 | Start overlapping sessions | All relevant domains blocked |
| E2E-07 | Expire one overlapping session | Other restrictions preserved |
| E2E-08 | Modify an active session | Operation rejected |
| E2E-09 | Delete an active session | Operation rejected |
| E2E-10 | Restart Mac during active session | Restrictions restored |
| E2E-11 | Terminate daemon unexpectedly | Service recovers |
| E2E-12 | Close Terminal | No effect |
| E2E-13 | Scheduled activation | Session starts automatically |
| E2E-14 | Scheduled expiration | Restrictions expire automatically |
| E2E-15 | Sleep across schedule transition | Correct state after waking |
| E2E-16 | Move system clock forward | No premature same-boot unlock |
| E2E-17 | Request permanent-session change | Existing block remains active |
| E2E-18 | Complete cooling-off period | Pending change applied |
| E2E-19 | Access unrelated websites | Normal functionality |
| E2E-20 | Use development tools and VPN | No unintended interference |
| E2E-21 | Administrative recovery | Quiet-owned rules safely removed |
| E2E-22 | Simultaneous conflicting commands | No immutability bypass |
| E2E-23 | Simulated rule application failure | No false success reported |
| E2E-24 | Import configuration during active session | Active restrictions preserved |
| E2E-25 | Existing connection to blocked domain | Enforcement behavior verified |
| E2E-26 | Network or DNS configuration changes | Enforcement health accurately reported |

Testing must distinguish verified behavior from theoretical guarantees.

---

## 23. Initial user configuration

The following is a proposed configuration for the initial use case.

### Session: social

Type: permanent.

```yaml
domains:
  - instagram.com
  - facebook.com
  - threads.com
  - threads.net
  - tiktok.com
  - x.com
  - twitter.com
```

### Session: streaming

Type: recurring.

```yaml
timezone: America/Sao_Paulo

domains:
  - netflix.com
  - primevideo.com
  - disneyplus.com
  - max.com
  - hbomax.com
  - globoplay.globo.com
  - twitch.tv

days:
  - mon
  - tue
  - wed
  - thu
  - fri
  - sat
  - sun

windows:
  - start: "22:00"
    end: "19:00"
```

This example allows access between 19:00 and 22:00.

Actual scheduling must remain configurable.

### Session: deep-work

Type: manual.

```yaml
domains:
  - youtube.com
  - youtu.be
  - reddit.com
  - pinterest.com
```

Example activation:

```bash
quiet start deep-work --duration 4h
```

Do not automatically activate these example sessions during installation.

---

## 24. Suggested repository structure

```text
quiet/
├── cmd/
│   ├── quiet/
│   └── quietd/
├── internal/
│   ├── cli/
│   ├── ipc/
│   ├── daemon/
│   ├── session/
│   ├── scheduler/
│   ├── policy/
│   ├── blocker/
│   │   ├── hosts/
│   │   ├── pf/
│   │   └── resolver/
│   ├── persistence/
│   ├── integrity/
│   ├── audit/
│   └── clock/
├── deploy/
│   └── launchd/
├── scripts/
├── tests/
│   ├── integration/
│   └── e2e/
├── docs/
│   ├── ARCHITECTURE.md
│   ├── THREAT_MODEL.md
│   ├── RECOVERY.md
│   └── LIMITATIONS.md
├── examples/
│   └── quiet.yaml
├── Makefile
├── go.mod
├── README.md
├── LICENSE
└── PRD.md
```

---

## 25. Implementation milestones

### Phase 0 — Technical validation

- Study SelfControl's implementation.
- Validate licensing implications.
- Verify target macOS networking behavior.
- Select the blocking engine.
- Prove browser-independent enforcement.
- Test Little Arc explicitly.
- Document administrative recovery.
- Produce an architectural decision record.

Do not proceed with an unverified enforcement mechanism.

### Phase 1 — Core engine

- CLI foundations.
- Privileged daemon.
- Unix socket IPC.
- Persistent storage.
- Domain management.
- Manual sessions.
- Session immutability.
- Effective blocklist enforcement.

### Phase 2 — Scheduling

- Recurring sessions.
- Multiple schedule windows.
- Permanent sessions.
- Overlapping session management.
- Automatic transitions.
- Cooling-off mechanism.
- Sleep and restart handling.

### Phase 3 — Hardening

- launchd persistence.
- Protected storage.
- IPC authorization.
- Integrity reconciliation.
- Clock anomaly handling.
- Concurrent operation safety.
- Administrative recovery.
- Installation and uninstall guards.

### Phase 4 — Release readiness

- macOS end-to-end tests.
- Little Arc verification.
- Development environment compatibility.
- Recovery validation.
- Documentation.
- Reproducible builds.
- Configuration examples.

---

## 26. Definition of done

The MVP is complete when:

- [ ] Quiet can be installed locally on macOS.
- [ ] Normal operation requires no sudo.
- [ ] Multiple sessions can coexist.
- [ ] Permanent sessions are supported.
- [ ] Recurring sessions are supported.
- [ ] Manual sessions are supported.
- [ ] Active sessions cannot be weakened through normal commands.
- [ ] Permanent-session changes require mandatory cooling-off.
- [ ] Little Arc cannot bypass the configured blocking engine in tested conditions.
- [ ] Browser extensions are unnecessary.
- [ ] Active restrictions survive ordinary restarts.
- [ ] Scheduling operates without daily interaction.
- [ ] Overlapping sessions are enforced correctly.
- [ ] Daemon failures are detected and recovered where possible.
- [ ] Unrelated network configuration is preserved.
- [ ] Administrative recovery is documented and tested.
- [ ] All critical unit and integration tests pass.
- [ ] Known bypasses and technical limitations are documented.
- [ ] The project contains no telemetry or cloud dependencies.
- [ ] The README provides complete installation and usage instructions.

---

## 27. Instructions to the implementation agent

Implement Quiet according to this PRD.

Prioritize correctness, reliability, immutability and browser-independent enforcement over additional features.

Begin by studying SelfControl and validating the blocking mechanism. Reuse established implementation patterns where appropriate instead of reinventing reliable operating system integrations.

Pay particular attention to the difference between logical session state and actual network enforcement.

Do not implement a superficial blocker that merely hides websites or relies on browser cooperation.

Do not add convenience features that undermine session immutability.

When choosing between two equally safe implementations, prefer the one that introduces greater friction against impulsive circumvention.

However, do not compromise operating system integrity, administrative ownership, emergency recovery or unrelated network functionality.

Prefer small, maintainable modules with explicit interfaces.

Document architectural decisions and any deviations from this PRD.

Do not make unverified claims about tamper resistance.

Use mocked enforcement backends for automated development tests. Do not apply privileged changes to a real machine without explicit authorization and a verified recovery procedure.

If a requirement cannot be safely or reliably implemented on the target macOS version, document the limitation and propose an alternative.

Deliver a functional repository, not merely a prototype or architectural demonstration.

### Final product principle

Quiet should make it effortless to commit to a restriction and inconvenient to betray that commitment.

The user should configure their digital environment once and then forget that Quiet exists.