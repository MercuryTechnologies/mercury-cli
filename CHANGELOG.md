# Changelog

## [0.19.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.18.0...v0.19.0) (2026-12-28)


### Features

* **cli:** confirm receipt removal and Spend Requests disable, add group help SPM-8433 ([#27](https://github.com/MercuryTechnologies/mercury-cli/issues/27)) ([79b0467](https://github.com/MercuryTechnologies/mercury-cli/commit/79b0467cbe82f1e5a80e6c637972ad57cce35b21))


### Bug Fixes

* **ci:** build staging main against the released Go SDK in go.mod ([#26](https://github.com/MercuryTechnologies/mercury-cli/issues/26)) ([83c3122](https://github.com/MercuryTechnologies/mercury-cli/commit/83c3122f49e891ed83a4113e27cfb9a7dafd4dff))
* **cli:** fix JSON/YAML output, stale keyring auth, downloads, and parsers ([#24](https://github.com/MercuryTechnologies/mercury-cli/issues/24)) ([e701b8a](https://github.com/MercuryTechnologies/mercury-cli/commit/e701b8ab5eed4199f15ddb66c76ebb2ec71e9f66))


### Chores

* sync specs from MWB@v2026.12.24.89684+61bce5b ([4bc96ea](https://github.com/MercuryTechnologies/mercury-cli/commit/4bc96ea538d6201994fee05f4d22b218aaed22c3))

## [0.18.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.17.0...v0.18.0) (2026-12-19)


### Features

* **cli:** reveal cards through a signed Lithic URL ([#23](https://github.com/MercuryTechnologies/mercury-cli/issues/23)) ([d49f00d](https://github.com/MercuryTechnologies/mercury-cli/commit/d49f00dcfd3cb309ab5205f63fcc79727533092e))

## [0.17.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.16.0...v0.17.0) (2026-12-15)


### Features

* **stainless:** add the accounting reads ([c4e64b9](https://github.com/MercuryTechnologies/mercury-cli/commit/c4e64b94c55408797bdca09c44db169df8bb7597))


### Bug Fixes

* **cli:** add help text for accounting command groups ([#21](https://github.com/MercuryTechnologies/mercury-cli/issues/21)) ([9b71d42](https://github.com/MercuryTechnologies/mercury-cli/commit/9b71d427d321e7b7ab494a72e01283a9fff73d75))

## [0.16.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.15.2...v0.16.0) (2026-12-15)


### Features

* **stainless:** add users.create, users.update and users.delete ([d1d4ab7](https://github.com/MercuryTechnologies/mercury-cli/commit/d1d4ab7629f917035ab10a9852409beb4104d56f))

## [0.15.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.15.1...v0.15.2) (2026-12-12)


### Bug Fixes

* **auth:** stop sending saved OAuth tokens to custom base URLs ([#19](https://github.com/MercuryTechnologies/mercury-cli/issues/19)) ([be538c8](https://github.com/MercuryTechnologies/mercury-cli/commit/be538c8f386935bb09547d26b8b276b8db22e698))

## [0.15.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.15.0...v0.15.1) (2026-12-10)


### Bug Fixes

* **stainless:** repeat array query params to fix 400s on multi-value list filters ([67f1368](https://github.com/MercuryTechnologies/mercury-cli/commit/67f1368d0a31b9e8d8bdb3cbcd291a33f4c6a966))

## [0.15.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.14.0...v0.15.0) (2026-12-09)


### ⚠ BREAKING CHANGES

* **cli:** list commands run with an explicit --format json print one JSON array instead of one JSON document per item. Use --format jsonl for one object per line.

### Features

* **auth:** add mercury login --read-only ([#15](https://github.com/MercuryTechnologies/mercury-cli/issues/15)) ([62b93f8](https://github.com/MercuryTechnologies/mercury-cli/commit/62b93f8f7aec2d26660c43d7008e9b92fab10193))


### Bug Fixes

* **build:** build CLI with Go 1.27.3+ to distrust compromised eMudhra CAs SEC-3057 ([#14](https://github.com/MercuryTechnologies/mercury-cli/issues/14)) ([889e1d2](https://github.com/MercuryTechnologies/mercury-cli/commit/889e1d2e4d2d64925c933a97ddf21619aef842aa))
* **cli:** leave stdin alone when a command without a body has all its arguments ([#16](https://github.com/MercuryTechnologies/mercury-cli/issues/16)) ([925de9e](https://github.com/MercuryTechnologies/mercury-cli/commit/925de9e06e044e2eb2e69dd507c96c6a8058c32b))
* **cli:** print list results as one JSON array with --format json ([#17](https://github.com/MercuryTechnologies/mercury-cli/issues/17)) ([77fce86](https://github.com/MercuryTechnologies/mercury-cli/commit/77fce8675268a3d644cab3d3b3cd4ad7113d1478))

## [0.14.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.13.2...v0.14.0) (2026-12-07)


### Features

* **cli:** update apply for agent onboarding endpoint and ship unmark-paid ([#12](https://github.com/MercuryTechnologies/mercury-cli/issues/12)) ([db21acb](https://github.com/MercuryTechnologies/mercury-cli/commit/db21acb9b4bb16d68761d030b03ce1444d46db6b))


### Chores

* request team-api reviews with CODEOWNERS ([5a2e374](https://github.com/MercuryTechnologies/mercury-cli/commit/5a2e374b7f68d3095c6c55ba1b3ec741d5bad4be))
* **stlc:** seal cli custom-code tracking to unblock CLI generation ([8189593](https://github.com/MercuryTechnologies/mercury-cli/commit/8189593bd1d887b73eb3dca7c0347f9bebcc882a))

## [0.13.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.13.1...v0.13.2) (2026-11-17)


### Chores

* request team-api reviews with CODEOWNERS ([#104](https://github.com/MercuryTechnologies/mercury-cli/issues/104)) ([52f547e](https://github.com/MercuryTechnologies/mercury-cli/commit/52f547e9011246d5d8263978eaa2ea2027744020))

## [0.13.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.13.0...v0.13.1) (2026-11-17)


### Bug Fixes

* **ci:** build against the pinned Go SDK when staging has no matching branch ([#5](https://github.com/MercuryTechnologies/mercury-cli/issues/5)) ([c0662b0](https://github.com/MercuryTechnologies/mercury-cli/commit/c0662b0ac5aeabbd6a9475942bdcdcc158c3556c))
* **cli:** nest resource groups at startup so CLI codegen replays cleanly ([#6](https://github.com/MercuryTechnologies/mercury-cli/issues/6)) ([5182e72](https://github.com/MercuryTechnologies/mercury-cli/commit/5182e72b328787dfdf7925763f41883bfc83fd4e))

## [0.13.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.12.1...v0.13.0) (2026-11-07)


### Features

* **cli:** nest receipts under spend ([#3](https://github.com/MercuryTechnologies/mercury-cli/issues/3)) ([2bb7787](https://github.com/MercuryTechnologies/mercury-cli/commit/2bb778782d64845f86d819da1db5d58b66833994))


### Chores

* sync specs from MWB@v2026.11.05.81407+62d8d35 ([ee9b88a](https://github.com/MercuryTechnologies/mercury-cli/commit/ee9b88a523bc4a8502aa6f52db3ab84be6e696a0))

## [0.12.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.12.0...v0.12.1) (2026-11-04)


### Chores

* sync specs from MWB@v2026.11.03.80920+bac334b ([e218714](https://github.com/MercuryTechnologies/mercury-cli/commit/e218714087d8066710542069d0216b7e96423c03))

## [0.12.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.8...v0.12.0) (2026-11-03)


### Features

* **cli:** nest budgets under spend ([#2](https://github.com/MercuryTechnologies/mercury-cli/issues/2)) ([ff7497a](https://github.com/MercuryTechnologies/mercury-cli/commit/ff7497a3e77c50b7e18c99d6f082dfeb519da8a2))


### Chores

* sync specs from MWB@v2026.10.22.79082+c8e8513 ([b770ec6](https://github.com/MercuryTechnologies/mercury-cli/commit/b770ec6ee7870dec852637fd773c2813a3506ad2))

## [0.11.8](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.7...v0.11.8) (2026-08-12)


### Chores

* sync specs from MWB@v2026.08.11.71496+6a2220d ([3de060d](https://github.com/MercuryTechnologies/mercury-cli/commit/3de060d1856054db84b4cb0b438eee8dc4cc8251))

## [0.11.7](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.6...v0.11.7) (2026-08-11)


### Chores

* sync specs from MWB@v2026.08.11.71430+91b495e ([711c35a](https://github.com/MercuryTechnologies/mercury-cli/commit/711c35a5868c1720d39e64b25b1dc05c9a92929b))

## [0.11.6](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.5...v0.11.6) (2026-08-07)


### Chores

* add payment method field to recipients ([7c2d884](https://github.com/MercuryTechnologies/mercury-cli/commit/7c2d8845e886fdef1b3760a6ec54516cda29f7a4))

## [0.11.5](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.4...v0.11.5) (2026-08-05)


### Chores

* add delete recipient invite endpoint ([e98271c](https://github.com/MercuryTechnologies/mercury-cli/commit/e98271c6368630f99825e94dcab5d884350f5685))

## [0.11.4](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.3...v0.11.4) (2026-08-04)


### Chores

* add create invites endpoint ([2d82502](https://github.com/MercuryTechnologies/mercury-cli/commit/2d825029f552217278eead14c1e70f72a88736fa))

## [0.11.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.2...v0.11.3) (2026-08-04)


### Chores

* list recipient invites ([da49620](https://github.com/MercuryTechnologies/mercury-cli/commit/da496202c6d448461c893861189e71f7d1bc6646))

## [0.11.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.1...v0.11.2) (2026-08-04)


### Chores

* update flake vendorHash after go.mod change ([ba60f6c](https://github.com/MercuryTechnologies/mercury-cli/commit/ba60f6c77fe416cd5039f3895a3c43a31dcc1cb4))

## [0.11.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.11.0...v0.11.1) (2026-07-27)


### Chores

* sync specs from MWB@v2026.07.24.69740+5f1d63c ([11f925e](https://github.com/MercuryTechnologies/mercury-cli/commit/11f925eb13c642a17662c114a884bbc32bf3725f))

## 0.11.0 (2026-07-22)

Full Changelog: [v0.10.3...v0.11.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.10.3...v0.11.0)

### Features

* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([16bc944](https://github.com/MercuryTechnologies/mercury-cli/commit/16bc944a408f23b9af467942062d19ac0e63ea2f))


### Chores

* force build ([2e0e8b7](https://github.com/MercuryTechnologies/mercury-cli/commit/2e0e8b734c2d7df7e51eccdc5646f6b892be1619))
* update OpenAPI spec from 43b38fa39742f594961949509856450fc29ec547 ([0bb2ea1](https://github.com/MercuryTechnologies/mercury-cli/commit/0bb2ea1d2702dbf741e266589cb5305f3ac724a9))
* update OpenAPI spec from a4808a0da19a13b08a1eeb23d028307913311584 ([1951ee8](https://github.com/MercuryTechnologies/mercury-cli/commit/1951ee8c0b68dbbaee059cafd3d2ba5563518995))
* update OpenAPI spec from a8b82e908b7f4bca9acaa90b5e39fc3cdc00cf36 ([c60533d](https://github.com/MercuryTechnologies/mercury-cli/commit/c60533d0751c0c2bd27c928c24a387b7b7f98fb0))
* update OpenAPI spec from cbbbc206ad9a63468d4ce498e294d56d53611b25 ([5358eba](https://github.com/MercuryTechnologies/mercury-cli/commit/5358eba59846d02c76c55d4414bdec77990a7208))
* update OpenAPI spec from d629734977c8187eb2c13b555baf0cfb84c9021b ([f1563cf](https://github.com/MercuryTechnologies/mercury-cli/commit/f1563cf353727edb7f998bd5147086d095d4db6c))

## 0.10.3 (2026-07-08)

Full Changelog: [v0.10.2...v0.10.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.10.2...v0.10.3)

### Chores

* update OpenAPI spec from 07a1be8bf61c9a359648e771c144f1319aac3740 ([1653a67](https://github.com/MercuryTechnologies/mercury-cli/commit/1653a67ccf9a2a409f06fa6dda72ba5f0d6aa450))

## 0.10.2 (2026-06-22)

Full Changelog: [v0.10.1...v0.10.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.10.1...v0.10.2)

### Bug Fixes

* correct cards command descriptions ([94d48d2](https://github.com/MercuryTechnologies/mercury-cli/commit/94d48d215b036e109e9fc511249d98105864d5f4))

## 0.10.1 (2026-06-22)

Full Changelog: [v0.10.0...v0.10.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.10.0...v0.10.1)

### Chores

* add readme samples ([b0ef3dc](https://github.com/MercuryTechnologies/mercury-cli/commit/b0ef3dc6c9c68977436263fac18b71c4486ae9eb))
* manual updates ([0110564](https://github.com/MercuryTechnologies/mercury-cli/commit/011056475585cb3966c9d692907afbf6dd07eeab))

## 0.10.0 (2026-06-05)

Full Changelog: [v0.9.2...v0.10.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.9.2...v0.10.0)

### Features

* add apply --template to scaffold an application YAML ([#81](https://github.com/MercuryTechnologies/mercury-cli/issues/81)) ([3f32ef7](https://github.com/MercuryTechnologies/mercury-cli/commit/3f32ef794654f6f1d8b14916e6968be8cdc626e5))

## 0.9.2 (2026-06-01)

Full Changelog: [v0.9.1...v0.9.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.9.1...v0.9.2)

### Bug Fixes

* surface onboarding apply as top-level mercury apply command ([6951b9e](https://github.com/MercuryTechnologies/mercury-cli/commit/6951b9e6d231763650d228b086858aa1b0e2341c))

## 0.9.1 (2026-06-01)

Full Changelog: [v0.9.0...v0.9.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.9.0...v0.9.1)

### Bug Fixes

* unpin mercury-go to v0.12.1 and migrate onboarding submit-&gt;apply ([eb5c057](https://github.com/MercuryTechnologies/mercury-cli/commit/eb5c057a22badbdf09e9c946b04fcd074e852c28))


### Chores

* submit to apply ([a095492](https://github.com/MercuryTechnologies/mercury-cli/commit/a095492e627c0f14fbc5ea321d3b85b53cee2633))

## 0.9.0 (2026-05-27)

Full Changelog: [v0.8.2...v0.9.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.8.2...v0.9.0)

### Features

* **api:** manual updates ([08cdb59](https://github.com/MercuryTechnologies/mercury-cli/commit/08cdb5952089ebd3a3eec6dd1a8a2e1f7001e8a9))
* **api:** manual updates ([23375f4](https://github.com/MercuryTechnologies/mercury-cli/commit/23375f464265f6d25affcc3114393c4f5d80935b))


### Chores

* bump flake vendorHash for mercury-go 0.10.0 ([bd7ba9b](https://github.com/MercuryTechnologies/mercury-cli/commit/bd7ba9b839215974b20b63cc8de4c8d3f8115c08))

## 0.8.2 (2026-05-19)

Full Changelog: [v0.8.1...v0.8.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.8.1...v0.8.2)

## 0.8.1 (2026-05-18)

Full Changelog: [v0.8.0...v0.8.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.8.0...v0.8.1)

## 0.8.0 (2026-05-15)

Full Changelog: [v0.7.3...v0.8.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.7.3...v0.8.0)

### Features

* **api:** manual updates ([6c80e34](https://github.com/MercuryTechnologies/mercury-cli/commit/6c80e34a904cb550d74d09206793db155ed4f77b))
* **api:** manual updates for onboarding api ([de3424e](https://github.com/MercuryTechnologies/mercury-cli/commit/de3424e8c5d607d520d719f5e4ec250c6df62276))


### Chores

* update OpenAPI spec from fa9ecd521cf1448c5b2f23cede689f99ade606b9 ([437aa43](https://github.com/MercuryTechnologies/mercury-cli/commit/437aa43f3388e09972e8e701382621e4b706586c))

## 0.7.3 (2026-05-14)

Full Changelog: [v0.7.2...v0.7.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.7.2...v0.7.3)

### Chores

* **internal:** codegen related update ([e7a7852](https://github.com/MercuryTechnologies/mercury-cli/commit/e7a7852211ef8fd3d5cfb9d208c904e449ff85ff))
* **internal:** codegen related update ([7eee3c9](https://github.com/MercuryTechnologies/mercury-cli/commit/7eee3c96dd369926e2b9ae8633d91899669efd8e))
* update OpenAPI spec from 0cde29c1f4502d1067f547752b695d75aa4f0dd9 ([6364784](https://github.com/MercuryTechnologies/mercury-cli/commit/6364784daad3c3ce7da2608e0f9cd963194499b3))

## 0.7.2 (2026-05-13)

Full Changelog: [v0.7.1...v0.7.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.7.1...v0.7.2)

### Chores

* update OpenAPI spec from b8efe25c41c7115523ba02ee534fbbc8230ff942 ([c8eacd4](https://github.com/MercuryTechnologies/mercury-cli/commit/c8eacd45c70191b3ee0cb7def71b27a560593bba))

## 0.7.1 (2026-05-07)

Full Changelog: [v0.7.0...v0.7.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.7.0...v0.7.1)

### Chores

* **internal:** codegen related update ([eedb81c](https://github.com/MercuryTechnologies/mercury-cli/commit/eedb81c13f976d6b33a9e967b6fe05b53447d702))
* **nix:** add Nix overlay ([#59](https://github.com/MercuryTechnologies/mercury-cli/issues/59)) ([6c16ea1](https://github.com/MercuryTechnologies/mercury-cli/commit/6c16ea1e77ed0b038b45ae16b95b9071d644bf90))
* redact api-key headers in debug logs ([379473f](https://github.com/MercuryTechnologies/mercury-cli/commit/379473fd5e565cf76d4a86a95c590630a27b7ed4))

## 0.7.0 (2026-04-29)

Full Changelog: [v0.6.14...v0.7.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.14...v0.7.0)

### Features

* support passing path and query params over stdin ([373d25c](https://github.com/MercuryTechnologies/mercury-cli/commit/373d25cd62978f8f4f5d57ff336e6b0370a753f0))

## 0.6.14 (2026-04-29)

Full Changelog: [v0.6.13...v0.6.14](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.13...v0.6.14)

### Bug Fixes

* flags for nullable body scalar fields are strictly typed ([629d130](https://github.com/MercuryTechnologies/mercury-cli/commit/629d1301bcfc4317e9a45e5d867cbba16cf54075))

## 0.6.13 (2026-04-29)

Full Changelog: [v0.6.12...v0.6.13](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.12...v0.6.13)

### Bug Fixes

* **cli:** correctly load zsh autocompletion ([96f1fe6](https://github.com/MercuryTechnologies/mercury-cli/commit/96f1fe61c1c8ebea91c5d2186c95b5e9c1022859))

## 0.6.12 (2026-04-29)

Full Changelog: [v0.6.11...v0.6.12](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.11...v0.6.12)

### Bug Fixes

* sorry, sold out ([96b583e](https://github.com/MercuryTechnologies/mercury-cli/commit/96b583edc12d7e7220cd13af625ad79556e50437))

## 0.6.11 (2026-04-29)

Full Changelog: [v0.6.10...v0.6.11](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.10...v0.6.11)

### Bug Fixes

* hat supports CA ([e764fcb](https://github.com/MercuryTechnologies/mercury-cli/commit/e764fcbae2287797acc3ab81685c946180fd0739))
* **jsonview:** strip control bytes from string values in explore mode ([#51](https://github.com/MercuryTechnologies/mercury-cli/issues/51)) ([dd8f0b7](https://github.com/MercuryTechnologies/mercury-cli/commit/dd8f0b74859e2159f4a5a8f89ca4e9e5c00dcc40))

## 0.6.10 (2026-04-28)

Full Changelog: [v0.6.9...v0.6.10](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.9...v0.6.10)

### Bug Fixes

* **auth:** set timeouts on the OAuth callback HTTP server ([#50](https://github.com/MercuryTechnologies/mercury-cli/issues/50)) ([f6327b1](https://github.com/MercuryTechnologies/mercury-cli/commit/f6327b1bdcf8eac3463a8c7ef7204fbc6627904f))

## 0.6.9 (2026-04-28)

Full Changelog: [v0.6.8...v0.6.9](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.8...v0.6.9)

### Bug Fixes

* **auth:** respect context deadline in OAuth token requests ([#49](https://github.com/MercuryTechnologies/mercury-cli/issues/49)) ([10f630b](https://github.com/MercuryTechnologies/mercury-cli/commit/10f630b915a76139fd28b93b5bf83842af863177))

## 0.6.8 (2026-04-28)

Full Changelog: [v0.6.7...v0.6.8](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.7...v0.6.8)

### Bug Fixes

* clarify shipping address prompt as line 1 ([2a53a3f](https://github.com/MercuryTechnologies/mercury-cli/commit/2a53a3f3ce4eb08eb48d19956918100b759ffeb2))

## 0.6.7 (2026-04-28)

Full Changelog: [v0.6.6...v0.6.7](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.6...v0.6.7)

### Chores

* revert custom mercury-go pin ([573cbbc](https://github.com/MercuryTechnologies/mercury-cli/commit/573cbbcf27c70bc75567bceb2d5bb0f74fb32a05))
* update flake vendorHash for go.sum changes ([eecb9ca](https://github.com/MercuryTechnologies/mercury-cli/commit/eecb9cafe4d3fffc416f2e866c690843475e75e4))
* update OpenAPI spec from 915a0ba3e3f52bbd165420618396b2fd674694d6 ([72d127d](https://github.com/MercuryTechnologies/mercury-cli/commit/72d127d02e27d73918ffbe8d21c01b08114b9871))

## 0.6.6 (2026-04-28)

Full Changelog: [v0.6.5...v0.6.6](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.5...v0.6.6)

### Bug Fixes

* shorten --raw-output help description to fit on one line ([e9a1a1d](https://github.com/MercuryTechnologies/mercury-cli/commit/e9a1a1d601ec02898deca0bf6a161f4d6f8f37c6))
* update flake vendorHash for go.sum changes ([fd78f55](https://github.com/MercuryTechnologies/mercury-cli/commit/fd78f554ae1f1f790864a5a27cd4903e1bec2846))


### Chores

* **internal:** codegen related update ([0fc96ef](https://github.com/MercuryTechnologies/mercury-cli/commit/0fc96ef917d1e4a7b2b483b8afec5e2893b785c3))
* **internal:** codegen related update ([1de7c80](https://github.com/MercuryTechnologies/mercury-cli/commit/1de7c8027a9e9c6ce6e05e3d60c0f728031392b5))
* **internal:** version bump ([f58323a](https://github.com/MercuryTechnologies/mercury-cli/commit/f58323aa43cd78259dc9bf16170d6a08e3fb1724))

## 0.6.5 (2026-04-24)

Full Changelog: [v0.6.4...v0.6.5](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.4...v0.6.5)

### Chores

* restore hat ([25f03b4](https://github.com/MercuryTechnologies/mercury-cli/commit/25f03b4ef24a8844fa245c5bdf0b9d181a407255))

## 0.6.4 (2026-04-23)

Full Changelog: [v0.6.3...v0.6.4](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.3...v0.6.4)

## 0.6.3 (2026-04-22)

Full Changelog: [v0.6.2...v0.6.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.2...v0.6.3)

### Chores

* **internal:** more robust bootstrap script ([17ed010](https://github.com/MercuryTechnologies/mercury-cli/commit/17ed01033e360ebad9202d478ccf16edb1b3e912))

## 0.6.2 (2026-04-21)

Full Changelog: [v0.6.1...v0.6.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.1...v0.6.2)

### Bug Fixes

* **auth:** revoke tokens on logout ([#32](https://github.com/MercuryTechnologies/mercury-cli/issues/32)) ([dd314ed](https://github.com/MercuryTechnologies/mercury-cli/commit/dd314ed390d470185931de66eef46c10d7da6654))


### Chores

* **auth:** link to team settings from oauth scope-denied error ([b748567](https://github.com/MercuryTechnologies/mercury-cli/commit/b7485670fc09ca9a4a2e62ac827723d758d6285d))

## 0.6.1 (2026-04-21)

Full Changelog: [v0.6.0...v0.6.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.6.0...v0.6.1)

### Bug Fixes

* **auth:** clarify oauth error when account lacks API access ([d53a5a4](https://github.com/MercuryTechnologies/mercury-cli/commit/d53a5a4a73316a99d5ec83f11b697e3c3371183f))

## 0.6.0 (2026-04-21)

Full Changelog: [v0.5.4...v0.6.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.5.4...v0.6.0)

### Features

* **auth:** store OAuth tokens in system keyring ([#35](https://github.com/MercuryTechnologies/mercury-cli/issues/35)) ([f870af5](https://github.com/MercuryTechnologies/mercury-cli/commit/f870af537ec82d96759ab6efe729f7de43cb2133))

## 0.5.4 (2026-04-21)

Full Changelog: [v0.5.3...v0.5.4](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.5.3...v0.5.4)

### Bug Fixes

* **auth:** preserve refresh token when server omits it from response ([#31](https://github.com/MercuryTechnologies/mercury-cli/issues/31)) ([1f6e480](https://github.com/MercuryTechnologies/mercury-cli/commit/1f6e480ce4d08c3b5065a3772d0a0bebd06b9e53))

## 0.5.3 (2026-04-21)

Full Changelog: [v0.5.2...v0.5.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.5.2...v0.5.3)

## 0.5.2 (2026-04-21)

Full Changelog: [v0.5.1...v0.5.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.5.1...v0.5.2)

### Chores

* **cli:** use `ShowJSONOpts` as argument to `formatJSON` instead of many positionals ([bb8b823](https://github.com/MercuryTechnologies/mercury-cli/commit/bb8b823739e6b09ad50d381ac37bc906c882588f))
* **internal:** version bump ([314e628](https://github.com/MercuryTechnologies/mercury-cli/commit/314e6281aebe96d9fe3663c70b79fe6be91c6d0f))

## 0.5.1 (2026-04-21)

Full Changelog: [v0.5.0...v0.5.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.5.0...v0.5.1)

## 0.5.0 (2026-04-21)

Full Changelog: [v0.4.3...v0.5.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.4.3...v0.5.0)

### Features

* add nix flake to enable `nix run github:MercuryTechnologies/mercury-cli` ([692baee](https://github.com/MercuryTechnologies/mercury-cli/commit/692baee1a9a96606426bbb685d5fcfed34b8f583))

## 0.4.3 (2026-04-20)

Full Changelog: [v0.4.2...v0.4.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.4.2...v0.4.3)

### Documentation

* README rewrite ([13d1922](https://github.com/MercuryTechnologies/mercury-cli/commit/13d1922beefb46291665fd7493324fcb3bb0466b))
* rewrite payments flag descriptions for clarity ([011c321](https://github.com/MercuryTechnologies/mercury-cli/commit/011c3218ac489d2f6d7dcbdc25e4b774dfac5879))

## 0.4.2 (2026-04-20)

Full Changelog: [v0.4.1...v0.4.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.4.1...v0.4.2)

## 0.4.1 (2026-04-17)

Full Changelog: [v0.4.0...v0.4.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.4.0...v0.4.1)

### Bug Fixes

* **cli:** polish help output and auth command descriptions ([c9c7f19](https://github.com/MercuryTechnologies/mercury-cli/commit/c9c7f1970290bfc4c3003542113981b52a0d2e9d))


### Chores

* **cli:** remove hat command ([5e8f20c](https://github.com/MercuryTechnologies/mercury-cli/commit/5e8f20c8d105b9e6557d2c2e00f9e1eb9dbc5fb2))

## 0.4.0 (2026-04-17)

Full Changelog: [v0.3.3...v0.4.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.3.3...v0.4.0)

### Features

* **cli:** add `--raw-output`/`-r` option to print raw (non-JSON) strings ([a991deb](https://github.com/MercuryTechnologies/mercury-cli/commit/a991deb8a557a00eef4446195d7ba60b881640a4))
* **cli:** send filename and content type when reading input from files ([f4f47df](https://github.com/MercuryTechnologies/mercury-cli/commit/f4f47df738271ab0cecbf00a29aee50d1472f727))


### Chores

* **ci:** support manually triggering release workflow ([c0cf296](https://github.com/MercuryTechnologies/mercury-cli/commit/c0cf296c34722d27642bcb215fe8bfda798449c6))

## 0.3.3 (2026-04-17)

Full Changelog: [v0.3.2...v0.3.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.3.2...v0.3.3)

### Bug Fixes

* **cli:** notify when update is available and add upgrade command ([6b97848](https://github.com/MercuryTechnologies/mercury-cli/commit/6b978487628a649ed56c8f01b4be016189e63833))

## 0.3.2 (2026-04-17)

Full Changelog: [v0.3.1...v0.3.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.3.1...v0.3.2)

### Bug Fixes

* **auth:** style oauth success and error screens ([3b69d0f](https://github.com/MercuryTechnologies/mercury-cli/commit/3b69d0ff54b33404a4228192a168fede6dad729a))

## 0.3.1 (2026-04-16)

Full Changelog: [v0.3.0...v0.3.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.3.0...v0.3.1)

### Chores

* **cli:** switch long lists of positional args over to param structs ([20b5a98](https://github.com/MercuryTechnologies/mercury-cli/commit/20b5a98a8187bf6be83487d11da2c89997ca1136))

## 0.3.0 (2026-04-15)

Full Changelog: [v0.2.9...v0.3.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.9...v0.3.0)

### Features

* **cli:** alias parameters in data with `x-stainless-cli-data-alias` ([563581a](https://github.com/MercuryTechnologies/mercury-cli/commit/563581aa53074a6c3ed84b9f5088cc748f3b909e))


### Chores

* add documentation for ./scripts/link ([9fe6012](https://github.com/MercuryTechnologies/mercury-cli/commit/9fe6012b9af83698404099dc2f63b3d932ccdf9f))
* **cli:** fall back to JSON when using default "explore" with non-TTY ([3c69085](https://github.com/MercuryTechnologies/mercury-cli/commit/3c69085164c2666aa5b08be3eabc1c439438f5c3))

## 0.2.9 (2026-04-13)

Full Changelog: [v0.2.8...v0.2.9](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.8...v0.2.9)

## 0.2.8 (2026-04-13)

Full Changelog: [v0.2.7...v0.2.8](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.7...v0.2.8)

## 0.2.7 (2026-04-13)

Full Changelog: [v0.2.6...v0.2.7](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.6...v0.2.7)

### Refactors

* rename list_transactions -&gt; transactions ([2f970cb](https://github.com/MercuryTechnologies/mercury-cli/commit/2f970cb2e189e3718b98f40c172732258bebaa54))

## 0.2.6 (2026-04-13)

Full Changelog: [v0.2.5...v0.2.6](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.5...v0.2.6)

## 0.2.5 (2026-04-13)

Full Changelog: [v0.2.4...v0.2.5](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.4...v0.2.5)

## 0.2.4 (2026-04-13)

Full Changelog: [v0.2.3...v0.2.4](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.3...v0.2.4)

### Chores

* remove old list_attachments. ([93d1c40](https://github.com/MercuryTechnologies/mercury-cli/commit/93d1c405ab56bf79459cf799cd55932ab9cbf473))


### Refactors

* consolidate money movement into single payments resource ([a7b610a](https://github.com/MercuryTechnologies/mercury-cli/commit/a7b610a8ad2f2f73720f0d25e30f41951ea5e54e))
* make attachments a sub resource ([e9b8414](https://github.com/MercuryTechnologies/mercury-cli/commit/e9b8414564623d4e802654ee4ef281204851a1fb))
* move ar attachments as a sub resrource ([a667236](https://github.com/MercuryTechnologies/mercury-cli/commit/a667236dfeb3aadf073f1c18f1da6a0b0015c8d2))
* rename upload_attachment -&gt; attach ([503dc81](https://github.com/MercuryTechnologies/mercury-cli/commit/503dc81d79f996b7f6cf78d3def0ce5c8cfb1209))
* unify statements into single resource with account/treasury subresources ([3ed5a0b](https://github.com/MercuryTechnologies/mercury-cli/commit/3ed5a0bc0b178b8b75f1a14a49fb0878f70a1228))
* unify transactions listing into single resource ([6ebff83](https://github.com/MercuryTechnologies/mercury-cli/commit/6ebff83fef8adffac20706406bd6ceaed6893589))

## 0.2.3 (2026-04-10)

Full Changelog: [v0.2.2...v0.2.3](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.2...v0.2.3)

## 0.2.2 (2026-04-10)

Full Changelog: [v0.2.1...v0.2.2](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.1...v0.2.2)

## 0.2.1 (2026-04-10)

Full Changelog: [v0.2.0...v0.2.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.2.0...v0.2.1)

### Bug Fixes

* **cli:** fix incompatible Go types for flag generated as array of maps ([cadc5dd](https://github.com/MercuryTechnologies/mercury-cli/commit/cadc5dd76c3e9685912e9f2ce2b2597840e9029e))
* fix for failing to drop invalid module replace in link script ([ba1a25e](https://github.com/MercuryTechnologies/mercury-cli/commit/ba1a25e1955da4a575e37dc351a9ba3e46e08f45))

## 0.2.0 (2026-04-10)

Full Changelog: [v0.1.1...v0.2.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.1.1...v0.2.0)

### ⚠ BREAKING CHANGES

* remove account.get_transaction

### Features

* remove account.get_transaction ([c6bc7c3](https://github.com/MercuryTechnologies/mercury-cli/commit/c6bc7c3e4a4dcd55144c028b5622a33ce7b54c90))


### Bug Fixes

* get events typo ([24cd315](https://github.com/MercuryTechnologies/mercury-cli/commit/24cd3157982b05b3f545e73810c3407db51469b9))


### Chores

* **cli:** additional test cases for `ShowJSONIterator` ([777e10c](https://github.com/MercuryTechnologies/mercury-cli/commit/777e10cad687ff4e35bfffcba7631436791b310d))
* **cli:** let `--format raw` be used in conjunction with `--transform` ([d835896](https://github.com/MercuryTechnologies/mercury-cli/commit/d8358961bd2309d523d77f4d8837aecc5f2f297c))
* fix attachments typo ([8629d7d](https://github.com/MercuryTechnologies/mercury-cli/commit/8629d7dbba404424aa47af2ac4ebae93c232b109))
* **internal:** codegen related update ([97c5744](https://github.com/MercuryTechnologies/mercury-cli/commit/97c5744bc85b6910421ce86a044c1a73d131646a))


### Documentation

* remove fake api token example ([d0bbe9d](https://github.com/MercuryTechnologies/mercury-cli/commit/d0bbe9d4419a864bf4f5b13a6ca429f47eb66fe8))


### Styles

* rename "retrieve" to "get" ([570eaea](https://github.com/MercuryTechnologies/mercury-cli/commit/570eaea86443294b09e2a871f023abb1879656a6))
* rename `organization` to `org` ([e236ed8](https://github.com/MercuryTechnologies/mercury-cli/commit/e236ed8eb66f42055e3407ef3cb7d99d016ed020))
* use `download` as method ([5d4398a](https://github.com/MercuryTechnologies/mercury-cli/commit/5d4398a5696c2a2f142a341bbe85339a8ab36060))


### Refactors

* create cards resource ([3f908bd](https://github.com/MercuryTechnologies/mercury-cli/commit/3f908bdadb8048c99f9eb9dedaf82c68fd569b67))
* make `customers` top level resource ([c9fecfc](https://github.com/MercuryTechnologies/mercury-cli/commit/c9fecfc9e6404e63324038f284523245b5b09946))
* make `invoices` top level resource ([027f3b4](https://github.com/MercuryTechnologies/mercury-cli/commit/027f3b45f6fbe557869f5d5ab262e7d58dc5f61e))

## 0.1.1 (2026-04-08)

Full Changelog: [v0.1.0...v0.1.1](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.1.0...v0.1.1)

### Bug Fixes

* remove basicAuth ([ff77abc](https://github.com/MercuryTechnologies/mercury-cli/commit/ff77abc7b05dcec7fd1dae8891c8fe06c4cc1cbc))

## 0.1.0 (2026-04-08)

Full Changelog: [v0.0.1...v0.1.0](https://github.com/MercuryTechnologies/mercury-cli/compare/v0.0.1...v0.1.0)

### Features

* add `--max-items` flag for paginated/streaming endpoints ([9a328e6](https://github.com/MercuryTechnologies/mercury-cli/commit/9a328e6b1e133353e8fe6a4518ab54c541def136))
* add default description for enum CLI flags without an explicit description ([9ef297b](https://github.com/MercuryTechnologies/mercury-cli/commit/9ef297ba79693f9abb3437382cb8892c57db3587))
* add support for file downloads from binary response endpoints ([00f7fa0](https://github.com/MercuryTechnologies/mercury-cli/commit/00f7fa0930990f87f3ead2bd0d0e9703d169f8d2))
* allow `-` as value representing stdin to binary-only file parameters in CLIs ([18237f7](https://github.com/MercuryTechnologies/mercury-cli/commit/18237f7ba547f392bbe81965b31dcc0fed751978))
* **api:** cursor_id_request_send_money ([858e7b4](https://github.com/MercuryTechnologies/mercury-cli/commit/858e7b4e256aa0c48c42d607ba64f8f012d2f79b))
* **api:** manual updates ([ec941a1](https://github.com/MercuryTechnologies/mercury-cli/commit/ec941a1aee318337e0619af7490e452447f1b8ab))
* **api:** manual updates ([b6dcca0](https://github.com/MercuryTechnologies/mercury-cli/commit/b6dcca03662331f2c587996da3fb93c87974d646))
* **api:** manual updates ([dc4bf65](https://github.com/MercuryTechnologies/mercury-cli/commit/dc4bf6501a03f52e0b48363ac8bc1d9948fd39fe))
* **api:** manual updates ([ec5c2c5](https://github.com/MercuryTechnologies/mercury-cli/commit/ec5c2c54a2e33aa9a9be7db1501ea258b2ff36f9))
* **api:** manual updates ([3ae5336](https://github.com/MercuryTechnologies/mercury-cli/commit/3ae533632df242cf7cd922929e1c18ce11b020b1))
* **api:** manual updates ([386aaa9](https://github.com/MercuryTechnologies/mercury-cli/commit/386aaa9fb0c673756e2c5873df2b05c4ef37cbcb))
* **api:** manual updates ([cc6d089](https://github.com/MercuryTechnologies/mercury-cli/commit/cc6d0898d02bf3dce7ada356003c4eb2e1bda991))
* **api:** manual updates ([3830d03](https://github.com/MercuryTechnologies/mercury-cli/commit/3830d03ae30c4998925a70f8a3afdcb07c12b1b1))
* **api:** manual updates ([fdf9d35](https://github.com/MercuryTechnologies/mercury-cli/commit/fdf9d35f14b6b8504ecace2b7f10b20d6840c3a9))
* **api:** manual updates ([ce4b5eb](https://github.com/MercuryTechnologies/mercury-cli/commit/ce4b5eb702c1dd23ab6a5805ad5ef82ee61057a3))
* **api:** rename list_send_money_requests ([16a6bc1](https://github.com/MercuryTechnologies/mercury-cli/commit/16a6bc1dc1d4614e4aff6bf2d44a07a97de017f8))
* better error message if scheme forgotten in CLI `*_BASE_URL`/`--base-url` ([4e5762d](https://github.com/MercuryTechnologies/mercury-cli/commit/4e5762d33798461605c30476e84908a56471f3c2))
* binary-only parameters become CLI flags that take filenames only ([71d6303](https://github.com/MercuryTechnologies/mercury-cli/commit/71d63032afe5e1c283959ca8c97b69b99f16457d))
* improved documentation and flags for client options ([d0e9f2e](https://github.com/MercuryTechnologies/mercury-cli/commit/d0e9f2e65f88e87ee1018cc153317edd1b825b5a))
* set CLI flag constant values automatically where `x-stainless-const` is set ([5d32cf5](https://github.com/MercuryTechnologies/mercury-cli/commit/5d32cf5d76885aba6c91e12c837faa39ac1e07d5))
* support passing required body params through pipes ([12c290d](https://github.com/MercuryTechnologies/mercury-cli/commit/12c290d239763618c9fcbd0cb6e3f53cadda0280))


### Bug Fixes

* add missing example parameters for test cases ([5552400](https://github.com/MercuryTechnologies/mercury-cli/commit/55524007383f17e5fbbe6b8d7786793764bee279))
* avoid printing usage errors twice ([83cb7ef](https://github.com/MercuryTechnologies/mercury-cli/commit/83cb7efd73b22b4db34ca6e2e9420784f4660ccb))
* avoid reading from stdin unless request body is form encoded or json ([060b66f](https://github.com/MercuryTechnologies/mercury-cli/commit/060b66f96f9e5b346a812b1a23f9d2e1a7089d3c))
* better support passing client args in any position ([fc33727](https://github.com/MercuryTechnologies/mercury-cli/commit/fc33727ce97f39783d670705320d500c65076f55))
* cli no longer hangs when stdin is attached to a pipe with empty input ([c10c8b0](https://github.com/MercuryTechnologies/mercury-cli/commit/c10c8b08b41d932ded99feed2b26583266db16d0))
* fall back to main branch if linking fails in CI ([2542ae1](https://github.com/MercuryTechnologies/mercury-cli/commit/2542ae173a1a78f35bb8a08bc4c27b0f80e310be))
* fix for encoding arrays with `any` type items ([7feca68](https://github.com/MercuryTechnologies/mercury-cli/commit/7feca68dd866eed942f608b8430b1816a2d1293a))
* fix for off-by-one error in pagination logic ([4c048fd](https://github.com/MercuryTechnologies/mercury-cli/commit/4c048fdfafb360c1c2ed986024c2ea136a51d897))
* fix for test cases with newlines in YAML and better error reporting ([988658c](https://github.com/MercuryTechnologies/mercury-cli/commit/988658c0ee850d9512ba578fb0bb712dd37ecb6d))
* fix quoting typo ([98119c0](https://github.com/MercuryTechnologies/mercury-cli/commit/98119c0dd549856e17fddfbf3d3f4d9fd9c133a2))
* handle empty data set using `--format explore` ([5decbc5](https://github.com/MercuryTechnologies/mercury-cli/commit/5decbc5cef1e1e9f97fb5133de550015a2109452))
* improve linking behavior when developing on a branch not in the Go SDK ([22c2566](https://github.com/MercuryTechnologies/mercury-cli/commit/22c2566c19e3ffe0ddb36bb6f2a33757df9b876d))
* improved workflow for developing on branches ([abab4d1](https://github.com/MercuryTechnologies/mercury-cli/commit/abab4d1a14b36a027235f7a8fcd13efbf062ba11))
* no longer require an API key when building on production repos ([4e1785f](https://github.com/MercuryTechnologies/mercury-cli/commit/4e1785facf50fe7fd4b665e696ccd31e9627e3ba))
* only set client options when the corresponding CLI flag or env var is explicitly set ([3d3daec](https://github.com/MercuryTechnologies/mercury-cli/commit/3d3daec0b163e2378b4ba06291b7a6a35cea8386))
* use `RawJSON` when iterating items with `--format explore` in the CLI ([1d0a1b4](https://github.com/MercuryTechnologies/mercury-cli/commit/1d0a1b4cb5e3a4f03421dae8af9b80f884fc2b12))


### Chores

* **ci:** skip lint on metadata-only changes ([99e6f7e](https://github.com/MercuryTechnologies/mercury-cli/commit/99e6f7e30d2fdd511c5072deb2cae3640e0f7478))
* **ci:** skip uploading artifacts on stainless-internal branches ([a49176b](https://github.com/MercuryTechnologies/mercury-cli/commit/a49176b779b737d3c2bca8d1970cb9437959b7f2))
* configure new SDK language ([9948c69](https://github.com/MercuryTechnologies/mercury-cli/commit/9948c699d53fac564415e791da1c134c53180f56))
* configure new SDK language ([423139c](https://github.com/MercuryTechnologies/mercury-cli/commit/423139cc9a7b7af0f354cb3ce46d504a806b19dc))
* **internal:** codegen related update ([faf6f32](https://github.com/MercuryTechnologies/mercury-cli/commit/faf6f32cfcee8083b8604058af9e4678c81c6c9d))
* **internal:** codegen related update ([8a2d4be](https://github.com/MercuryTechnologies/mercury-cli/commit/8a2d4be91c6947b22a27b4e2923c06a3b4aa335f))
* **internal:** codegen related update ([87660e7](https://github.com/MercuryTechnologies/mercury-cli/commit/87660e7072b54463437185f6efa714856ef74b6f))
* **internal:** codegen related update ([0f01ae6](https://github.com/MercuryTechnologies/mercury-cli/commit/0f01ae676b408e264c4525a4b539518a2b573575))
* **internal:** codegen related update ([f1cc7de](https://github.com/MercuryTechnologies/mercury-cli/commit/f1cc7de3beba48878c834cbe85d0394d4d54795d))
* **internal:** tweak CI branches ([0e68be9](https://github.com/MercuryTechnologies/mercury-cli/commit/0e68be99b4d668c02f714f9e9aea579ebef01754))
* **internal:** update gitignore ([3b8ccf2](https://github.com/MercuryTechnologies/mercury-cli/commit/3b8ccf2fdbbc97472ad8e9921ef435de36b26879))
* mark all CLI-related tests in Go with `t.Parallel()` ([4df9734](https://github.com/MercuryTechnologies/mercury-cli/commit/4df97340aa4044fd77be706008cb6784a0bba4a8))
* modify CLI tests to inject stdout so mutating `os.Stdout` isn't necessary ([48ace8c](https://github.com/MercuryTechnologies/mercury-cli/commit/48ace8c8c8975b4d3da885dac2c1310a83f29ac3))
* omit full usage information when missing required CLI parameters ([205a9c0](https://github.com/MercuryTechnologies/mercury-cli/commit/205a9c03f74fa0aa3fd824f17ac3b51f719f38a9))
* switch some CLI Go tests from `os.Chdir` to `t.Chdir` ([914f53c](https://github.com/MercuryTechnologies/mercury-cli/commit/914f53c3509091a37a14fc6f4a63b6f88eed7287))
* update OpenAPI spec from 3c46d6dcf348406bf338585fa316bce0918e8ad3 ([51c49e9](https://github.com/MercuryTechnologies/mercury-cli/commit/51c49e9b98781f07639afc58e2da8bb581532a3f))
* update OpenAPI spec from 72108644355aea945490035c66e83cc5f2344938 ([4e697c4](https://github.com/MercuryTechnologies/mercury-cli/commit/4e697c4a7e22150b8feec6865259aca054a0c6d4))
* update OpenAPI spec from a45da942ea4858e86718b1a132081277dbf81343 ([f5b64ee](https://github.com/MercuryTechnologies/mercury-cli/commit/f5b64ee28c76889ca05997389886fd1aec66240f))
* update OpenAPI spec from ef842a3c9c4d9d635ed6ab91cc18c629b01f01b7 ([cba380b](https://github.com/MercuryTechnologies/mercury-cli/commit/cba380b89cb6127e1a3a310b5f5b33f59169d4c1))
* update OpenAPI spec from v2026.03.02.11 ([3cab552](https://github.com/MercuryTechnologies/mercury-cli/commit/3cab552e80dca7875b69c8a00adf7de32946e379))
* update OpenAPI spec from v2026.03.02.13 ([3de0b91](https://github.com/MercuryTechnologies/mercury-cli/commit/3de0b91a2429bd8b14a9d6aae343fb0066cf6833))
* update OpenAPI spec from v2026.03.03.01 ([77547a2](https://github.com/MercuryTechnologies/mercury-cli/commit/77547a2550a1fe06dc1239e59cc8febc72021569))
* update OpenAPI spec from v2026.03.03.02 ([623719b](https://github.com/MercuryTechnologies/mercury-cli/commit/623719b409e26a255b1237dddf206597fe6915ae))
* update OpenAPI spec from v2026.03.03.10 ([5289d31](https://github.com/MercuryTechnologies/mercury-cli/commit/5289d31b66f1cf1221ecfe220b0560e171d1d820))
* update OpenAPI spec from v2026.03.03.16 ([1bf9e49](https://github.com/MercuryTechnologies/mercury-cli/commit/1bf9e49601626eae94ec5be067c0424ca636de9f))
* update OpenAPI spec from v2026.03.04.16 ([2143d9f](https://github.com/MercuryTechnologies/mercury-cli/commit/2143d9f5f60add692706514d5495ddbde04656ba))
* update SDK settings ([8e5d6e6](https://github.com/MercuryTechnologies/mercury-cli/commit/8e5d6e6e01d998272a9b8044004aaf2e6644ed1e))
* update SDK settings ([0776f0c](https://github.com/MercuryTechnologies/mercury-cli/commit/0776f0cfdf4ecbd92cced7d6ab9a231a0c0fe1ac))
* update SDK settings ([cb44652](https://github.com/MercuryTechnologies/mercury-cli/commit/cb446528f7984fa32996e8a90ff72c6c0ac6b6c5))
* update SDK settings ([1e2744e](https://github.com/MercuryTechnologies/mercury-cli/commit/1e2744e973c8cc3bd0f7d82dde24c15f6a4eae12))
* update SDK settings ([55708d2](https://github.com/MercuryTechnologies/mercury-cli/commit/55708d2900bce258e30cfbc54c807140b69fd9ee))
