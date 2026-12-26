# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Releases before the public launch are not published; see the
[GitHub Releases](https://github.com/tianyuxue/clab-tui/releases) page for published versions.

## [0.4.2] - 2026-12-26

### Added

- Captured IPv4/UDP packet details now show the stored IPv4 header checksum
  and UDP checksum with an `ok` / `BAD` / `none` status, so NAT rewrites can
  be verified from the capture pane without opening the hex dump.

### Fixed

- Restarting a capture ignores late packet and stopped events from the
  previous capture stream, so a stale stream close no longer hides or stops
  the replacement capture pane.

### Tests

- Cover stale capture stopped messages after stream replacement, and
  checksum rendering for valid and corrupted IPv4/UDP packets.

## [0.4.1] - 2026-12-10

### Added

- The packet detail line shows the IPv4 TTL, so a captured frame proves the
  hop count without opening the hex dump.

### Tests

- Cover ARP reply rendering (`is-at`) next to the existing request case. A
  reply and a request differ only in the ARP operation field, and a wrong op
  label reads as the opposite direction of the exchange.

## [0.4.0] - 2026-11-28

### Added

- `--control-socket` exposes a Unix-socket JSONL control protocol for demo
  automation, with semantic commands for topology selection, action menus,
  tabs, sessions, capture, trace, screen text, and quit.
- The control protocol emits UI events such as selection changes, menu actions,
  tab changes, capture/trace state, and session input so an external driver can
  follow along.
- Session control can focus a session, send input, read the visible screen, and
  clear the terminal.

### Fixed

- Capture presets such as `icmp`, `arp`, `OSPF`, and `BGP (tcp.179)` now match
  traffic on 802.1Q-tagged trunk ports. The captured payload is wire-format and
  includes the rebuilt VLAN header, so plain libpcap expressions previously
  matched nothing on tagged frames; explicit VLAN filters such as `vlan 10` and
  `vlan and icmp` keep their original semantics.
- Clearing a session redraws the shell prompt instead of leaving the terminal
  without one.
- Control-socket startup is quieter, emits `topology.ready` once, and handles
  disconnects and stale sockets more robustly.

## [0.3.0] - 2026-11-19

### Added

- `clab-tui --sudo` re-executes the binary through sudo using its absolute path, so a
  user-local install works for privileged operations without relying on sudo's
  `secure_path`.
- `make install-system` installs the binary to `/usr/local/bin` so `sudo clab-tui ...`
  works directly from root's `PATH`.

## [0.2.1] - 2026-11-18

### Fixed

- Interface capture now displays 802.1Q VLAN tags on trunk ports. veth (and
  most NICs) offload VLAN tags into `skb` metadata, which the TC capture
  program did not read; it now rebuilds the tag from `skb->vlan_tci` before
  the frame reaches gopacket, pcap export, and libpcap filters. Capture filters
  such as `vlan 10` now match, and exported pcap files carry real 802.1Q bytes.
- In-band 802.1Q/802.1ad frames are parsed with the correct L3/L4 offset, so
  their source/destination IPs and TCP/UDP ports are populated.
- TCP/UDP ports reported by the capture engine are converted from network byte
  order; the packet summary no longer shows byte-swapped ports.

## [0.2.0] - 2026-11-11

### Added

- Background business-interface IP refresh for the topology tree. On lab load,
  deploy/redeploy, and edit-YAML reload, all running `linux` / SR Linux nodes
  are refreshed with a bounded worker pool; the tree keeps cached IPs for
  unselected nodes.
- `topology.auto_refresh` config option (default `true`) and a topology
  `Refresh` which-key group with `Refresh Now` and `Auto Refresh: on/off`.
  Auto refresh runs every 30 seconds; the which-key toggle is session-only.
- Status bar chips: `↻ 30s` / `↻ off` / `↻ …` for refresh state, `●` for
  tracing, and `⚠` for limited mode.

### Changed

- Background/full refreshes collect IPs only; selecting a node still collects
  monitor data, interface stats, and IPs.
- Slow/CLI-only kinds (cEOS/XRd) are excluded from background refresh until
  their commands and startup cost are verified.

### Fixed

- Topology tree `j`/`k` no longer scroll the viewport while the cursor is
  still inside it; the page scrolls only at the top/bottom edge. `ctrl+f` /
  `ctrl+b` now move the cursor and viewport by a page instead of being snapped
  back.
- A topology search with no matches clears after 3 seconds instead of staying
  in the tree footer forever.

## [0.1.4] - 2026-09-21

### Changed

- Release artifacts now use stable, version-free names
  (`clab-tui_linux_amd64.tar.gz` and `checksums.txt`), and the install
  documentation links to `releases/latest/download` so it always installs the
  newest release without a per-release version bump.

## [0.1.3] - 2026-09-21

### Added

- Sessions tab: each session tab shows the device (node) name and a stable
  switch label assigned in open order (`a`, `b`, `c`, ...), so sessions are
  easy to tell apart and switch with one key.
- Sessions tab: `esc esc` (double-tap) switches to normal mode, with a status
  bar prompt after the first `esc`; `ctrl+\` remains available as a fallback.
- Switching labs now closes the sessions of the previous lab, so a session
  never outlives its lab.

### Changed

- Opening a session always starts in insert mode; switching to an existing
  session keeps the current mode, so navigation stays in normal mode.
- Session switch labels now come from a fixed letter pool instead of being
  derived from the device name, removing collisions for names like `sw1`/`sw2`.

### Fixed

- Sessions tab: session tabs no longer show the long container name.
- Sessions tab: the switch label uses the same red as the top tab digits.

## [0.1.2] - 2026-09-20

### Added

- Topology space menu now lists "Toggle Details" (`x`) after Search, so the
  expand/collapse shortcut is discoverable.

### Fixed

- Sessions tab: the normal-mode hint now shows `enter` to return to insert mode
  (previously it incorrectly showed `ctrl+\`).
- Sessions tab: the selected session is highlighted with the same
  foreground-only style as the active tab, so the current session is clear.
- Sessions tab: the terminal cursor renders as a solid white block instead of a
  grey block that was hard to see.

## [0.1.1] - 2026-09-19

### Added

- `make install` and `make uninstall` targets. The binary installs to
  `~/.local/bin` by default; override with `BINDIR=/path`.

### Fixed

- Node detail pane now shows the full container image reference (e.g.
  `ghcr.io/nokia/srlinux:24.7.1`) instead of only the image tag.
- Undeployed labs report node state `stopped` (and links `down`) instead of
  `unknown`.
- Node state is re-read from `containerlab inspect` after lifecycle operations
  (start/stop/restart/deploy), so it stays accurate even when the event stream
  is unavailable, such as a non-root containerlab without SUID.

## [0.1.0] - 2026-09-18

### Added

- English and Simplified Chinese project documentation under `docs/`.
- `--version` flag and build-time version injection.
- Automated release workflow that publishes a static `linux/amd64` binary on `v*` tags.
