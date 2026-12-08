# internal/power

## Overview
Package `power` exposes a cross-platform probe indicating whether the host machine is currently running on battery power, defaulting to `false` on errors, unknown power sources, or unsupported builds.

## Interface
- `[power.go:OnBattery]`: Returns `true` when the host is running on battery power, delegating to the platform-specific `onBattery()` implementation.
- `[power_darwin.go]`: macOS implementation (`//go:build darwin && cgo`) linking `IOKit` and `CoreFoundation` frameworks.
- `[power_linux.go]`: Linux sysfs implementation reading from `[power_linux.go:powerSupplyRoot]` (`"/sys/class/power_supply"`).
- `[power_windows.go]`: Windows implementation invoking `GetSystemPowerStatus` via `[power_windows.go:getSystemPowerStatus]`.
- `[power_other.go]`: Fallback stub (`//go:build !linux && !windows && (!darwin || !cgo)`) returning `false`.

## Invariants
- `[power.go:OnBattery]`, `[power_other.go:onBattery]`: Any probe error, unrecognized power source, or unsupported/non-cgo build returns `false`.
- `[power_darwin.go:onBattery]`: Always calls `CFRelease` on non-NULL `CFTypeRef` values returned by `IOPSCopyPowerSourcesInfo`.
- `[power_linux.go:onBattery]`: Skips entries with `scope == "Device"`; any non-`Battery` supply with `online > 0` forces `false` even if a `Battery` entry reports `status == "Discharging"`.
- `[power_windows.go:onBattery]`: Returns `true` only when `GetSystemPowerStatus` succeeds (`ok != 0`), `ACLineStatus == 0`, and `BatteryFlag&128 == 0` (battery present).

## Side Effects
- `[power_darwin.go:onBattery]`: Calls CoreFoundation/IOKit C APIs (`IOPSCopyPowerSourcesInfo`, `IOPSGetProvidingPowerSourceType`).
- `[power_linux.go:onBattery]`: Reads directory entries under `/sys/class/power_supply` (`os.ReadDir`) and reads `scope`, `type`, `status`, and `online` sysfs files (`os.ReadFile`).
- `[power_windows.go:onBattery]`: Lazy-loads `kernel32.dll` (`[power_windows.go:getSystemPowerStatus]`) and calls `GetSystemPowerStatus`.

## Verification
- Run: `go test -tags fts5 ./internal/power`
