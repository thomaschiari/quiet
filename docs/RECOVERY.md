For the installed system daemon use [system recovery](SYSTEM.md#administrative-recovery). The instructions below apply only to the standalone trial.

# Recover the five-minute hosts trial

This research helper is independent of quiet and quietd. It edits /private/etc/hosts system-wide and uses /private/var/run/quiet-trial.lock for mutual exclusion. No PF, DNS settings, service installation or automatic reboot cleanup. Validate recovery on an isolated Mac or disposable VM before relying on the timer.

1. If the trial is running, press Ctrl-C in its terminal. Wait for the removal message. SIGINT, TERM and HUP request cleanup. SIGKILL, a crash, power failure or reboot can leave entries behind. Sleep can defer cleanup until wake.
2. If entries remain after the process exits, use the same reviewed build. Run `sudo ./bin/quiet-trial recover` and type `recover`. The helper requires an exact, unique block. A second recovery is harmless. If the lock is busy, locate the still-running trial. Never unlink a live lock.
3. If the binary is unavailable, inspect `cat -n /private/etc/hosts`. With an administrator editor such as `sudoedit /private/etc/hosts`, remove only the two comment lines named BEGIN quiet-trial-v1 and END quiet-trial-v1 and the trial's own 0.0.0.0 and :: mappings for instagram.com, www.instagram.com, m.instagram.com, youtube.com, www.youtube.com, m.youtube.com and youtu.be. Preserve foreign lines even inside the markers. If ownership is unclear, compare against your preflight copy before editing. Never overwrite the whole file from a stale backup.
4. Verify `grep -n quiet-trial-v1 /private/etc/hosts` returns no matches. Compare with the preflight copy and rerun both probes. Reopen browsers if stale results persist. The empty lock file contains no policy and may remain until reboot.
