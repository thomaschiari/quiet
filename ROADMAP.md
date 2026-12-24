# Roadmap

Ideas for future releases. Daily use and reproducible bug reports will guide their order.

## Reliability and recovery

- Test active sessions across sleep, wake, daemon crashes and full reboots. Verify that each session expires on time and that shared domains stay blocked until the last applicable session ends.
- Test administrative recovery after interrupted updates and damaged state. Verify that recovery preserves unrelated hosts entries.
- Detect suspicious clock changes across reboots. Define a bounded recovery period so temporary blocks can still expire.
- Keep a size-limited local audit log of session changes, enforcement failures and recovery actions. Exclude browsing activity.

## Configuration

- Import and export schedules and blocklists as YAML. Validate the entire import before applying changes and preserve active locks.
- Add named service bundles with documented hostname lists. Preserve the list in effect when a session locks.
- Support delayed edits for recurring schedules whose combined windows cover the entire week. These sessions currently have no inactive window for editing.

## Blocking coverage

- Measure behavior with encrypted DNS, VPNs, HTTP/3, cached pages and existing connections. Include unrelated sites and development tools as controls.
- If tests expose gaps, evaluate DNS filtering, a dedicated Packet Filter anchor or Apple Network Extension. Check macOS compatibility and the impact of blocking shared CDN addresses.
- Explore URL-path blocking for cases such as YouTube Shorts while regular videos remain accessible. Investigate a companion browser extension and Apple’s URL filtering APIs, including coverage in Little Arc.
