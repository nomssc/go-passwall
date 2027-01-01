## [v0.3.0] - 2027-01-01

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Activities/Sparkles.png" alt="Sparkles" width="25"/> Added

- Component-driven API with `Passwall.UCI()` and `Passwall.InitD()`, exposing UCI configuration access and service lifecycle management separately.
- New `tools/app` package for low-level Passwall2 UCI and init.d operations.
- UCI handles: `Global`, `NodeList`, `SubscriptionList`, `Node`, `Subscription`, `Value`, and `List`, including node `Name`/`Protocol`/`Group` and subscription `Name`.
- Direct node probing via `Node.Ping`/`PingContext`, returning latency, and subscription refreshing via `Subscription.Update`/`UpdateContext`, returning an error.
- Shared sentinel errors in `internal/errors`, re-exported by the component packages and the root package.
- `SSH` and `SSHConfig` aliases for `go-openwrt/tools/rpc`, with `NewSSH` delegating to the underlying package.
- Unit and integration tests for `tools/app`, `tools/ping`, `tools/update`, and the root package.

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Hammer%20and%20Wrench.png" alt="Hammer and Wrench" width="25"/> Changed

- Restructured tools: `tools/service` became `tools/app`, `tools/test` became `tools/ping`, and `tools/subscription` became `tools/update`.
- `tools/ping` and `tools/update` now work with explicit section IDs and return results directly instead of streaming result models through channels.
- Reduced component configuration to `ProbeTimeout` for `tools/ping` and `RestartSettle` for `tools/update`.
- Reworked the root API to compose and extend `tools/app` components with ping and update capabilities.

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Wastebasket.png" alt="Wastebasket" width="25"/> Removed

- Result models, status types, progress channels, and concurrency coordination from ping and update workflows.
- Root `Config` and `NewWithConfig`, along with high-level `Passwall` helpers such as lead-node management, node/subscription listing, bulk ping/refresh, and service lifecycle methods.
- Deprecated `tools/service`, `tools/test`, and `tools/subscription` packages and their legacy APIs.

## [v0.2.0] - 2026-12-30

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Activities/Sparkles.png" alt="Sparkles" width="25"/> Added

- `Config` and `NewWithConfig` for the root `go-passwall` client, forwarding probe and subscription settings to the underlying packages.
- Configurable probe concurrency and per-probe timeout in `tools/test`, plus configurable restart settle delay in `tools/subscription`.
- Tests covering cancellation, concurrency limits, subscription serialization, restart settling, and lead node rollback.

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Hammer%20and%20Wrench.png" alt="Hammer and Wrench" width="25"/> Changed

- Upgraded to `go-openwrt` v0.3.0 and aligned error sentinels and wrapping with its error model.
- Probe and subscription result channels now stop sending and close promptly when the context is cancelled.
- Subscription refreshes are serialized and wait for Passwall2 to settle after the background restart before reporting success.

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Wrench.png" alt="Wrench" width="25"/> Fixed

- Failed probes and subscription refreshes no longer emit duplicate or false successful states.
- `ChangeLeadNodeContext` now restores and commits the previous selection when the service restart fails after a successful commit.
