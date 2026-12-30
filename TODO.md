# TODO

- [x] `tools/test`: add missing `continue` after sending the query error in
      `PingURLContext`. Currently one failed test can emit multiple failure
      states and parse an empty result.
- [x] `tools/test`: stop sending into `out` after `ctx.Done()` and/or drain the
      channel in callers, otherwise goroutines can block forever when the
      consumer returns early on cancellation/timeout.
- [x] `tools/test`: reduce or configure probe concurrency (`limit = 10` triggers
      aggressive parallel `test.sh` runs).
- [x] `tools/test`: ensure each probe has bounded execution and cleanup on
      timeout/cancellation.
- [ ] `tools/subscription`: add missing `continue` after sending a refresh error;
      currently a failed subscription can be followed by a false `StatusOK`.
- [ ] `tools/subscription`: avoid launching multiple `subscribe.lua` processes
      concurrently; they share a global lock, skip overlapping requests with exit
      code 0, and the refresh is currently reported as successful.
- [ ] `tools/subscription`: account for `subscribe.lua` restarting Passwall2 in
      the background; do not start node tests/switches before the restart settles.
- [ ] `tools/service`: fix `ChangeLeadNodeContext` rollback. UCI is committed
      before the `init.d restart`; reverting with `uci revert` cannot undo an
      already committed config.
- [ ] Add tests for all fixes above.
