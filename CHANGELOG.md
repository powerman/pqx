# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.10.3] - 2026-12-29

### 📚 Documentation

- Move instructions for integration tests to TESTING.md by @powerman in [83e4d46]

[0.10.3]: https://github.com/powerman/pqx/compare/v0.10.2..v0.10.3
[83e4d46]: https://github.com/powerman/pqx/commit/83e4d46c58987fd4270b6c06f76753e743a64a26

## [0.10.2] - 2026-12-29

### 🐛 Fixed

- **(mise)** Do not expand database URL twice by @powerman in [8fdfbc0]

[0.10.2]: https://github.com/powerman/pqx/compare/v0.10.1..v0.10.2
[8fdfbc0]: https://github.com/powerman/pqx/commit/8fdfbc0ac3c5c14b062b8e572ea762efda98fc16

## [0.10.1] - 2026-12-29

[0.10.1]: https://github.com/powerman/pqx/compare/v0.10.0..v0.10.1

## [0.10.0] - 2026-12-29

### 🚀 Added

- **(IsSerializationFailure)** Support errors of any driver with SQLState by @powerman in [78773be]
- Add ParseURL and fix FormatURL for unix socket and IPv6 hosts by @powerman in [4c6213f]
- Add Config.Resolve by @powerman in [2a005d3]

### 🔔 Changed

- **(EnsureTempDB)** **⚠️ BREAKING!** Return Config and cleanup error, keep names of databases unique by @powerman in [7b50f26]
- **(EnsureTempDB)** Validate config by @powerman in [3119709]
- Require Go 1.26 by @powerman in [7cea6e7]
- Order tasks in mise.toml like the template by @powerman in [6ac5bda]

### 🐛 Fixed

- **(FormatDSN)** Escape all whitespace by @powerman in [2797ba3]

### 📦️ Dependencies

- **(deps)** Upgrade go and golangci-lint by @powerman in [10717a9]
- **(deps)** Upgrade go modules by @powerman in [e758c7b]
- **(deps)** Upgrade go and golangci-lint by @powerman in [a61ffed]
- **(deps)** Mise up by @powerman in [d21514f]

[0.10.0]: https://github.com/powerman/pqx/compare/v0.9.1..v0.10.0
[10717a9]: https://github.com/powerman/pqx/commit/10717a94ace15d87078390b95886f4f243107d95
[e758c7b]: https://github.com/powerman/pqx/commit/e758c7ba8714013be73b60148eda22a61a0171e5
[a61ffed]: https://github.com/powerman/pqx/commit/a61ffedf59b3d5df4da7271ae0bf5b50154e66da
[7cea6e7]: https://github.com/powerman/pqx/commit/7cea6e779e183f6d46732514c827abacd9ebfb89
[d21514f]: https://github.com/powerman/pqx/commit/d21514fb9823dc01643ade01cbea320fb9463922
[6ac5bda]: https://github.com/powerman/pqx/commit/6ac5bdaa3ccda553e18c1f06eba06a0b91bf6e9d
[4c6213f]: https://github.com/powerman/pqx/commit/4c6213fe2c824ba6edc893bc7f8b756285987cac
[7b50f26]: https://github.com/powerman/pqx/commit/7b50f26d33b57d61fd811498f234406019e6cc23
[2797ba3]: https://github.com/powerman/pqx/commit/2797ba3659b489f4afb17b1d207f8749793cab13
[78773be]: https://github.com/powerman/pqx/commit/78773be00a2ace95800e07182ce0ffa2ce32ba59
[2a005d3]: https://github.com/powerman/pqx/commit/2a005d3db69c6173a247501680f781cfce7fb887
[3119709]: https://github.com/powerman/pqx/commit/31197098a9e883b786553cf29d977d76e13dcc92

## [0.9.1] - 2026-07-12

### 📦️ Dependencies

- **(deps)** Update powerman/check v1.9.1→v1.13.0, powerman/gotest v0.3.0→v0.4.0 by @powerman in [4d1554e]

[0.9.1]: https://github.com/powerman/pqx/compare/v0.9.0..v0.9.1
[4d1554e]: https://github.com/powerman/pqx/commit/4d1554e4631c12bad0fb41e6a974b3bcae5f19ba

## [0.9.0] - 2026-06-10

### 🔔 Changed

- **(EnsureTempDB)** Use DROP DATABASE ... WITH (FORCE), require PostgreSQL ≥ 13 by @powerman in [72d3aeb]

### 📦️ Dependencies

- **(deps)** Update by @powerman in [5db4fd3]

[0.9.0]: https://github.com/powerman/pqx/compare/v0.8.0..v0.9.0
[5db4fd3]: https://github.com/powerman/pqx/commit/5db4fd365e60cab7284aa2e2e5b257fb6e2c6cf6
[72d3aeb]: https://github.com/powerman/pqx/commit/72d3aeb63ed092b526f2023d515098a47227bbb9

## [0.8.0] - 2026-05-31

### 🔔 Changed

- Sync with repo template and upgrade deps by @powerman in [#90]

[0.8.0]: https://github.com/powerman/pqx/compare/v0.7.0..v0.8.0
[#90]: https://github.com/powerman/pqx/pull/90

## [0.7.0] - 2020-11-14

### 🔔 Changed

- Create schema $user in temp db by @powerman in [#17]

[0.7.0]: https://github.com/powerman/pqx/compare/v0.6.1..v0.7.0
[#17]: https://github.com/powerman/pqx/pull/17

## [0.6.1] - 2020-01-27

### 🐛 Fixed

- IsSerializationFailure by @powerman in [4e88fa2]

[0.6.1]: https://github.com/powerman/pqx/compare/v0.6.0..v0.6.1
[4e88fa2]: https://github.com/powerman/pqx/commit/4e88fa2d7faddefea032ed20ad7742c18adcf855

## [0.6.0] - 2019-07-20

### 🚀 Added

- Add Config.FormatURL by @powerman in [8650ccc]

[0.6.0]: https://github.com/powerman/pqx/compare/v0.5.0..v0.6.0
[8650ccc]: https://github.com/powerman/pqx/commit/8650ccc62dd89b3ee134f4483cb230db59bc1a15

## [0.5.0] - 2019-07-05

### 🚀 Added

- Add EnsureTempDB, Serialize by @powerman in [c860d8f]

[0.5.0]: https://github.com/powerman/pqx/compare/v0.4.1..v0.5.0
[c860d8f]: https://github.com/powerman/pqx/commit/c860d8f849fc9d778c3474132c947d80bc74fcc9

## [0.4.1] - 2019-07-01

### 🔔 Changed

- Fix typo by @powerman in [8541fff]

[0.4.1]: https://github.com/powerman/pqx/compare/v0.4.0..v0.4.1
[8541fff]: https://github.com/powerman/pqx/commit/8541fffd9ff2cdf9b7b35b95c8f2c57d9bd7d1e0

## [0.4.0] - 2019-07-01

### 🚀 Added

- Add driver by @powerman in [d11e9ee]

[0.4.0]: https://github.com/powerman/pqx/compare/v0.3.0..v0.4.0
[d11e9ee]: https://github.com/powerman/pqx/commit/d11e9ee3be16ffd4b7e42fad431156595a3a1801

## [0.3.0] - 2019-07-01

### 🚀 Added

- Add Config.SearchPath by @powerman in [3916e16]

[0.3.0]: https://github.com/powerman/pqx/compare/v0.2.0..v0.3.0
[3916e16]: https://github.com/powerman/pqx/commit/3916e161ff3136681768def853a9bd071245a58e

## [0.2.0] - 2019-06-29

### 🚀 Added

- Add more timeout options by @powerman in [248c714]

### 🔔 Changed

- Update README by @powerman in [cf81b0e]

[0.2.0]: https://github.com/powerman/pqx/compare/%40%7B10year%7D..v0.2.0
[cf81b0e]: https://github.com/powerman/pqx/commit/cf81b0e82879ae743d815996997fd984655419e9
[248c714]: https://github.com/powerman/pqx/commit/248c714ba6fe5f457149f675f930d1da25cf42f7

<!-- generated by git-cliff -->
