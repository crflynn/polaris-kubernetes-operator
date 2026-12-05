# Changelog

## [0.4.0](https://github.com/crflynn/polaris-kubernetes-operator/compare/v0.3.0...v0.4.0) (2026-12-05)


### Features

* **observability:** add local LGTM stack ([#48](https://github.com/crflynn/polaris-kubernetes-operator/issues/48)) ([66f141e](https://github.com/crflynn/polaris-kubernetes-operator/commit/66f141e1c1bec7a381eceea893b6d6d4fa9708ef))
* **observability:** add OTLP tracing and Grafana dashboard ([#45](https://github.com/crflynn/polaris-kubernetes-operator/issues/45)) ([e64fecb](https://github.com/crflynn/polaris-kubernetes-operator/commit/e64fecbb4059bfe39b0d78df1602604c107ac814))
* **operator:** scope leader election to Helm releases ([#44](https://github.com/crflynn/polaris-kubernetes-operator/issues/44)) ([be68f23](https://github.com/crflynn/polaris-kubernetes-operator/commit/be68f23445c59f424306c1db4045afc07a34ca53))

## [0.3.0](https://github.com/crflynn/polaris-kubernetes-operator/compare/v0.2.0...v0.3.0) (2026-12-01)


### Features

* **catalog:** expand storage and federation settings ([#33](https://github.com/crflynn/polaris-kubernetes-operator/issues/33)) ([81c2d08](https://github.com/crflynn/polaris-kubernetes-operator/commit/81c2d0853741202296eedfb980a10e93b70f8be9))
* **catalog:** support orphan deletion policy ([#37](https://github.com/crflynn/polaris-kubernetes-operator/issues/37)) ([8abff55](https://github.com/crflynn/polaris-kubernetes-operator/commit/8abff5501b8d8d3a02b8873fe0e2bb4f6639b74e))
* **upgrade:** automate CRD and operator upgrades ([#36](https://github.com/crflynn/polaris-kubernetes-operator/issues/36)) ([82b5ff5](https://github.com/crflynn/polaris-kubernetes-operator/commit/82b5ff53bb77bd4b9bb5fb97e2fc2955851d2f46))


### Bug Fixes

* **ci:** allow safe pull_request_target checkout ([#41](https://github.com/crflynn/polaris-kubernetes-operator/issues/41)) ([4f0ee1b](https://github.com/crflynn/polaris-kubernetes-operator/commit/4f0ee1b2678c676290f9cc0c4ec189364878e8c4))
* **ci:** check out PR settings under .pr ([#43](https://github.com/crflynn/polaris-kubernetes-operator/issues/43)) ([71f00ac](https://github.com/crflynn/polaris-kubernetes-operator/commit/71f00ac61cfa7aa38c20a72085a8c9e8d27bc8a4))

## [0.2.0](https://github.com/crflynn/polaris-kubernetes-operator/compare/v0.1.2...v0.2.0) (2026-11-30)


### Features

* **acceptance:** add a local Polaris acceptance environment ([#9](https://github.com/crflynn/polaris-kubernetes-operator/issues/9)) ([53db6cf](https://github.com/crflynn/polaris-kubernetes-operator/commit/53db6cf72f973dd751724c3000d2634fa16d049e))
* **labels:** manage repository labels and label pull requests ([#19](https://github.com/crflynn/polaris-kubernetes-operator/issues/19)) ([348ff6c](https://github.com/crflynn/polaris-kubernetes-operator/commit/348ff6c889bac3ce6f5496c0ce02a9e5f71b4d29))


### Bug Fixes

* **security:** constrain Polaris credential egress and namespace access ([#7](https://github.com/crflynn/polaris-kubernetes-operator/issues/7)) ([c9ffaca](https://github.com/crflynn/polaris-kubernetes-operator/commit/c9ffaca613296cc0136c6552e54bd47b9653c560))

## [0.1.2](https://github.com/crflynn/polaris-kubernetes-operator/compare/v0.1.1...v0.1.2) (2026-11-12)


### Bug Fixes

* **release:** use GHCR cache for dual-arch image builds ([#2](https://github.com/crflynn/polaris-kubernetes-operator/issues/2)) ([a894d48](https://github.com/crflynn/polaris-kubernetes-operator/commit/a894d48c820758de1c5eee723c91393f29380f52))

## [0.1.1](https://github.com/crflynn/polaris-kubernetes-operator/compare/v0.1.0...v0.1.1) (2026-11-12)


### Bug Fixes

* **lint:** resolve CI lint failures ([2c62332](https://github.com/crflynn/polaris-kubernetes-operator/commit/2c62332574b6c3bfea035275dab2a1304d186065))
