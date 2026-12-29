# Enforcement research: open browser connections

Hosts-file rules and OS DNS invalidation change future name resolution. They cannot reset already-open TLS, HTTP/2, HTTP/3 or WebSocket connections, or remove local page content. Chromium also separates network contexts, including private profiles, which helps explain differences between existing and newly opened windows.

## Candidates

| Approach | Existing connections | Trade-offs |
| --- | --- | --- |
| Browser companion using declarativeNetRequest and native messaging | Can reject subsequent matching browser requests even with pooled sockets; can replace matching tabs on activation | Browser-specific; validate service worker/cache behavior, private windows and Little Arc. Not a universal connection terminator. |
| Network Extension content filter | Can inspect ongoing flows if they remain under observation; probe whether policy changes stop their next data | macOS 10.15+ system extension, signed host and extension, user approval/entitlements. Hostname identification and previously allowed flows are significant limitations. |
| Packet Filter (PF) | IP-level filtering and state removal may interrupt connections | Shared IP/CDN collateral damage; lacks reliable hostname/path matching. Do not adopt as a default or flush global state. |
| DNS proxy/filter | Can enforce suffix rules across cooperating DNS clients | Does not terminate existing connections or cover client-specific encrypted DNS by itself. |

Apple's flow verdicts matter: allow() passes subsequent data for the current flow, while a pass/peek verdict requests further chunks. A filter must not assume that a rule update reclaims a previously allowed flow. A socket flow's remote hostname is only populated by certain create-by-name APIs; Chromium may use other APIs. Prove hostname attribution before attempting per-flow interruption. No TLS interception or certificate installation is planned. Apple's newer URL filter requires macOS 26; it is not a replacement for a Sonoma-compatible solution.

## Proposed next prototype

1. Keep the existing Go daemon and policy snapshot as the source of truth. Test a small Chromium companion with dynamic hostname-suffix rules and, optionally, a local blocked-page replacement for matching open tabs. Use narrow host permissions, an authorized local bridge and one-way rule updates. No browsing telemetry. Private mode and Little Arc require explicit validation.
2. Start a separate macOS content-filter proof of concept on a disposable Apple Silicon installation. Establish whether a flow that was previously allowed can still be re-evaluated and whether the provider identifies names reliably for Chromium and Safari, including encrypted/QUIC connections. Evaluate Developer ID signing, entitlement requirements and distribution before choosing this route.
3. Keep the hosts backend as the baseline. Do not ship forced browser restarts, shared IP blocking or global PF changes to work around uncertainty.

## Validation matrix

Start a 5-minute manual session while normal and private tabs are already open, and compare with fresh tabs afterwards. Test HTTP/2, HTTP/3, WebSockets, service worker/offline content, different subdomains, a nonblocked site sharing a CDN, simultaneous sessions, expiry, and browser or daemon restart. Record actual requests and visible behavior separately using a test site. Test Sonoma 14 and newer versions on Apple Silicon. Passing a local resolver check is not a substitute for any browser test.

## References

- [Chromium networking: life of a URL request](https://chromium.googlesource.com/chromium/src/+/refs/heads/main/net/docs/life-of-a-url-request.md)
- [Chrome declarativeNetRequest (including service workers)](https://developer.chrome.com/docs/extensions/reference/api/declarativeNetRequest)
- [Apple Network Extension deployment requirements (TN3134)](https://developer.apple.com/documentation/technotes/tn3134-network-extension-provider-deployment)
- [Apple NEFilterSocketFlow remoteHostname](https://developer.apple.com/documentation/networkextension/nefiltersocketflow/remotehostname)
- [Apple NEFilterDataVerdict](https://developer.apple.com/documentation/networkextension/nefilterdataverdict)
