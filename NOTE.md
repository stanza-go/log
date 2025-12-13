# Pre-v0.1.0 Action Items

## Documentation Updates

- [x] Update benchmark numbers in README.md
  - Info log: 8 allocs → 4 allocs, ~1.3µs → ~917ns
  - Info with fields: 8 allocs → 4 allocs, ~1.4µs → ~1008ns
  - Error with stacktrace: 15 allocs → 11 allocs, ~2.9µs → ~2.3µs
  - FromContext: 22 allocs → 2 allocs, ~660ns → ~35ns

- [x] Remove example path reference (line 239) - example directory doesn't exist

- [x] Add prerequisite documentation about `stanza-go/config` initialization

- [x] Remove "log groups/namespaces" from "When NOT to use" section (now supported via WithGroup)

## Code Cleanup

- [x] Remove unused functions `getCaller()` and `getFuncName()` from `stacktrace.go` and their corresponding tests

## Reliability Improvements

- [x] Add stderr fallback when handler write fails (similar to zerolog's `ErrorHandler` behavior)
  - Handler errors now fallback to `os.Stderr` with error details

## Feature Enhancements

- [x] Implement `WithGroup()` support with field prefixing (e.g., `group.fieldname`)
  - Both `jsonHandler` and `prettyHandler` now prefix field keys with group name
  - Nested groups supported (e.g., `a.b.field`)

- [x] Increase timestamp precision from milliseconds to microseconds
  - Changed from `ms := t.Nanosecond() / 1e6` to `us := t.Nanosecond() / 1e3`
  - Timestamp format now: `2024-12-10T15:30:00.123456Z`

## Performance Optimizations

- [x] Optimized `FromContext()` allocations via handler caching
  - Before: 22 allocs/op, ~660ns
  - After: 2 allocs/op, ~35ns
  - Used `sync.Once` to cache global handler instance
