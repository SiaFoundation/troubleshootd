## 0.2.11 (2026-12-18)

### Fixes

- Add an error for hosts that have not announced a QUIC address
- Fixed duplicate RHP4 protocols not being reported

## 0.2.10 (2026-10-30)

### Fixes

#### Update core and coreutils

Update go.sia.tech/core to v0.21.8 and go.sia.tech/coreutils to v0.25.1.

## 0.2.9 (2026-07-13)

### Fixes

- Update go.sia.tech/core to v0.21.6.
- Update go.sia.tech/coreutils to v0.23.5.

## 0.2.8 (2026-07-06)

### Features

- Update go.sia.tech/core from v0.21.1 to v0.21.4.
- Update go.sia.tech/coreutils from v0.22.0 to 0.23.3.

### Fixes

- Update core to v0.20.0.
- Update coreutils to v0.21.3.

## 0.2.7 (2026-04-16)

### Features

- Update Go to 1.26.0.

## 0.2.6 (2025-11-24)

### Fixes

- Update core dependency from 0.17.5 to 0.18.0.

## 0.2.5 (2025-06-25)

### Fixes

- Fixed an issue with LookupIP when using an IP already.

## 0.2.4 (2025-06-25)

### Features

- Changed height check to have additional leeway.
- Remove RHP2 support.
- Use custom DNS resolver to avoid system caching.

## 0.2.3 (2025-06-08)

### Features

- Added support for comparing pre-release versions.

### Fixes

- Added more user-friendly error detections
- Fixed issue with version comparison warning.
- Increased dial timeout to 2 minutes.

## 0.2.2 (2025-05-18)

### Fixes

- Added API client

## 0.2.1 (2025-05-18)

### Features

- Added resolved addresses to results.

### Fixes

- Fixed a panic when decoding empty versions.
