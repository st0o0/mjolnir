# Changelog

## [0.1.0](https://github.com/st0o0/mjolnir/compare/v0.1.5...v0.1.0) (2026-12-21)


### Features

* add Go entrypoint with config parsing, NUT daemon management, health server and Prometheus metrics ([a03ce98](https://github.com/st0o0/mjolnir/commit/a03ce98af431b0eef89661ceaec9ecdbc8698c6a))
* decouple release-please from build workflow ([0538ba8](https://github.com/st0o0/mjolnir/commit/0538ba8ccf87f1569edc2143b120a0e0263b539c))
* dynamic prometheus metrics from all NUT variables with status flags and device info ([0175bc4](https://github.com/st0o0/mjolnir/commit/0175bc4e6a56a8b4f478d13cf8f55a28fe1168f4))
* export non-numeric NUT variables as Prometheus metrics and add /diagnostics endpoint ([2370cfb](https://github.com/st0o0/mjolnir/commit/2370cfb697bd45a5c30965d6b914811e5d694773))
* extend docker preset for base image digest pinning + automerge ([41c9842](https://github.com/st0o0/mjolnir/commit/41c9842059a865c7c5e9fa6388144bee366c4363))
* migrate to modular build and docker workflows ([a5d2241](https://github.com/st0o0/mjolnir/commit/a5d22416c178a184ba260dcda18d892632ebf128))
* migrate to multi-stage Dockerfile ([3956fbc](https://github.com/st0o0/mjolnir/commit/3956fbc05f5e6f5e452ffaa6d2ea2d3c0d1d73c0))
* migrate to slog, custom registry, improve testability and conventions ([2bb56ea](https://github.com/st0o0/mjolnir/commit/2bb56eaed3fb30258d7ded59150204e088c2aee7))
* replace shell entrypoint with Go binary in multi-stage Dockerfile ([0bb873e](https://github.com/st0o0/mjolnir/commit/0bb873e695eb90090a36a8da1b6beb515e4b3290))
* **security:** add source scan on PR/push, registry scan after release ([6e2659c](https://github.com/st0o0/mjolnir/commit/6e2659c243e794a0194d1b1d7294614aea92b027))
* support multiple NUT users via NUT_USER_&lt;n&gt;_* env vars ([2d55d18](https://github.com/st0o0/mjolnir/commit/2d55d187886806ed3e1b1583170a7db686776ea8))


### Bug Fixes

* add apk upgrade to resolve OpenSSL CVEs in runtime image ([639ba85](https://github.com/st0o0/mjolnir/commit/639ba85a60ad51f35d83491a8d5793f604a7f3e9))
* add id-token permission for cosign signing in dev builds ([11dafdf](https://github.com/st0o0/mjolnir/commit/11dafdfc1e28b15d303b33c2cd173234216d8cdc))
* chown /run/nut/ to nut:nut after config generation ([14afb03](https://github.com/st0o0/mjolnir/commit/14afb032b32425fc5d556598131f04793f846764))
* grant contents:read and drop paths filter in dev-build docker job ([3654a3b](https://github.com/st0o0/mjolnir/commit/3654a3ba082fd953cc2f7dc73f920f7ddeb66b5a))
* grant pull-requests/issues write permission to labeler and label-sync callers ([b9560a9](https://github.com/st0o0/mjolnir/commit/b9560a9c4573fc00dcc21d608c54e8973f744f43))
* ignore hadolint DL3064 false positive on NUT_USER and NUT_SECRET_NAME ([edbd277](https://github.com/st0o0/mjolnir/commit/edbd277dcf8d8e1ad0eaf1898a32125f12955f26))
* remove NUT_PASSWORD from ENV to satisfy hadolint DL3064 ([c9d1351](https://github.com/st0o0/mjolnir/commit/c9d135131e4ca493a368616d2d696e0f7aa77c84))
* resolve data race in TestRunLoopGracefulShutdownOrder ([6b0cc14](https://github.com/st0o0/mjolnir/commit/6b0cc14ed619fd7035d073ce6544c19d3fc827b2))
* resolve golangci-lint errcheck and staticcheck warnings ([fa2d078](https://github.com/st0o0/mjolnir/commit/fa2d07825862d5b039b1517a1cbad340bbc0bd43))
* **security:** add packages:read permission for reusable workflow compatibility ([464cdae](https://github.com/st0o0/mjolnir/commit/464cdaefd81c44a01d2c038f8c64908a28f5aa85))
* **security:** add trivy.yaml with DS-0002 skip and wire trivy-config ([1a77068](https://github.com/st0o0/mjolnir/commit/1a770686a86d4662438d0134d9d9113360e19346))
* **security:** use .trivyignore for DS-0002 skip instead of trivy.yaml ([483277c](https://github.com/st0o0/mjolnir/commit/483277c279f23dcac09d12742aac58ec42b9cd3a))
* update OpenSpec config to reflect Go tech stack ([c05f76b](https://github.com/st0o0/mjolnir/commit/c05f76bba52058ad64a4c0a2e916f9e513c5887f))
* use 0644 permissions for generated NUT config files ([32db7d5](https://github.com/st0o0/mjolnir/commit/32db7d563a134e89fe80a60d95342423416b1d6c))


### Documentation

* add README badges ([7731177](https://github.com/st0o0/mjolnir/commit/773117769ce46f00ed97b49f6b81eb9dd8883167))
* remove em dashes and simplify wording ([3224a59](https://github.com/st0o0/mjolnir/commit/3224a5957d137f8648d665d711691d5aaa64ed47))
* rewrite README for a more natural tone ([56f3f72](https://github.com/st0o0/mjolnir/commit/56f3f7230e58af9f95c78f3acc55a8949aa99daf))
* **security:** correct the reason for running as root in trivyignore ([94ab748](https://github.com/st0o0/mjolnir/commit/94ab7482644d6a69d9ebbcd2475b9e53521855ce))
* update README and add OpenSpec project config ([891e3ab](https://github.com/st0o0/mjolnir/commit/891e3abea549b3a211b34734c587294689d55fbe))


### Refactoring

* migrate to shared reusable workflows ([3b53083](https://github.com/st0o0/mjolnir/commit/3b53083150aacd2ca7832fab3089a559c256294b))
* rename CI jobs for cleaner GitHub check names ([9196adb](https://github.com/st0o0/mjolnir/commit/9196adb21c5ee28ea955cc51d94152cbb84b92b7))
* **security:** remove unused trivy.yaml placeholder ([87ad0c9](https://github.com/st0o0/mjolnir/commit/87ad0c938349345b38edb6bd6e76701c1c42081a))
* **security:** simplify to fs scan on PR/push and local image scan on schedule ([ab9c736](https://github.com/st0o0/mjolnir/commit/ab9c736b1bf958081bb0461ed7a895c547dd4716))


### Dependencies

* bump alpine from 3.22 to 3.24 ([969d6cd](https://github.com/st0o0/mjolnir/commit/969d6cd70689c40b40cbe7abaeaed4e09c823f26))
* bump alpine from 3.22 to 3.24 ([#1](https://github.com/st0o0/mjolnir/issues/1)) ([a476ef3](https://github.com/st0o0/mjolnir/commit/a476ef33bed086e804dee5e11d432f7362f8ec7b))
* bump golang from 1.26-alpine to 1.27-alpine ([4b32502](https://github.com/st0o0/mjolnir/commit/4b3250293e4eb312d4e85056575e3ebf944be139))
* bump hadolint/hadolint-action in the actions-all group ([fd48648](https://github.com/st0o0/mjolnir/commit/fd486487374a691a172bc651b76d05faf0513977))

## [0.1.5](https://github.com/st0o0/mjolnir/compare/v0.1.4...v0.1.5) (2026-12-19)


### Features

* extend docker preset for base image digest pinning + automerge ([41c9842](https://github.com/st0o0/mjolnir/commit/41c9842059a865c7c5e9fa6388144bee366c4363))
* migrate to modular build and docker workflows ([a5d2241](https://github.com/st0o0/mjolnir/commit/a5d22416c178a184ba260dcda18d892632ebf128))
* migrate to multi-stage Dockerfile ([3956fbc](https://github.com/st0o0/mjolnir/commit/3956fbc05f5e6f5e452ffaa6d2ea2d3c0d1d73c0))
* migrate to slog, custom registry, improve testability and conventions ([2bb56ea](https://github.com/st0o0/mjolnir/commit/2bb56eaed3fb30258d7ded59150204e088c2aee7))
* **security:** add source scan on PR/push, registry scan after release ([6e2659c](https://github.com/st0o0/mjolnir/commit/6e2659c243e794a0194d1b1d7294614aea92b027))


### Bug Fixes

* add id-token permission for cosign signing in dev builds ([11dafdf](https://github.com/st0o0/mjolnir/commit/11dafdfc1e28b15d303b33c2cd173234216d8cdc))
* grant contents:read and drop paths filter in dev-build docker job ([3654a3b](https://github.com/st0o0/mjolnir/commit/3654a3ba082fd953cc2f7dc73f920f7ddeb66b5a))
* grant pull-requests/issues write permission to labeler and label-sync callers ([b9560a9](https://github.com/st0o0/mjolnir/commit/b9560a9c4573fc00dcc21d608c54e8973f744f43))
* resolve data race in TestRunLoopGracefulShutdownOrder ([6b0cc14](https://github.com/st0o0/mjolnir/commit/6b0cc14ed619fd7035d073ce6544c19d3fc827b2))
* **security:** add packages:read permission for reusable workflow compatibility ([464cdae](https://github.com/st0o0/mjolnir/commit/464cdaefd81c44a01d2c038f8c64908a28f5aa85))
* **security:** add trivy.yaml with DS-0002 skip and wire trivy-config ([1a77068](https://github.com/st0o0/mjolnir/commit/1a770686a86d4662438d0134d9d9113360e19346))
* **security:** use .trivyignore for DS-0002 skip instead of trivy.yaml ([483277c](https://github.com/st0o0/mjolnir/commit/483277c279f23dcac09d12742aac58ec42b9cd3a))


### Documentation

* add README badges ([7731177](https://github.com/st0o0/mjolnir/commit/773117769ce46f00ed97b49f6b81eb9dd8883167))
* remove em dashes and simplify wording ([3224a59](https://github.com/st0o0/mjolnir/commit/3224a5957d137f8648d665d711691d5aaa64ed47))
* **security:** correct the reason for running as root in trivyignore ([94ab748](https://github.com/st0o0/mjolnir/commit/94ab7482644d6a69d9ebbcd2475b9e53521855ce))


### Refactoring

* **security:** remove unused trivy.yaml placeholder ([87ad0c9](https://github.com/st0o0/mjolnir/commit/87ad0c938349345b38edb6bd6e76701c1c42081a))
* **security:** simplify to fs scan on PR/push and local image scan on schedule ([ab9c736](https://github.com/st0o0/mjolnir/commit/ab9c736b1bf958081bb0461ed7a895c547dd4716))

## [0.1.4](https://github.com/st0o0/mjolnir/compare/v0.1.3...v0.1.4) (2026-09-12)


### Features

* decouple release-please from build workflow ([0538ba8](https://github.com/st0o0/mjolnir/commit/0538ba8ccf87f1569edc2143b120a0e0263b539c))


### Bug Fixes

* add apk upgrade to resolve OpenSSL CVEs in runtime image ([639ba85](https://github.com/st0o0/mjolnir/commit/639ba85a60ad51f35d83491a8d5793f604a7f3e9))


### Refactoring

* migrate to shared reusable workflows ([3b53083](https://github.com/st0o0/mjolnir/commit/3b53083150aacd2ca7832fab3089a559c256294b))
* rename CI jobs for cleaner GitHub check names ([9196adb](https://github.com/st0o0/mjolnir/commit/9196adb21c5ee28ea955cc51d94152cbb84b92b7))


### Dependencies

* bump golang from 1.26-alpine to 1.27-alpine ([4b32502](https://github.com/st0o0/mjolnir/commit/4b3250293e4eb312d4e85056575e3ebf944be139))
* bump hadolint/hadolint-action in the actions-all group ([fd48648](https://github.com/st0o0/mjolnir/commit/fd486487374a691a172bc651b76d05faf0513977))

## [0.1.3](https://github.com/st0o0/mjolnir/compare/v0.1.2...v0.1.3) (2026-08-18)


### Bug Fixes

* chown /run/nut/ to nut:nut after config generation ([14afb03](https://github.com/st0o0/mjolnir/commit/14afb032b32425fc5d556598131f04793f846764))
* use 0644 permissions for generated NUT config files ([32db7d5](https://github.com/st0o0/mjolnir/commit/32db7d563a134e89fe80a60d95342423416b1d6c))

## [0.1.2](https://github.com/st0o0/mjolnir/compare/v0.1.1...v0.1.2) (2026-08-18)


### Features

* export non-numeric NUT variables as Prometheus metrics and add /diagnostics endpoint ([2370cfb](https://github.com/st0o0/mjolnir/commit/2370cfb697bd45a5c30965d6b914811e5d694773))

## [0.1.1](https://github.com/st0o0/mjolnir/compare/v0.1.0...v0.1.1) (2026-08-17)


### Features

* support multiple NUT users via NUT_USER_&lt;n&gt;_* env vars ([2d55d18](https://github.com/st0o0/mjolnir/commit/2d55d187886806ed3e1b1583170a7db686776ea8))

## [0.1.0](https://github.com/st0o0/mjolnir/compare/v0.1.0...v0.1.0) (2026-08-17)


### Features

* add Go entrypoint with config parsing, NUT daemon management, health server and Prometheus metrics ([a03ce98](https://github.com/st0o0/mjolnir/commit/a03ce98af431b0eef89661ceaec9ecdbc8698c6a))
* dynamic prometheus metrics from all NUT variables with status flags and device info ([0175bc4](https://github.com/st0o0/mjolnir/commit/0175bc4e6a56a8b4f478d13cf8f55a28fe1168f4))
* replace shell entrypoint with Go binary in multi-stage Dockerfile ([0bb873e](https://github.com/st0o0/mjolnir/commit/0bb873e695eb90090a36a8da1b6beb515e4b3290))


### Bug Fixes

* ignore hadolint DL3064 false positive on NUT_USER and NUT_SECRET_NAME ([edbd277](https://github.com/st0o0/mjolnir/commit/edbd277dcf8d8e1ad0eaf1898a32125f12955f26))
* remove NUT_PASSWORD from ENV to satisfy hadolint DL3064 ([c9d1351](https://github.com/st0o0/mjolnir/commit/c9d135131e4ca493a368616d2d696e0f7aa77c84))
* resolve golangci-lint errcheck and staticcheck warnings ([fa2d078](https://github.com/st0o0/mjolnir/commit/fa2d07825862d5b039b1517a1cbad340bbc0bd43))
* update OpenSpec config to reflect Go tech stack ([c05f76b](https://github.com/st0o0/mjolnir/commit/c05f76bba52058ad64a4c0a2e916f9e513c5887f))


### Documentation

* rewrite README for a more natural tone ([56f3f72](https://github.com/st0o0/mjolnir/commit/56f3f7230e58af9f95c78f3acc55a8949aa99daf))
