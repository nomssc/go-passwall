## [v0.2.0] - 2026-12-30

### Added

- `Config` and `NewWithConfig` for the root `go-passwall` client, forwarding probe and subscription settings to the underlying packages.
- Configurable probe concurrency and per-probe timeout in `tools/test`, plus configurable restart settle delay in `tools/subscription`.
- Tests covering cancellation, concurrency limits, subscription serialization, restart settling, and lead node rollback.

### Changed

- Upgraded to `go-openwrt` v0.3.0 and aligned error sentinels and wrapping with its error model.
- Probe and subscription result channels now stop sending and close promptly when the context is cancelled.
- Subscription refreshes are serialized and wait for Passwall2 to settle after the background restart before reporting success.

### Fixed

- Failed probes and subscription refreshes no longer emit duplicate or false successful states.
- `ChangeLeadNodeContext` now restores and commits the previous selection when the service restart fails after a successful commit.
