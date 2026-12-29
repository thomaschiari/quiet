# Roadmap

Ideas for future releases. Daily use and reproducible bug reports will guide their order.

## Reliability and recovery

- Test active sessions across sleep, wake, daemon crashes and full reboots. Verify that each session expires on time and that shared domains stay blocked until the last applicable session ends.
- Test native upgrades with permanent, recurring and manual locks, pending changes, interruption and failed restart. Verify that recovery preserves unrelated hosts entries. Evaluate signed release bundles and explicit state-format migrations.
- Detect suspicious clock changes across reboots. Define a bounded recovery period so temporary blocks can still expire.
- Keep a size-limited local audit log of session changes, enforcement failures and recovery actions. Exclude browsing activity.

## Configuration

- Import and export schedules and blocklists as YAML. Validate the entire import before applying changes and preserve active locks.
- Add named service bundles with documented hostname lists. Preserve the list in effect when a session locks.
- Support delayed edits for recurring schedules whose combined windows cover the entire week. These sessions currently have no inactive window for editing.

## Blocking coverage

- Validate cache invalidation and hostname expansion on Sonoma and newer. Measure remaining gaps with encrypted DNS, VPNs, HTTP/3, cached pages and existing connections. Include unrelated sites and development tools as controls.
- Prototype request-level browser enforcement and evaluate Apple Network Extension for existing flows. See [enforcement research](docs/ENFORCEMENT.md). Avoid shared CDN IP blocking and global connection resets.
- Evaluate opt-in additional hostname discovery, without sending private blocklists to a third party by default. DNS does not expose a complete subdomain inventory.
- Explore URL-path blocking for cases such as YouTube Shorts while regular videos remain accessible. Investigate a companion browser extension and Apple’s URL filtering APIs, including coverage in Little Arc.
