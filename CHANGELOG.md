# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [3.0.1](https://github.com/jobrunner/ortus/compare/v3.0.0...v3.0.1) (2027-01-02)


### Bug Fixes

* **raster:** fail fast when the extraction cache is unreadable ([1c2a605](https://github.com/jobrunner/ortus/commit/1c2a605395d25314ed40f0f29d449deb31d3b0fd))
* **raster:** fail fast when the extraction cache is unreadable ([ea1f2be](https://github.com/jobrunner/ortus/commit/ea1f2beec49a4011ce04acbda42408875f0f6481))
* **raster:** keep the cache permission error after a failed rename ([cc794db](https://github.com/jobrunner/ortus/commit/cc794dbd32786e5a7be1e24a468e0f672d259ca2))

## [3.0.0](https://github.com/jobrunner/ortus/compare/v2.3.1...v3.0.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* **docker:** the container now runs as uid/gid 10100:10100. Before starting 3.0.0 on existing volumes, change their owner once, e.g. `chown -R 10100:10100 <rastercache> <packages>`; otherwise the 0700 raster cache is unreadable and all raster sources fail to load.

### Bug Fixes

* **docker:** run as fixed uid/gid 10100 instead of the next free system id ([c19006f](https://github.com/jobrunner/ortus/commit/c19006fd1a21205c68f58d99bcee58cb3f63e12e))

## [2.3.1](https://github.com/jobrunner/ortus/compare/v2.3.0...v2.3.1) (2026-12-31)


### Bug Fixes

* **deps:** bump jobrunner/spatialite-base-image to 3.0.52 ([1edc8f6](https://github.com/jobrunner/ortus/commit/1edc8f65d89564e192a2d0cb8440f74f949ddb82))
* **deps:** bump jobrunner/spatialite-base-image to 3.0.52 ([b66170d](https://github.com/jobrunner/ortus/commit/b66170d7c8c012c4961aa06aeedae6156ff4e33f))

## [2.3.0](https://github.com/jobrunner/ortus/compare/v2.2.1...v2.3.0) (2026-12-31)


### Features

* **raster:** read COGs with jobrunner/geotiff instead of the gocog fork ([b657a97](https://github.com/jobrunner/ortus/commit/b657a97c112d4cbbaa5c0e7d16f5f081201b66b6))
* **raster:** read COGs with jobrunner/geotiff instead of the gocog fork ([d12f0c7](https://github.com/jobrunner/ortus/commit/d12f0c7941f41799538da1a041c247d3f08f8fa3))


### Bug Fixes

* **deps:** apply govulncheck fixes ([acd0dc8](https://github.com/jobrunner/ortus/commit/acd0dc887128b591028ebe9a830e73826818e158))
* **deps:** apply govulncheck fixes ([b9c0d43](https://github.com/jobrunner/ortus/commit/b9c0d4307de46b044ecefe26d1492858025d0f76))
* **deps:** bump jobrunner/spatialite-base-image ([83cbbd2](https://github.com/jobrunner/ortus/commit/83cbbd2c02a46b80ee495185347959bb1dfb65a4))
* **deps:** bump jobrunner/spatialite-base-image ([9f507d6](https://github.com/jobrunner/ortus/commit/9f507d6559481d2bc8cb92da4e9de06b3494d054))
* **deps:** bump jobrunner/spatialite-base-image ([2a44556](https://github.com/jobrunner/ortus/commit/2a445566d118297252d30971822da083db528120))
* **deps:** bump jobrunner/spatialite-base-image ([2dc1c7d](https://github.com/jobrunner/ortus/commit/2dc1c7de9b44a0af5617515aa4f12e4463e80d2f))
* **deps:** bump jobrunner/spatialite-base-image ([b252b52](https://github.com/jobrunner/ortus/commit/b252b5243cac965364b303d1cc578a2702abdf01))
* **deps:** bump jobrunner/spatialite-base-image ([7e7fb29](https://github.com/jobrunner/ortus/commit/7e7fb29a1c6ae9b7134382d4a9b183bfe8d68c02))
* **deps:** bump jobrunner/spatialite-base-image ([fc47cc4](https://github.com/jobrunner/ortus/commit/fc47cc4ef675c427d10c5828676fb3a3b0b5fcb8))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.16 to ubuntu-3.0.17 in the spatialite-base-image group ([8e3745a](https://github.com/jobrunner/ortus/commit/8e3745a2356cb2100d5cace1d655b5b7acc65007))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.17 to ubuntu-3.0.18 in the spatialite-base-image group ([77fcd90](https://github.com/jobrunner/ortus/commit/77fcd90ba0a147a625412536093df5208e5aa840))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.18 to ubuntu-3.0.19 in the spatialite-base-image group ([67b49e7](https://github.com/jobrunner/ortus/commit/67b49e73299be55807502126ce0e3ec45008fc8d))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.19 to ubuntu-3.0.20 in the spatialite-base-image group ([901e26c](https://github.com/jobrunner/ortus/commit/901e26cd1b3aad645e715106eed11ed4834af71b))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.20 to ubuntu-3.0.21 in the spatialite-base-image group ([3d40e6b](https://github.com/jobrunner/ortus/commit/3d40e6ba7c19c89777f9ebcd00ce91818150d2f9))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.21 to ubuntu-3.0.23 in the spatialite-base-image group ([acb4de1](https://github.com/jobrunner/ortus/commit/acb4de10f6a69a553d996d4754549a5776b72295))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.23 to ubuntu-3.0.29 in the spatialite-base-image group across 1 directory ([fb30dd3](https://github.com/jobrunner/ortus/commit/fb30dd313abbaeed0ddd278e0b4e6e9b88fecad4))
* **deps:** bump the aws-sdk group across 1 directory with 4 updates ([5289b06](https://github.com/jobrunner/ortus/commit/5289b06f30eaf1e061acc8b231e77ad767c38110))
* **deps:** bump the aws-sdk group across 1 directory with 4 updates ([c9e0e03](https://github.com/jobrunner/ortus/commit/c9e0e033f92738b6b4050fcf0a49ddd7afc0985b))
* **deps:** bump the aws-sdk group with 3 updates ([ad0c835](https://github.com/jobrunner/ortus/commit/ad0c83540640d8d93c65fd0206e54ccfc73c2d71))
* **deps:** bump the aws-sdk group with 3 updates ([e1a3fdc](https://github.com/jobrunner/ortus/commit/e1a3fdcf0e65d1ac8d2526ae4c8f6b8c0bbdfbfb))
* **deps:** bump the aws-sdk group with 4 updates ([d90d45a](https://github.com/jobrunner/ortus/commit/d90d45a44fe01eb41c64d36e735ae1f4c72d9197))
* **deps:** bump the aws-sdk group with 4 updates ([499aa84](https://github.com/jobrunner/ortus/commit/499aa845f4c0fa866c6fc65ebcefce8b08cadad0))
* **deps:** bump the azure-sdk group across 1 directory with 2 updates ([016953f](https://github.com/jobrunner/ortus/commit/016953f04ee9081d61f4157a1a43174b733bacd5))
* **deps:** bump the azure-sdk group across 1 directory with 2 updates ([a934851](https://github.com/jobrunner/ortus/commit/a9348519879bde4332c64659efcfd57f5237e234))
* **deps:** bump the github-actions group across 1 directory with 7 updates ([593ce97](https://github.com/jobrunner/ortus/commit/593ce972f3f3e8c4b669c24f4eaef1d14ded49d5))
* **deps:** bump the github-actions group across 1 directory with 7 updates ([a56caf0](https://github.com/jobrunner/ortus/commit/a56caf0ff434865d5c8d74531989519a12164931))
* **deps:** bump the github-actions group with 2 updates ([f2e060d](https://github.com/jobrunner/ortus/commit/f2e060dea7415d1927595d260f60a562364f497e))
* **deps:** bump the github-actions group with 2 updates ([93f0b4a](https://github.com/jobrunner/ortus/commit/93f0b4a6a1ca7c0d8ebce2ec8b9c086dc9d77b28))
* **deps:** bump the github-actions group with 5 updates ([e587ce4](https://github.com/jobrunner/ortus/commit/e587ce48bef8b19513b344f23270cb7268c0031d))
* **deps:** bump the github-actions group with 5 updates ([a885f8a](https://github.com/jobrunner/ortus/commit/a885f8aaaea42a35eb1381810bde8abbcd2c1bd4))
* **deps:** bump the go-minor-patch group across 1 directory with 3 updates ([31ca57a](https://github.com/jobrunner/ortus/commit/31ca57afbc3af6f1eb1ff6cdc872bfe3bd656ed7))
* **deps:** bump the go-minor-patch group across 1 directory with 3 updates ([f0bcd62](https://github.com/jobrunner/ortus/commit/f0bcd62c4432e67542f6f0fb483f448809682b1e))
* **deps:** bump the go-minor-patch group across 1 directory with 6 updates ([f46c1d0](https://github.com/jobrunner/ortus/commit/f46c1d0d3e1c06244dd1a1d8bfa16a95208173b7))
* **deps:** bump the go-minor-patch group across 1 directory with 6 updates ([7fe2045](https://github.com/jobrunner/ortus/commit/7fe2045313d4872344a62aaf459f4b16033dbed7))
* **deps:** bump the opentelemetry group across 1 directory with 13 updates ([6b1042f](https://github.com/jobrunner/ortus/commit/6b1042f7d9f77d9ca423e4d1091aac7f2011e8cd))
* **deps:** bump the opentelemetry group across 1 directory with 13 updates ([3df1cbc](https://github.com/jobrunner/ortus/commit/3df1cbcf50949903dc68b724e8e4e9cc8e5ade97))
* **gocog:** honor PixelIsPoint raster registration ([e51477d](https://github.com/jobrunner/ortus/commit/e51477d634ae6e9f334d6d9af803256157aee5e6))
* **gocog:** honor PixelIsPoint raster registration ([50abc91](https://github.com/jobrunner/ortus/commit/50abc91839a5cd3f30e8c76afb807ca2a308fa34))
* **raster:** read the half-pixel tile rim from the neighboring tile ([7413782](https://github.com/jobrunner/ortus/commit/741378210316cc728cb267fac1ccb07255d656f8))
* **raster:** reject 64-bit integer bands for categorical layers ([d1df7c6](https://github.com/jobrunner/ortus/commit/d1df7c67018a4fa91b27c0b98d22359df613dae0))
* **raster:** route +180° longitude to the W180 tile ([2481c88](https://github.com/jobrunner/ortus/commit/2481c88071b3da13ea5f8cebe5778d31177f7837))
* **raster:** route whole-degree latitudes to the tile below ([0a24af8](https://github.com/jobrunner/ortus/commit/0a24af863e6b372a17d76005bb11800f90135886))
* **raster:** route whole-degree latitudes to the tile below ([780cdc6](https://github.com/jobrunner/ortus/commit/780cdc6f3e5b4730bb7c7e0c810b02ce43c4def0))
* **raster:** try every neighbor tile and wrap at the antimeridian ([1662332](https://github.com/jobrunner/ortus/commit/1662332a2f26d0fa82d41e73260319ed744fcf6c))

## [2.2.1](https://github.com/jobrunner/ortus/compare/v2.2.0...v2.2.1) (2026-11-17)


### Bug Fixes

* **deps:** bump jobrunner/spatialite-base-image ([dfb5f0a](https://github.com/jobrunner/ortus/commit/dfb5f0a45786b355de11d827315930188bc07226))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.15 to ubuntu-3.0.16 in the spatialite-base-image group ([246d778](https://github.com/jobrunner/ortus/commit/246d778916dfade62619deb473815689e2bcbf0a))

## [2.2.0](https://github.com/jobrunner/ortus/compare/v2.1.3...v2.2.0) (2026-11-16)


### Features

* **api:** serve a feature's full outline as GeoJSON for map clients ([24cf573](https://github.com/jobrunner/ortus/commit/24cf57334d60422a2463a0f69a61cb847f4d0e4d))


### Bug Fixes

* **api:** assemble tiled features by orig_id only, never by matching attributes ([4322444](https://github.com/jobrunner/ortus/commit/4322444a810465ea1320b5287d8d50bc8048a52e))
* **api:** expect generated columns in the feature outline row ([752a63f](https://github.com/jobrunner/ortus/commit/752a63f8141ed180edd3bdf8275196a88f5bca64))
* **api:** match fragments case-sensitively and accept any integer feature id ([9140a7b](https://github.com/jobrunner/ortus/commit/9140a7b02b44c7997cc442b6c39a8c91d53c5122))
* **mcp:** name the query_point fields get_feature_geometry is fed from ([d9c182b](https://github.com/jobrunner/ortus/commit/d9c182b7edf09d91b35c35138c66466aebae3ed2))

## [2.1.3](https://github.com/jobrunner/ortus/compare/v2.1.2...v2.1.3) (2026-11-14)


### Bug Fixes

* **deps:** bump github.com/aws/smithy-go/tracing/smithyoteltracing ([4b8b5b3](https://github.com/jobrunner/ortus/commit/4b8b5b360276e2a68b31af68469c1e14a48c1dde))
* **deps:** bump github.com/aws/smithy-go/tracing/smithyoteltracing from 1.0.36 to 1.0.37 in the go-minor-patch group ([d33c0e5](https://github.com/jobrunner/ortus/commit/d33c0e514c1b7165f66e2990de5b14f981707840))
* **deps:** bump the aws-sdk group across 1 directory with 4 updates ([8c0fc89](https://github.com/jobrunner/ortus/commit/8c0fc89e488ab96407800ed352b56bfb924c369f))
* **deps:** bump the aws-sdk group across 1 directory with 4 updates ([6969708](https://github.com/jobrunner/ortus/commit/6969708f6e3c1af811c8c04ba48983c27f379bbd))
* **deps:** bump the github-actions group with 3 updates ([5accce6](https://github.com/jobrunner/ortus/commit/5accce6665ae95f93da99026c730ef4278f121c0))
* **deps:** bump the github-actions group with 3 updates ([7aea034](https://github.com/jobrunner/ortus/commit/7aea0341fb496b2b0b9a77e443c02e9dc2dc5066))

## [2.1.2](https://github.com/jobrunner/ortus/compare/v2.1.1...v2.1.2) (2026-11-13)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.11 ([3edbe43](https://github.com/jobrunner/ortus/commit/3edbe43ef40a28466e39745a906c451c8e364299))
* **deps:** bump Go toolchain to 1.26.11 and spatialite-base-image to 3.0.15 ([d188121](https://github.com/jobrunner/ortus/commit/d188121e852f4980029915285e9634d2133bc2ae))
* **deps:** bump jobrunner/spatialite-base-image ([0999e42](https://github.com/jobrunner/ortus/commit/0999e42200376d7c711cb6b7ea7a33be596e6080))
* **deps:** bump spatialite-base-image to 3.0.15 ([dc6bcca](https://github.com/jobrunner/ortus/commit/dc6bcca77f853ee21af56bfebedf59f0021a6b07))

## [2.1.1](https://github.com/jobrunner/ortus/compare/v2.1.0...v2.1.1) (2026-11-10)


### Bug Fixes

* **deps:** bump spatialite-base-image to 3.0.13 ([de2e3cb](https://github.com/jobrunner/ortus/commit/de2e3cbc0229fe930611d2080886d7232bf5b397))
* **deps:** bump spatialite-base-image to 3.0.13 ([57f7a91](https://github.com/jobrunner/ortus/commit/57f7a916f156196030f4ecb59bb9353e2a24409c))

## [2.1.0](https://github.com/jobrunner/ortus/compare/v2.0.2...v2.1.0) (2026-11-10)


### Features

* **health:** report the coordinate transformer's self-test ([c0d67d8](https://github.com/jobrunner/ortus/commit/c0d67d812c44171671b7013278f7164631f7f8d7))


### Bug Fixes

* **ci:** fail the smoke test when no source answers at all ([3d65165](https://github.com/jobrunner/ortus/commit/3d65165a8363595c8d861cc6fcd174507e162a96))
* **deps:** bump brotli and klauspost/compress for GO-2026-6888 / GO-2026-6865 ([49f85fc](https://github.com/jobrunner/ortus/commit/49f85fc773b926dac63db8afdfe678927f5e14ad))
* **deps:** bump brotli and klauspost/compress for GO-2026-6888 and GO-2026-6865 ([5db2588](https://github.com/jobrunner/ortus/commit/5db258880f96932723d4ba1533c6398785817ba1))
* **deps:** bump jobrunner/spatialite-base-image ([764bce8](https://github.com/jobrunner/ortus/commit/764bce8d24c2d3ba629d0bc2d06394aafeecbce1))
* **deps:** bump jobrunner/spatialite-base-image from ubuntu-3.0.4 to ubuntu-3.0.8 in the spatialite-base-image group ([8d2482d](https://github.com/jobrunner/ortus/commit/8d2482d86dc8b3b7c9860e2f30196e9230d2e7db))
* **gazetteer:** open the gazetteer GeoPackage read-only, check the rank index instead of creating it ([211315f](https://github.com/jobrunner/ortus/commit/211315f6ca2339c56cc121735fb351cc1d489323))
* **gazetteer:** open the gazetteer GeoPackage read-only, check the rank index instead of creating it ([0b1ae15](https://github.com/jobrunner/ortus/commit/0b1ae15bcd0c738e0fa3aaae0ce85ad76a76e526))
* **geopackage:** initialize every transformer connection, not just the first ([3bddc9c](https://github.com/jobrunner/ortus/commit/3bddc9c8d633d36c4121bb205c7d56977902f2b5))
* **health:** never report ready while the transformer probe failed ([9d42e7a](https://github.com/jobrunner/ortus/commit/9d42e7acd78dea3d991be4270f88d5252a3af917))
* **query:** fail with 500 on transform errors instead of answering incomplete ([10c6a2d](https://github.com/jobrunner/ortus/commit/10c6a2ddf4dd76e92d89fe754cacc20c0aeaeccf))
* **query:** reject unknown SRIDs as invalid input instead of 500 ([184faad](https://github.com/jobrunner/ortus/commit/184faad8c784e1664b2c201d3d41f4d65eb0ca3e))
* **query:** treat srid=0 as WGS84 in transforms; match expected smoke sources literally ([778381b](https://github.com/jobrunner/ortus/commit/778381bf9e7d4c6f86a7a247ce4b21139f304042))
* transformer loses SpatiaLite metadata under load — srid≠4326/mgrs answered incomplete ([fa7e5e2](https://github.com/jobrunner/ortus/commit/fa7e5e2daccc1e65c912df235801ee923007a87c))

## [2.0.2](https://github.com/jobrunner/ortus/compare/v2.0.1...v2.0.2) (2026-10-29)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.10 and x/net to v0.60.0 ([e091b48](https://github.com/jobrunner/ortus/commit/e091b482572ff0bf919dfdf28236427105092733))
* **deps:** bump x/net to v0.62.0 and fasthttp to v1.70.0 ([684fb57](https://github.com/jobrunner/ortus/commit/684fb5728a190b16bdd2f1e9a66f85569e1c2651))
* **docker:** bump spatialite base image to 3.0.2 ([0d09f02](https://github.com/jobrunner/ortus/commit/0d09f02a77b034327c10e08d79b45f6bfb85a710))
* **release:** stop publishing release binaries that cannot start ([5ef4425](https://github.com/jobrunner/ortus/commit/5ef4425fd25d37c2475bfce2fd9d216855055353))
* **storage:** trace S3 calls via the SDK's native OTel support ([177f55b](https://github.com/jobrunner/ortus/commit/177f55be7f162b2b94fcd9240b283890be508ac1))

## [2.0.1](https://github.com/jobrunner/ortus/compare/v2.0.0...v2.0.1) (2026-09-14)


### Bug Fixes

* **cors:** warn about an allow-list scheme no browser sends ([32ceebf](https://github.com/jobrunner/ortus/commit/32ceebf4f170128767d7247b2536ef6d3bf06cbe))
* **cors:** warn about an allow-list scheme no browser sends ([c6087cc](https://github.com/jobrunner/ortus/commit/c6087cce01870a036a49b4f7d3e52b84abe718ba))

## [2.0.0](https://github.com/jobrunner/ortus/compare/v1.10.1...v2.0.0) (2026-09-13)


### ⚠ BREAKING CHANGES

* **cors:** a wildcard CORS origin must now carry a scheme. Rewrite "*.example.com" as "https://*.example.com" in --cors, ORTUS_SERVER_CORS_ALLOWED_ORIGINS or server.cors.allowed_origins; ortus refuses to start otherwise.

#### Migrating CORS origins

A wildcard now covers the leading host label only — scheme and port must match
exactly, so `https://*.example.com` admits neither `http://sub.example.com`
(plaintext) nor `https://sub.example.com:8443` (another service on the same
host). Rewrite every wildcard entry with its scheme.

Exact origins keep working, with three exceptions. These were accepted before
but could never match a browser `Origin` header, so they were silently dead
rules; ortus now rejects them at startup and names the fix:

| Entry | Before | Now |
|---|---|---|
| `example.com` (no scheme) | accepted, never matched | startup error showing `https://example.com` |
| `https://example.com:65536`, `:not-a-port` | accepted, never matched | startup error |
| `null` | allowed via exact comparison | rejected |

`Origin: null` is what browsers send for opaque origins (sandboxed iframes,
`file://` documents). Allow-listing it would admit any sandboxed document
anywhere and cannot be narrowed to one site, so it stays refused — grant the
real origin instead.

### Bug Fixes

* **cors:** refuse the opaque "null" origin with its own reason ([e1d7e80](https://github.com/jobrunner/ortus/commit/e1d7e804907b4c63b74aaf0be99da4fc11637dc5))
* **cors:** reject empty-base wildcards, fix the shipped example ([636df75](https://github.com/jobrunner/ortus/commit/636df751f2674ab80424a602526698bf7aaeaa8b))
* **cors:** reject origins with an unusable port ([c5ecc79](https://github.com/jobrunner/ortus/commit/c5ecc799fbe7befd425ba670c2a61630b5273d41))
* **cors:** reject trailing text after an IPv6 literal ([154f1d8](https://github.com/jobrunner/ortus/commit/154f1d8596337018265b6b79031b332364cd52dd))
* **cors:** scope wildcard origins to scheme and port ([5ca99ac](https://github.com/jobrunner/ortus/commit/5ca99ac699bdc1109be5a459b02adea706b24952))
* **deps:** bump grpc to 1.83.2 for CVE-2026-84445 ([42e95b2](https://github.com/jobrunner/ortus/commit/42e95b255d7d9d2e7eeb7aa7e803a7b36a886687))
* **http:** answer CORS preflights by wrapping the router ([1384fa9](https://github.com/jobrunner/ortus/commit/1384fa9c2011e70dff54675028e9d24138074f7b))

## [1.10.1](https://github.com/jobrunner/ortus/compare/v1.10.0...v1.10.1) (2026-09-06)


### Bug Fixes

* **docker:** bump spatialite-base-image to 3.0.1 ([3b2dd7d](https://github.com/jobrunner/ortus/commit/3b2dd7dce80078da528bbd151f78ae587df95b03))
* **docker:** spatialite-base-image 3.0.1 + native arm64 image builds ([6c1ff54](https://github.com/jobrunner/ortus/commit/6c1ff54a19c201d99849bc6bbb2168b437a64ba6))

## [1.10.0](https://github.com/jobrunner/ortus/compare/v1.9.3...v1.10.0) (2026-09-06)


### Features

* **frontend:** determinate batch progress over the incremental NDJSON stream ([5d3c0b6](https://github.com/jobrunner/ortus/commit/5d3c0b663c409dc847bcc449caedc6d060960e3d))
* **frontend:** human-readable durations, keep the sync envelope in JSON export ([730baf8](https://github.com/jobrunner/ortus/commit/730baf85a1c51a8ce011dd13942fff79ac671c47))
* **http:** stream batch NDJSON incrementally, chunk by chunk ([3801ed8](https://github.com/jobrunner/ortus/commit/3801ed87a4d3acc20704a689ffa7a285e86b245b))


### Bug Fixes

* **frontend:** name the progress bar, tolerate a truncated trailing stream line ([18896b4](https://github.com/jobrunner/ortus/commit/18896b4f28cc510aaa5407110f76d432b17cba12))
* **http:** keep fallback echo ids request-relative across NDJSON chunks ([7daf538](https://github.com/jobrunner/ortus/commit/7daf5387628f7b7fa0d2fd1ad6a26a0847f54cde))

## [1.9.3](https://github.com/jobrunner/ortus/compare/v1.9.2...v1.9.3) (2026-09-05)


### Bug Fixes

* **http:** deliver long batch responses instead of cutting them at write_timeout ([fc25219](https://github.com/jobrunner/ortus/commit/fc25219204039f3e51c5fb4c1d68c32e5168eef9))
* **http:** log a failed write-deadline lift, keep fast batch errors protected ([1d0fa49](https://github.com/jobrunner/ortus/commit/1d0fa492ed0b53b4cb52be551eff92f53e591a32))

## [1.9.2](https://github.com/jobrunner/ortus/compare/v1.9.1...v1.9.2) (2026-09-05)


### Bug Fixes

* **gazetteer:** make wide-radius candidate gathering batch-viable ([febbf04](https://github.com/jobrunner/ortus/commit/febbf04499a66c51d53d62fef0f339ec03e5d5bf))

## [1.9.1](https://github.com/jobrunner/ortus/compare/v1.9.0...v1.9.1) (2026-09-05)


### Bug Fixes

* **docker:** move to slim spatialite-base-image 2.0.0, drop interim hardening ([d13b595](https://github.com/jobrunner/ortus/commit/d13b5953e9a0449ea9d3419ec9fe42a96163cec3))
* **geopackage:** stop the batch PiP query from scanning the whole R-tree ([0593f25](https://github.com/jobrunner/ortus/commit/0593f25ad23781f0696f86a1d5931ce75a7dfdb4))

## [1.9.0](https://github.com/jobrunner/ortus/compare/v1.8.1...v1.9.0) (2026-09-05)


### Features

* **frontend:** add batch tab with CSV import/export and query option switches ([ff25f4b](https://github.com/jobrunner/ortus/commit/ff25f4b3af82b129833f59fff732b78a5b5cba5a))
* **http:** add independent with-sources switch to /query and /query/batch ([c2fb732](https://github.com/jobrunner/ortus/commit/c2fb7323e15ab8d203243a414be96f7acc827416))


### Bug Fixes

* **deps:** bump golang.org/x/image to v0.45.0, x/crypto to v0.56.0 ([e7c318f](https://github.com/jobrunner/ortus/commit/e7c318fee051192c030ac3167789f85778327b61))
* **docker:** bump spatialite-base-image to 1.6.2 (hardened rebuild) ([fba3543](https://github.com/jobrunner/ortus/commit/fba3543a33aeb3dcf37c24c2f18aa3abf7ad9784))
* **docker:** clean apt cache in the ubuntu runtime upgrade layer ([7a52545](https://github.com/jobrunner/ortus/commit/7a525451e5b85d2ab87eae4292f595321b0eb0b5))
* **docker:** drop GDAL/Python stack from runtime image, pull security patches ([896a586](https://github.com/jobrunner/ortus/commit/896a5864c5adeda80a27a7fb00a4f57619e2694c))
* **scripts:** count only tracked files in debt-guard ([5a96363](https://github.com/jobrunner/ortus/commit/5a96363ea4d1bd41e2722fabb90d3f90587d1ff8))
* **scripts:** fail fast when debt-guard runs outside a git worktree ([a6538de](https://github.com/jobrunner/ortus/commit/a6538de1e7f9e1d6094507cf1326554907f62315))

## [1.8.1](https://github.com/jobrunner/ortus/compare/v1.8.0...v1.8.1) (2026-09-05)


### Miscellaneous Chores

* **deps:** bump the aws-sdk group (4 updates) ([#203](https://github.com/jobrunner/ortus/pull/203))
* **deps:** bump the azure-sdk group ([#204](https://github.com/jobrunner/ortus/pull/204))
* **deps:** bump the github-actions group: codeql-action 4.37.9, hadolint-action 3.5.0, setup-java v6 ([#202](https://github.com/jobrunner/ortus/pull/202))

## [1.8.0](https://github.com/jobrunner/ortus/compare/v1.7.1...v1.8.0) (2026-08-25)


### Features

* **query:** accept MGRS coordinates alongside lon/lat and x/y ([1a0b3ba](https://github.com/jobrunner/ortus/commit/1a0b3ba5c85435e92716de06dc47a83ebb1848f7))


### Bug Fixes

* **http:** mention MGRS in the missing-coordinates error messages ([2b4b1ca](https://github.com/jobrunner/ortus/commit/2b4b1ca68d8cbcb9c185e37f75edc8c3fb1ba9bc))

## [1.7.1](https://github.com/jobrunner/ortus/compare/v1.7.0...v1.7.1) (2026-08-25)


### Bug Fixes

* **app:** report init failures instead of segfaulting on startup ([8fe9a8c](https://github.com/jobrunner/ortus/commit/8fe9a8ca556b93263edbc1450de7ab9e4407d89a))
* **gazetteer:** apply the Copilot review on the lazy admission ([7802f3b](https://github.com/jobrunner/ortus/commit/7802f3bb55a6e2d0f2519496a8c5ef834ca87f2e))


### Performance Improvements

* **gazetteer:** apply the same lazy admission to the "in {X}" decision ([89a1ba4](https://github.com/jobrunner/ortus/commit/89a1ba4ed1782b90ddbec285f9f8afa00b44748d))
* **gazetteer:** rank candidates before resolving lineages, not after ([047eed8](https://github.com/jobrunner/ortus/commit/047eed820e8bdfe61d1a2428befec1e262779f00))

## [1.7.0](https://github.com/jobrunner/ortus/compare/v1.6.0...v1.7.0) (2026-08-24)


### Features

* **mcp:** add span_summary so an agent can aggregate spans itself ([2ed85fa](https://github.com/jobrunner/ortus/commit/2ed85fa206df388f48312a71f723d832e09426bc))
* **perf:** add a hard performance gate on span budgets ([5d440ca](https://github.com/jobrunner/ortus/commit/5d440ca8281480d8cc5b76e5f0c6f8dabcb4999b))
* **telemetry:** instrument the gazetteer path and gate trace coverage ([ab592c2](https://github.com/jobrunner/ortus/commit/ab592c22cfcfb08d3cd942d642bc33f243da52db))


### Bug Fixes

* **gocog:** retry the other LZW bit order on a short decode, not only on an error ([5dfee81](https://github.com/jobrunner/ortus/commit/5dfee8112f8edab145975684600a0d72c0446bb1))


### Performance Improvements

* **gazetteer:** batch the boundary-tier lineage lookup and bound the SQLite pool ([b1c8c67](https://github.com/jobrunner/ortus/commit/b1c8c67197031716474bbe0cc2b43ba55c641501))
* **gazetteer:** share the admin point-in-polygon within a request ([2a17564](https://github.com/jobrunner/ortus/commit/2a175640a2a662039673cbb2715af0a083e4ce11))
* **gazetteer:** stop serializing polygons, evaluate distance once, shrink the chain query ([b3daf64](https://github.com/jobrunner/ortus/commit/b3daf64b602a3049f220fe39b92689ee0e66ba85))

## [1.6.0](https://github.com/jobrunner/ortus/compare/v1.5.0...v1.6.0) (2026-08-23)


### Features

* **mcp:** report availability, closing the gap this branch opened ([957ba64](https://github.com/jobrunner/ortus/commit/957ba6489d9a64b173e2b6262abefea77ab6c86c))


### Bug Fixes

* **elevation:** stop reporting uncovered ground as sea level ([e5b8f73](https://github.com/jobrunner/ortus/commit/e5b8f73837aa2916f8028c37e2dae5fc438f0e00))
* **gazetteer:** correct the MCP contract and make the null shape enforceable ([fe52fc1](https://github.com/jobrunner/ortus/commit/fe52fc17ea187467b54b2c2cfed2a65f13092a26))
* **gocog:** floor pixel coordinates so out-of-footprint points are rejected ([813ac5d](https://github.com/jobrunner/ortus/commit/813ac5dd020f1191dbb3c7793944f566bc3f0f01))

## [1.5.0](https://github.com/jobrunner/ortus/compare/v1.4.1...v1.5.0) (2026-08-23)


### Features

* **gazetteer:** verify the package contract, report availability and identity ([245fa8d](https://github.com/jobrunner/ortus/commit/245fa8d45b6a48f78e01ff026e10414fb342f9dd))


### Bug Fixes

* **gazetteer:** catch a stale geometry registration and the hardcoded fid ([dea4c82](https://github.com/jobrunner/ortus/commit/dea4c82f6ad0128a37078c4a5836fb5cf890eec3))
* **gazetteer:** require a real feature layer, close on failure, merge shared roles ([06a0e37](https://github.com/jobrunner/ortus/commit/06a0e37f961a47f696ebaf802725a49b2b113128))

## [1.4.1](https://github.com/jobrunner/ortus/compare/v1.4.0...v1.4.1) (2026-08-22)


### Bug Fixes

* **mcp:** serve streamable HTTP statelessly to stop session leak ([4c2f9e6](https://github.com/jobrunner/ortus/commit/4c2f9e6376f384142bd18bc00bbdacfbff979bb6), [#180](https://github.com/jobrunner/ortus/pull/180))

## [1.4.0](https://github.com/jobrunner/ortus/compare/v1.3.0...v1.4.0) (2026-08-15)


### Features

* **gazetteer:** per-section timings in enrichment response ([189bc67](https://github.com/jobrunner/ortus/commit/189bc6743cefdfa6f59c0bec436a023227b305fd))
* **raster:** decoded-window cache for tiled COG reads ([0ba3c09](https://github.com/jobrunner/ortus/commit/0ba3c09548880bd84c100ba0499d036f8596d57b))


### Bug Fixes

* **review:** clampPixel drops the always-zero lo param (unparam lint) ([25384fd](https://github.com/jobrunner/ortus/commit/25384fd1a3b9dc3936d3b69c21e2d138de8d08eb))
* **review:** lint spelling, complexity ratchet, reads counter, grammar ([e8e43c4](https://github.com/jobrunner/ortus/commit/e8e43c4668a9df8a39e95f6082d56bafca376046))


### Performance Improvements

* **gazetteer:** DEM decoded-window cache + per-section enrichment timings ([26de7e2](https://github.com/jobrunner/ortus/commit/26de7e2b30d98acc9d6500de8c717028cc41c7b7))

## [1.3.0](https://github.com/jobrunner/ortus/compare/v1.2.1...v1.3.0) (2026-07-28)


### Features

* **gazetteer:** optional built-up gate for the "in &lt;place&gt;" decision ([71d84b3](https://github.com/jobrunner/ortus/commit/71d84b317fd9d48b63d20f482b3bad5ff3ac888a))
* **gazetteer:** optional built-up gate for the "in &lt;place&gt;" decision ([3fc6e4e](https://github.com/jobrunner/ortus/commit/3fc6e4ebc3bbdcee66c142d08d75adb828a0c0ff))


### Bug Fixes

* **gazetteer:** decide "in &lt;place&gt;" by distance to nearest place, not admin containment ([eeab368](https://github.com/jobrunner/ortus/commit/eeab368c37247a4351e604bfec051b4e8d432196))
* **gazetteer:** decide "in &lt;place&gt;" by distance to nearest place, not admin containment ([a7a1e55](https://github.com/jobrunner/ortus/commit/a7a1e55daa0993490f38d9ceead597b7f8df4c6a))
* **gazetteer:** fail the built-up gate closed on sampler error ([d9b76a0](https://github.com/jobrunner/ortus/commit/d9b76a0ef997279f2f2dfe0dab9c937db9584482))

## [1.2.1](https://github.com/jobrunner/ortus/compare/v1.2.0...v1.2.1) (2026-07-27)


### Bug Fixes

* **gazetteer:** dedup islands by name (one entry per distinct island) ([46e32dc](https://github.com/jobrunner/ortus/commit/46e32dc723b69f0aef32712ee110e3124bb2573a))
* **gazetteer:** dedup islands by name (one entry per distinct island) ([007c3a7](https://github.com/jobrunner/ortus/commit/007c3a703d826e7a35c800594496fa3a906be6f7))

## [1.2.0](https://github.com/jobrunner/ortus/compare/v1.1.1...v1.2.0) (2026-07-26)


### Features

* **gazetteer:** mountains block (range + single-mountain, PiP smallest-per-landform) ([40fe35a](https://github.com/jobrunner/ortus/commit/40fe35aabdd2f118f8df29da2b2154d2692099ea))
* **gazetteer:** mountains block (range + single-mountain, PiP smallest-per-landform) ([738852a](https://github.com/jobrunner/ortus/commit/738852a7f9b89b137a56e0fe8245efb0d9bc4266))

## [1.1.1](https://github.com/jobrunner/ortus/compare/v1.1.0...v1.1.1) (2026-07-26)


### Bug Fixes

* **query:** batch gazetteer default-on + DEM tile-locality enrichment order ([c20dcfc](https://github.com/jobrunner/ortus/commit/c20dcfcd41949acee5ac012eb30047e26d1a0286))
* **query:** default with-gazetteer on for batch (consistent with /query) ([8b4de03](https://github.com/jobrunner/ortus/commit/8b4de03da42e41bddd064530c6489e95e5bacb5b))


### Performance Improvements

* **query:** order batch gazetteer enrichment by DEM tile locality ([9355575](https://github.com/jobrunner/ortus/commit/935557543400258e6d2967399048c1a69112769e))

## [1.1.0](https://github.com/jobrunner/ortus/compare/v1.0.0...v1.1.0) (2026-07-23)


### Features

* **query:** add batch endpoint (set-based multi-point query, sync + NDJSON) ([133ff32](https://github.com/jobrunner/ortus/commit/133ff3203837b36cb19d0ff90df09f2a70f0283b))
* **query:** batch endpoint POST /api/v1/query/batch (set-based, sync + NDJSON) ([178a1c6](https://github.com/jobrunner/ortus/commit/178a1c65b49753c17e8b5e36ae3c5bd391b9b5c0))

## [1.0.0](https://github.com/jobrunner/ortus/compare/v0.27.0...v1.0.0) (2026-07-22)


### ⚠ BREAKING CHANGES

* **gazetteer:** gazetteer.elevation.source_id is replaced by gazetteer.elevation.bundle_path (a gazetteer-owned DEM .zip path). Move the DEM out of the sources storage dir into the gazetteer folder and set bundle_path.

### Features

* **gazetteer:** load elevation DEM out of competition via bundle_path ([25d6442](https://github.com/jobrunner/ortus/commit/25d644216188db0bbc8553a300f876c7c53b4642))
* **raster:** persistent content-addressed extraction cache ([6e10fbc](https://github.com/jobrunner/ortus/commit/6e10fbc2d02829864c733523579d463e6ceda4e0))
* **raster:** persistent content-addressed extraction cache ([512ec35](https://github.com/jobrunner/ortus/commit/512ec35212ec7b12c52e2032c7c4837eaee19b7f))


### Bug Fixes

* **deps:** bump golang.org/x/text to v0.39.0 (GO-2026-5970) ([f23dead](https://github.com/jobrunner/ortus/commit/f23deaddd4cde70e6af2882ed727a513d3f2baef))
* **gazetteer:** don't close a pool-shared elevation DEM out from under the pool ([9a6cd41](https://github.com/jobrunner/ortus/commit/9a6cd414d59277bd91486ebc02d8a134cb114530))
* **raster:** make prune glob-safe (exact prefix match, not filepath.Glob) ([3f4aea4](https://github.com/jobrunner/ortus/commit/3f4aea44dda97d6080ea726971b360582d182ff3))

## [0.27.0](https://github.com/jobrunner/ortus/compare/v0.26.0...v0.27.0) (2026-07-21)


### Features

* **query:** add wgs84 block, gazetteer for any srid, lat/lon display, startup warmup ([177213e](https://github.com/jobrunner/ortus/commit/177213e1cc97ea39b02391182a53185187bbb2f8))
* **query:** WGS84 block + gazetteer for any SRID; lat/lon display; startup warmup ([f3c5ec7](https://github.com/jobrunner/ortus/commit/f3c5ec7b1b589e1458da6c16f3f23d14363ca81a))


### Bug Fixes

* **gazetteer:** warn on warmup errors; accurate blocking wording; actionable 422 ([223d7a1](https://github.com/jobrunner/ortus/commit/223d7a1476c39133b4127e251a6a33885a9229a9))

## [0.26.0](https://github.com/jobrunner/ortus/compare/v0.25.0...v0.26.0) (2026-07-20)


### Features

* **gazetteer:** add terrain exposure (slope + aspect) from the DEM ([bc10643](https://github.com/jobrunner/ortus/commit/bc106436dc28dbd21948ed267acc44efee497de3))
* **gazetteer:** terrain exposure (slope + aspect) from the DEM ([db21ad4](https://github.com/jobrunner/ortus/commit/db21ad4abfa11eed850afaa12dd80755826174ed))


### Bug Fixes

* **gazetteer:** guard exposure near the poles; clarify null-vs-sea-level docs ([273903a](https://github.com/jobrunner/ortus/commit/273903a6e7217e56299f633de40fd0397f530ce8))
* **gazetteer:** wrap exposure sample longitudes across the antimeridian ([90401e7](https://github.com/jobrunner/ortus/commit/90401e71577a833351d0e02b34055881621626cf))

## [0.25.0](https://github.com/jobrunner/ortus/compare/v0.24.0...v0.25.0) (2026-07-19)


### Features

* **gazetteer:** add islands layer and elevation in the frontend gazetteer block ([12fe473](https://github.com/jobrunner/ortus/commit/12fe473847b04306480056e528021670a0c8e88a))
* **gazetteer:** islands layer + elevation in the frontend gazetteer block ([dee8166](https://github.com/jobrunner/ortus/commit/dee8166aaf7dfab8029e19c19a0e24b8d695fbef))


### Bug Fixes

* **ci:** fail cleanly on malformed CodeCharta ratchet config ([4bd900c](https://github.com/jobrunner/ortus/commit/4bd900cde5db4fef7fbabb5ebaf75b4f4c6180a1))
* **ci:** friendlier ratchet errors + doc exit codes + stale-allowlist hint ([3d32540](https://github.com/jobrunner/ortus/commit/3d32540f6a35f7798b29fdd56ba6708e38b2a654))
* **ci:** robust map-nodes parsing + use cfg_path in ratchet messages ([ce77ff8](https://github.com/jobrunner/ortus/commit/ce77ff8139a6abff58250636c0e6e596bdc81f2b))
* **frontend:** only linkify http(s) elevation source URLs ([6be8d98](https://github.com/jobrunner/ortus/commit/6be8d98ba99ea002528b8aa6e8ed7657b3f16578))
* **query:** log client cancellations at debug, not warn ([e8c885e](https://github.com/jobrunner/ortus/commit/e8c885e67cd345964f9fae948000c0bb04f36acf))
* **query:** log client cancellations at debug, not warn ([1f645a6](https://github.com/jobrunner/ortus/commit/1f645a6bff72ff125c95df65fe27cfd75af1f8d3))
* **query:** only treat context.Canceled as expected; neutral skip event ([f1c1d97](https://github.com/jobrunner/ortus/commit/f1c1d97f3c130d327ed113e87d6c79ab53ce4b8b))

## [0.24.0](https://github.com/jobrunner/ortus/compare/v0.23.0...v0.24.0) (2026-07-18)


### Features

* **dev:** git + gh + GitHub MCP in the Claude container ([9315f42](https://github.com/jobrunner/ortus/commit/9315f42b559e372db5989e7e093924ed1d7e494c))
* **dev:** per-ticket isolated dev environments (make dev-*) ([6aeefd3](https://github.com/jobrunner/ortus/commit/6aeefd3afa792cdd0634b0e1b7c15e19148d9b27))
* **dev:** terminal-safe and reboot-safe Remote Control ([66f2912](https://github.com/jobrunner/ortus/commit/66f2912565e7307c48b131345e6a7fb267bc615c))
* **dev:** ticketless feature workflow, deterministic Claude container, perf/obs ([f357a0f](https://github.com/jobrunner/ortus/commit/f357a0f544efd8d8e1a19f900cf6d5bfa06790c2))


### Bug Fixes

* **dev:** do not overwrite an existing .mcp.json on dev-new re-run ([8f23eef](https://github.com/jobrunner/ortus/commit/8f23eefce4f9f68a7657043c13173113b13eeeb3))
* **dev:** harden dev.mk against injection and worktree pitfalls ([32aadb4](https://github.com/jobrunner/ortus/commit/32aadb43be1ea8bcca4ef050ce502f6be71d19ee))
* **dev:** persist ~/.claude.json via volume symlink ([9598410](https://github.com/jobrunner/ortus/commit/9598410163c563113b62b491131a367aeaa4f13e))
* **dev:** pin images/CLI, bind Traefik to localhost, set -e in recipes ([55b1046](https://github.com/jobrunner/ortus/commit/55b10466c1e3b179378b5d143635e6fa89361e2e))
* **dev:** pin node helper image; guard volumes; robust deploy/dev copy ([76a61e6](https://github.com/jobrunner/ortus/commit/76a61e68b695103592d0f3fb3ef1332ddf9cce65))
* **dev:** review fixes — perf injection, dev robustness, terminology ([54efa4e](https://github.com/jobrunner/ortus/commit/54efa4ece780223fbf848e9b2d372c4ac3a50eeb))
* **dev:** run dev images as root for package/tool install ([f2b47a1](https://github.com/jobrunner/ortus/commit/f2b47a159a287faf0301b2b6d32fdf4100247da5))
* **dev:** run dnsmasq on unprivileged port 5353 (no sudo brew) ([2767beb](https://github.com/jobrunner/ortus/commit/2767beb2934bc2349aa280017508223db9ab5c44))
* **dev:** scope dev-list to tickets; clarify docker socket note ([3d7bdcb](https://github.com/jobrunner/ortus/commit/3d7bdcb2230b681afccdc92dc000f1589352e38a))
* **dev:** set gh git credential helper statically ([5ab104b](https://github.com/jobrunner/ortus/commit/5ab104b0177509f916748ad3bdaaac85db53925b))
* **dev:** surface dev-login install errors; portable dev-doctor DNS check ([914d581](https://github.com/jobrunner/ortus/commit/914d5811ab7debebdfc945528cb28daeb29f3be4))
* **dev:** use C locale for sanitization; minimal ortus build context ([b19beb0](https://github.com/jobrunner/ortus/commit/b19beb055cb6d136632ad30566f9c39a5e88726c))

## [0.23.0](https://github.com/jobrunner/ortus/compare/v0.22.0...v0.23.0) (2026-07-13)


### Features

* **gazetteer:** Höhe über NN (elevation) am Abfragepunkt ([130fd34](https://github.com/jobrunner/ortus/commit/130fd3490d7859ad98346a88fce4614244e4f35b))
* **gazetteer:** per-point elevation accuracy from a second raster layer ([a530968](https://github.com/jobrunner/ortus/commit/a530968aaad941d3d5499e11f32d119975e1d9eb))
* **gazetteer:** return elevation (Höhe über NN) at the query point ([e6b69a2](https://github.com/jobrunner/ortus/commit/e6b69a249f607fb398cb8fca5cc7bc392b0b90e0))
* **raster:** make the per-bundle extraction cap configurable ([54d2aff](https://github.com/jobrunner/ortus/commit/54d2affa083ed7f8db147d1883343132f217d5d6))
* **raster:** support continuous-value and multi-tile COG layers ([797f838](https://github.com/jobrunner/ortus/commit/797f838328d037d706e06bf62d6f2f01c34b4d4f))
* **raster:** vendor gocog fork with TIFF integer-predictor support ([0cc026e](https://github.com/jobrunner/ortus/commit/0cc026e27c61e8b9235350f3b4d6c3a6b800a9d7))


### Bug Fixes

* **docker:** copy third_party before go mod download ([5232d2d](https://github.com/jobrunner/ortus/commit/5232d2d5ada18796db53a591737d34ed2dca14e5))
* **gazetteer:** soften elevation errors and fix sea-level accuracy ([2b989b3](https://github.com/jobrunner/ortus/commit/2b989b3f54c9a95d3c26d69c1169586e9023ad65))
* **gocog:** guard the TIFF predictor against misuse ([ebda098](https://github.com/jobrunner/ortus/commit/ebda098a186442e89b353f84b8efe630728f18c4))
* **raster:** concurrency-safe reads and continuous-layer hardening ([be6a8b1](https://github.com/jobrunner/ortus/commit/be6a8b1d9629aba44221c62dfb218d842666b94f))

## [0.22.0](https://github.com/jobrunner/ortus/compare/v0.21.0...v0.22.0) (2026-07-12)


### Features

* bearing follow-ups (KNN distance projection, tunable priors) + version footer ([05b331c](https://github.com/jobrunner/ortus/commit/05b331cf0391c378cadb3f4477bf90304a672cee))
* **frontend:** show the ortus build version in the footer ([b322ea9](https://github.com/jobrunner/ortus/commit/b322ea92d5b6badc92b88fbdfd5cb7cefff35fd8))
* **gazetteer:** make class_prior and capital_bonus config-tunable ([b272e1b](https://github.com/jobrunner/ortus/commit/b272e1bb35c8710a0f677b6416a66212272f8fb8))


### Performance Improvements

* **frontend:** pre-render footer version once; quote yes config key ([4037497](https://github.com/jobrunner/ortus/commit/4037497bfc540201d1c2638ff0d556408284692f))
* **gazetteer:** order KNN by the projected distance alias ([ddd551d](https://github.com/jobrunner/ortus/commit/ddd551d4c5a48879635eb0a9839d808d1a99d896))
* **gazetteer:** project KNN distance instead of a per-candidate round-trip ([69344e8](https://github.com/jobrunner/ortus/commit/69344e84ce7bb3bdd80510931e77058acae6e0db))
* **http:** only pre-render the frontend when it is enabled ([79b459c](https://github.com/jobrunner/ortus/commit/79b459cf1f8347df4b714571d5b9d73e8652ed04))

## [0.21.0](https://github.com/jobrunner/ortus/compare/v0.20.3...v0.21.0) (2026-07-12)


### Features

* **gazetteer:** prominence-weighted bearing anchor selection ([c2b98b2](https://github.com/jobrunner/ortus/commit/c2b98b25f87cbfea1ff11fed207137ea08b1c737))
* **gazetteer:** prominence-weighted bearing anchor selection (CompositeSalience) ([9c1b977](https://github.com/jobrunner/ortus/commit/9c1b97731989cce97eaf73a63cbadd3c72187a80))
* **query:** boundary-inclusive point-in-polygon with fragment dedup ([39ac6cb](https://github.com/jobrunner/ortus/commit/39ac6cbcc0c236410ca66537f1bbb7ec5c3c7b9e))
* **query:** boundary-inclusive point-in-polygon with fragment dedup ([f8f8090](https://github.com/jobrunner/ortus/commit/f8f80905a1884517c11bf5231c38352143af24b4))


### Bug Fixes

* **gazetteer:** address critical-review findings (comment accuracy, enrich robustness) ([5191fdb](https://github.com/jobrunner/ortus/commit/5191fdbf3b49e49f3dc8f52cfdcbda0279b178d0))
* **gazetteer:** deterministic countryOf tie-break; coverage; doc ordering ([4fe036a](https://github.com/jobrunner/ortus/commit/4fe036aaedb8b56b0142b55e7a7642def17f51a1))
* **gazetteer:** harden enrich osmium handling; correct country-guard docs ([920c297](https://github.com/jobrunner/ortus/commit/920c2974ff9652335d22693731180aad13e1dc64))
* **gazetteer:** widen composite candidate pool; fix CI (lint, docs) ([a36c927](https://github.com/jobrunner/ortus/commit/a36c9272b2342c9d33f2997f8738468705ae3779))

## [0.20.3](https://github.com/jobrunner/ortus/compare/v0.20.2...v0.20.3) (2026-07-12)


### Continuous Integration

* drop stale action version from comment; guard against comment drift ([a818bc2](https://github.com/jobrunner/ortus/commit/a818bc2475a5af6ae282822d8c7e13ffc83c6be4))

## [0.20.2](https://github.com/jobrunner/ortus/compare/v0.20.1...v0.20.2) (2026-07-11)


### Bug Fixes

* **frontend:** add middle-dot separator between feature badge and query time ([c0777b5](https://github.com/jobrunner/ortus/commit/c0777b55cc9b0aec359ae805835c4638eadf02c0))
* **frontend:** keep query time on one line; clarify swatch comment/style ([1beb9f9](https://github.com/jobrunner/ortus/commit/1beb9f99733d4a392da320454374003306e7e8b7))
* **frontend:** prevent badge text from wrapping inside its pill ([2420563](https://github.com/jobrunner/ortus/commit/2420563f0ddb35dcfa7d335e57a94065106c15df))
* **frontend:** stack source header so long names don't garble the layout ([1eef8b6](https://github.com/jobrunner/ortus/commit/1eef8b635ec42ecedf4d7b94148f631915d9c127))
* **frontend:** stack source header so long names don't garble the mobile layout ([80dd0df](https://github.com/jobrunner/ortus/commit/80dd0df7c93cd3874fac376c10fd0a7c40867b72))
* **frontend:** use American spelling in comments, mark swatch aria-hidden ([0e0ce58](https://github.com/jobrunner/ortus/commit/0e0ce5888ab97d670c9cf92f848eb8fe8044f4f1))

## [0.20.1](https://github.com/jobrunner/ortus/compare/v0.20.0...v0.20.1) (2026-07-10)


### Bug Fixes

* **geopackage:** key license parsing on the ortus md_standard_uri ([539a841](https://github.com/jobrunner/ortus/commit/539a8414c507f2f75065356b7ea6f29ea2c62dff))
* **geopackage:** resolve gpkg_metadata deterministically (JSON first) ([3f10c79](https://github.com/jobrunner/ortus/commit/3f10c7918b2993a339d1a7b662bd19268ca76f20))
* **geopackage:** surface license/attribution from gpkg_metadata ([3fce3af](https://github.com/jobrunner/ortus/commit/3fce3afea6d70da60890226877b02a7924deef63))
* **geopackage:** surface license/attribution from gpkg_metadata ([8e82e04](https://github.com/jobrunner/ortus/commit/8e82e04db701f919ee64685d93a107993a7aa5cc))
* **security:** bump Go toolchain to 1.26.5 for GO-2026-5856 ([b6d2f9b](https://github.com/jobrunner/ortus/commit/b6d2f9b96476dcbcb3ace96d5db164dd385ec54c))
* **security:** bump Go toolchain to 1.26.5 for GO-2026-5856 ([bec6794](https://github.com/jobrunner/ortus/commit/bec679490f661b897928e58a3185f3c0418ead34))

## [0.20.0](https://github.com/jobrunner/ortus/compare/v0.19.0...v0.20.0) (2026-07-07)


### Features

* **gazetteer:** Latin "prope" for the near-label ([cb8121a](https://github.com/jobrunner/ortus/commit/cb8121a1c33fb4cd4ed1fda0e43704f427626492))
* **gazetteer:** use Latin "prope" for the near-label (specimen convention) ([78ee8dd](https://github.com/jobrunner/ortus/commit/78ee8dd35ab394b0886a4b5b2c9070e8450eb91f))

## [0.19.0](https://github.com/jobrunner/ortus/compare/v0.18.0...v0.19.0) (2026-07-07)


### Features

* **gazetteer:** distinguish "in X" from "bei X" via admin containment ([f03c0cb](https://github.com/jobrunner/ortus/commit/f03c0cb3b60cd66501ddeda62c51925c53cdf233))
* **gazetteer:** distinguish "in X" from "bei X" via admin containment ([960724c](https://github.com/jobrunner/ortus/commit/960724c90dc7b94e69d7fa70d57a797d089aaefa))

## [0.18.0](https://github.com/jobrunner/ortus/compare/v0.17.0...v0.18.0) (2026-07-07)


### Features

* **skills:** doc-drift-check harness — zero code↔OpenAPI↔docs drift before PRs ([858cedf](https://github.com/jobrunner/ortus/commit/858cedf3e7b83b0c9da0b7ec2be388e2d7987f53))


### Bug Fixes

* **openapi:** concrete health.sources shape + required health fields ([8ffe7e7](https://github.com/jobrunner/ortus/commit/8ffe7e7269fc492a253e58200ba87fe952b42047))

## [0.17.0](https://github.com/jobrunner/ortus/compare/v0.16.0...v0.17.0) (2026-07-06)


### Features

* **frontend:** render gazetteer block (admin meaning, sources, attribution) ([acc3ade](https://github.com/jobrunner/ortus/commit/acc3ade6119a47e771fa9f792618dbc90ae66180))
* **frontend:** render the gazetteer block (admin meaning, sources, attribution) ([fa1eb9b](https://github.com/jobrunner/ortus/commit/fa1eb9bf96a86bf94955ba7084bf94544490c96b))


### Bug Fixes

* **frontend:** don't render an empty gazetteer box ([e029a3f](https://github.com/jobrunner/ortus/commit/e029a3fd5bfe62ef9961e4364a0c2440b3e2a74f))

## [0.16.0](https://github.com/jobrunner/ortus/compare/v0.15.0...v0.16.0) (2026-07-06)


### Features

* **frontend:** lat/lon field order + smart coordinate paste ([4ef2794](https://github.com/jobrunner/ortus/commit/4ef27947a1717547d195b087bfa74b3deb3bd269))
* **frontend:** lat/lon field order + smart coordinate paste ([9a83c9d](https://github.com/jobrunner/ortus/commit/9a83c9dd1316565b513955c2dec20ff9d5a0641f))


### Bug Fixes

* **frontend:** accessibility + mobile touch targets ([8c755b5](https://github.com/jobrunner/ortus/commit/8c755b561e6f9c70f3fbe5cfd40794eb0ae091db))
* **frontend:** use standard text/plain clipboard type + tighten paste test ([c9366e7](https://github.com/jobrunner/ortus/commit/c9366e7a63dc6b693261b0f5a39a8ac9b4fdf077))

## [0.15.0](https://github.com/jobrunner/ortus/compare/v0.14.0...v0.15.0) (2026-07-05)


### Features

* **gazetteer:** enrich /query by default + dataset attribution ([0624bd0](https://github.com/jobrunner/ortus/commit/0624bd0268959d24f83fdd91a095301055411ba4))
* **gazetteer:** enrich /query by default + expose dataset attribution ([a972961](https://github.com/jobrunner/ortus/commit/a9729613455e7dd4d0e5e0c5768db632b72381c4))


### Bug Fixes

* **gazetteer:** address PR review on default-on /query enrichment ([bfd4dc7](https://github.com/jobrunner/ortus/commit/bfd4dc7d88aec7a167d34416cd88b3adcf47399d))

## [0.14.0](https://github.com/jobrunner/ortus/compare/v0.13.0...v0.14.0) (2026-07-04)


### Features

* **gazetteer:** add /gazetteer endpoint + with-gazetteer + wiring (M4 part 2a) ([43381b1](https://github.com/jobrunner/ortus/commit/43381b1d13d919b717af30ea8525ec6a17f649a5))
* **gazetteer:** add gazetteer seam + inert skeleton (M0) ([6e6dd9e](https://github.com/jobrunner/ortus/commit/6e6dd9e15eaa47a0d13a1d0c09459b5faaf701a5))
* **gazetteer:** add Locate() + manifest/level-resolver seam (M2) ([b3b53f0](https://github.com/jobrunner/ortus/commit/b3b53f03854b898d31adb31afc2e8300cd26e588))
* **gazetteer:** add manifest/sidecar parsers + config surface (M4 part 1) ([eb7d0b1](https://github.com/jobrunner/ortus/commit/eb7d0b15e78ef0272fdba4043843da98e1296c5d))
* **gazetteer:** add MCP gazetteer tool (M4 part 2b) ([fd0f6c0](https://github.com/jobrunner/ortus/commit/fd0f6c0d958c5aa85a0741391bf460a7f7d1fa54))
* **gazetteer:** add name provenance and admin-level meaning to responses ([eb0a1cf](https://github.com/jobrunner/ortus/commit/eb0a1cf47da72480cd1a039d1932cc57797341ef))
* **gazetteer:** add salience strategy + Bearing() end-to-end (M3) ([a58f6b3](https://github.com/jobrunner/ortus/commit/a58f6b35f19f407909b6ad077bedd452aeaed841))
* **gazetteer:** add SpatialIndex cgo adapter (M1) ([8d79c92](https://github.com/jobrunner/ortus/commit/8d79c9239a2319c7730a48eb7981775ce756fe45))
* **gazetteer:** add SRID verification probe + plan status (M5) ([c37b259](https://github.com/jobrunner/ortus/commit/c37b259546639c83d0de13d809a243c5b72bf8c8))
* **gazetteer:** name provenance + admin-level meaning in responses ([efb8992](https://github.com/jobrunner/ortus/commit/efb89923f00243d367e39cfa7ff0de0e0b3fbbb2))
* **gazetteer:** proximity override (5 km) + config-injectable radii ([660e89c](https://github.com/jobrunner/ortus/commit/660e89ce9eb172c32eb9f333578a624d40619a74))
* **gazetteer:** reverse-geocoding + bearing (Peilung) — M0–M5, disabled by default ([dcd320d](https://github.com/jobrunner/ortus/commit/dcd320d4ed993f918877cc9ac34ff6eb633b7e11))
* **gazetteer:** strengthen VerifySRID to a magnitude check ([f4335d8](https://github.com/jobrunner/ortus/commit/f4335d8d61e5f8f96da4e080efc3b17a2e306d89))
* **geopackage:** tunable SQLite options + local load-test harness ([5bf6ef8](https://github.com/jobrunner/ortus/commit/5bf6ef844f0832ab8c5435736d439ceadefc7cfb))
* **geopackage:** tunable SQLite options + local load-test harness (O3) ([6acbd9f](https://github.com/jobrunner/ortus/commit/6acbd9fc37daaf97f50a6ca4e1a1e7355e9e566b))
* **http:** opt-in per-IP rate limiting (O2) ([20b6fc0](https://github.com/jobrunner/ortus/commit/20b6fc0b95664d5798c69cdb2ba62361823090a7))
* **http:** opt-in per-IP rate limiting (O2) ([a0fc537](https://github.com/jobrunner/ortus/commit/a0fc537fb3d74f5a33f8f56c1a9176d3e2bf3133))
* **loadtest:** observable load-test stack — Grafana single pane (metrics+traces+logs) + Vegeta ([172394f](https://github.com/jobrunner/ortus/commit/172394f8cfcda646d43a9ace35abded30099a120))
* **loadtest:** observable load-test stack (Grafana/Tempo/Loki/Prometheus + Vegeta) ([53047ab](https://github.com/jobrunner/ortus/commit/53047ab00dfb7cdbfe37fdc4a493d5b1d6274236))
* **mcp:** entry-point tracing via receiving middleware (D8) ([18d0f13](https://github.com/jobrunner/ortus/commit/18d0f136e5d62e8c427ff006c365a30a5c784ec4))
* **mcp:** entry-point tracing via receiving middleware (D8) ([3c67415](https://github.com/jobrunner/ortus/commit/3c67415610c5ea4c6b3602d3209b49554f7ba394))
* **ops:** readiness latch, load-failure visibility, source-id collision guard ([b87e3ab](https://github.com/jobrunner/ortus/commit/b87e3abd4436785cb569d60567264f7238c5b62a))
* **ops:** readiness latch, load-failure visibility, source-id collision guard (O1/O4/O5) ([dc874fe](https://github.com/jobrunner/ortus/commit/dc874fe4cae2d201b8578022625b432ccde2454d))


### Bug Fixes

* **app:** idempotent transformer close + rollback on New error (review) ([515581e](https://github.com/jobrunner/ortus/commit/515581e3414d44a58b2ca161384c2549f05a2a49))
* **ci:** point SPATIALITE_LIBRARY_PATH at the installed lib in Test job ([2645c50](https://github.com/jobrunner/ortus/commit/2645c5013fc58ea11e451406a387806dd6c59c43))
* **debt:** harden debt-guard per review (baseline check + backtick literals) ([12ed104](https://github.com/jobrunner/ortus/commit/12ed1045e4d6c2594355f234bf705e497d3ab751))
* **debt:** location-independent pre-commit + Go-only Claude hook (review) ([93653cd](https://github.com/jobrunner/ortus/commit/93653cd78a4cf85a0feb3bb3c9edc536adb457f9))
* **debt:** run SpatiaLite in CI for coverage + harden ratchet scripts ([8c1b9c0](https://github.com/jobrunner/ortus/commit/8c1b9c06792ed1379cbb891294be87e514e6ed12))
* **gazetteer:** address Copilot review — SRID guard, manifest-driven ResolveChain, stricter validation ([60f8e4a](https://github.com/jobrunner/ortus/commit/60f8e4a0cb95ad06adcf10f71d440a752da0a56c))
* **gazetteer:** address Copilot review on the fixture PR ([d54227c](https://github.com/jobrunner/ortus/commit/d54227c9566945db6d5f930c049c02332bb6f986))
* **gazetteer:** address PR review — fail-fast level ref, honest docs/examples ([c5eca05](https://github.com/jobrunner/ortus/commit/c5eca051450e5e1cc359dc7257fac48a6e70d735))
* **gazetteer:** harden per Copilot re-review — manifest identifiers, error propagation, ctx ([f7a833e](https://github.com/jobrunner/ortus/commit/f7a833e6942288e39e96c518849e42de5c203475))
* **geopackage:** harden SQLite DSN build and load-test error handling ([633ad82](https://github.com/jobrunner/ortus/commit/633ad824994ed4ec621648bf51ebac01b2a453ba))
* **http:** harden rate-limiter per Copilot review ([f3295d3](https://github.com/jobrunner/ortus/commit/f3295d3ad8c2dbf39037fc3f08c02ecb9743294d))
* **loadtest:** address review + fix prod compose metrics scrape ([861701d](https://github.com/jobrunner/ortus/commit/861701debd7bbbf93bdeb49c804943a5337dabb0))
* **ops:** harden readiness + collision-guard edge cases (Copilot review) ([d79ecd1](https://github.com/jobrunner/ortus/commit/d79ecd1d6769628a175073cb918726791be32de9))
* **skills:** address PR review on the build skills ([f25e6db](https://github.com/jobrunner/ortus/commit/f25e6dbaad12e983463b109d7242b2d195e68e49))
* **storage:** clean base in safeJoin + drop stale config example (review) ([1d26567](https://github.com/jobrunner/ortus/commit/1d26567e24d5960138677f0ea11900c44d96e5c1))
* **storage:** consistent error typing + transport-error + transformer init (D1–D3) ([3fc959e](https://github.com/jobrunner/ortus/commit/3fc959ed6207173c44a2502820906092ef31df50))
* **storage:** consistent error typing + transport-error + transformer init (D1–D3) ([5bb01a7](https://github.com/jobrunner/ortus/commit/5bb01a7ca097a3185d9d3524142a9ae448def2f4))

## [0.13.0] - 2026-06-25

### Changed (BREAKING — public API & MCP vocabulary, ADR-0012 Stage C)
- **HTTP API:** routes `/api/v1/packages*` → `/api/v1/sources*` (`/sources`,
  `/sources/{id}`, `/sources/{id}/layers`); the `{packageId}` path parameter is now
  `{sourceId}`. JSON keys `package_id`/`package_name` → `source_id`/`source_name`,
  the source-list key `packages` → `sources`, health `packages_{loaded,ready}` →
  `sources_{loaded,ready}`, and sync `packages_{added,removed,total}` →
  `sources_{added,removed,total}`.
- **MCP tools:** `list_packages`/`get_package`/`get_package_layers` →
  `list_sources`/`get_source`/`get_source_layers`; the `package_id` tool argument →
  `source_id`.
- **Domain:** `QueryResult.PackageID/PackageName` → `SourceID/SourceName`,
  `QueryRequest.PackageID` → `SourceID`, `domain.ErrPackageNotFound` →
  `ErrSourceNotFound`.
- Clean hard rename with **no compatibility shim** — no `/api/v2`, no dual-output,
  no MCP tool aliases: the service is not yet deployed, so the old names are removed
  outright. The embedded OpenAPI spec, Swagger UI, and query frontend are updated to
  match. This completes ADR-0012; the codebase, observability, API and MCP now speak
  `source` uniformly.

### Changed (internal vocabulary + observability — ADR-0012 Stage A+B)
- Renamed the source abstraction from "Package" to "Source" across the
  application core: `PackageRegistry`→`SourceRegistry`, `LoadPackage`/
  `UnloadPackage`/`ListPackages`/`GetPackage`/`GetPackageStatus`/`ReadyPackageIDs`/
  `PackageCount`→`LoadSource`/`UnloadSource`/`ListSources`/`GetSource`/
  `GetSourceStatus`/`ReadySourceIDs`/`SourceCount`, `PackageHealth`→`SourceHealth`,
  `QueryPointInPackage`→
  `QueryPointInSource`, and the `input.PackageRegistry` port→`input.SourceRegistry`.
- **Observability rename (breaks dashboards/alerts):** span names
  `PackageRegistry.*`→`SourceRegistry.*`, span attributes `ortus.package.*`→
  `ortus.source.*` (now consistent across the GeoPackage *and* raster adapters),
  metrics `ortus.packages.{loaded,ready}`→`ortus.sources.{loaded,ready}`.
- **Public API/MCP left unchanged in Stage A+B** — the breaking public rename is
  the Stage C entry above, now landing in the same release. Verified: full suite,
  including the span-name contract test and HTTP/MCP tests, stays green.

### Fixed
- **Hot-reload served stale data.** A file-watcher *modify* event reloaded a
  source, but the adapter returned its cached, pre-modification instance — the
  change never took effect. `LoadPackage` now unloads an already-loaded source
  first (reload semantics for all callers).
- **Query timeout is now enforced.** `query.timeout` was configured but unused;
  a hung/expensive adapter query could pin a goroutine indefinitely. The query
  service now applies the configured deadline via `context.WithTimeout`.

### Security
- **Storage path traversal guarded.** Remote object keys are validated before
  joining onto the local cache dir (`registry.safeLocalPath`), so a hostile
  bucket key like `../../etc/…` can no longer write outside the data directory.

### Changed
- Raster unpack directories orphaned by a crash are swept at startup
  (`raster.CleanupOrphaned`) to prevent disk exhaustion.
- `app.handleFileEvent` derives source ids via `registry.DeriveSourceID`
  (kind-agnostic) instead of the GeoPackage adapter's helper.

### Docs
- `doc/production-readiness-review.md`: critical architecture/ops/test review
  with a prioritized roadmap (incl. the unfinished ADR-0012 vocabulary migration).

## [0.10.0] - 2026-06-24

### Added
- **Raster bundle adapter** (`internal/adapters/raster`): a second `SpatialSource`
  implementation that serves point queries against raster bundles (`*.zip` = manifest
  + Cloud Optimized GeoTIFF + integer-value→attribute mapping). Unpacks and
  schema-validates the manifest against the embedded JSON Schema, samples the COG at
  the query coordinate (nearest-neighbor) via `tingold/gocog`, and maps the pixel value
  to `Feature.Properties` — the same `QueryResult` shape as GeoPackages.
- COG reader **`tingold/gocog`** adopted after a spike ([ADR-0013](doc/adr/0013-cog-reader-library.md));
  bundle COGs must use `COMPRESS=LZW` (gocog's DEFLATE decoder is broken).
- Source discovery widened to raster bundles: the file watcher and the local/HTTP
  storage listings now surface `.zip` alongside `.gpkg`.

### Changed
- The raster adapter is wired as a registry provider in `app.go` next to the GeoPackage
  adapter; bundles unpack into OS temp dirs (not the watched storage path) and are
  cleaned up on unload.

### Notes
- Dependency footprint: gocog pulls `fasthttp`, `paulmach/orb`, `golang.org/x/image`,
  and (via `orb/maptile`→`orb/geojson`) `mongo-driver/bson` is compiled into the binary.
  See ADR-0013 for the upstream-fix follow-up.

## [0.9.0] - 2026-06-23

### Added
- **`SpatialSource` output port** — the seam for plugging in additional source kinds (raster bundles) behind the existing point-query pipeline. The GeoPackage repository is its first implementation (`Supports`/`Open`/`Prepare`/`QueryPoint`/`Close`).
- **`domain.Source` with a `Kind` discriminator** (`vector`|`raster`), replacing `domain.GeoPackage` as the registry/query currency, plus a `GeomRaster` geometry-type constant.
- **Provider routing in the registry**: sources are routed to the first adapter whose `Supports` matches; each entry records its owning adapter and `registry.Query` delegates to it. New `domain.ErrUnsupportedSource`.
- **Raster bundle design docs** under `doc/raster-bundle/` (bundle spec, JSON schema, Köppen reference pipeline, implementation plan) and **ADR-0012** for the staged `Package → Source` vocabulary migration.
- **`input.Syncer` driving port** + `input.SyncResult`.

### Changed
- **HTTP and MCP adapters now depend on the driving ports** (`input.QueryService`/`PackageRegistry`/`HealthChecker`/`Syncer`) instead of concrete application services — no adapter imports `internal/application` anymore. Compile-time assertions guard the contracts.
- Moved `ErrRateLimited` to the domain package.

### Removed
- Dead `output.GeoPackageRepository` port and the unused `Repository.GetConnection() *sql.DB` accessor (a database-handle leak out of the adapter).

### Tests
- Integration tests for the SpatiaLite query engine against a real GeoPackage fixture (point-in-polygon incl. fallback scan + R-tree path, `scanFeature`, index create/probe, coordinate transform): geopackage coverage **4% → ~62%**.
- Provider-routing tests (`providerFor`, `Query` delegation, `ErrUnsupportedSource`, nil-repo guard).
- New coverage for previously thin packages: **config 0% → 95%**, **watcher 11% → 79%** (incl. a real fsnotify hot-reload test), **storage 14% → 51%** (HTTP adapter via `httptest`, traced-storage decorator).

## [0.8.1] - 2026-06-16

### Security
- Pinned `aquasecurity/trivy-action` from mutable `@master` to `@0.36.0` in both `ci.yml` and `docker-release.yml`. Removes the supply-chain risk of a mid-tag-bump hijack.
- Tightened workflow `permissions:` to least-privilege. Top-level `contents: read` on every workflow; jobs that need more (image push, SARIF upload, GitHub release creation) override explicitly. Previously `docker-release.yml` granted `packages: write` and `security-events: write` to every job indiscriminately, and `release.yml` granted `contents: write` workflow-wide.
- Fixed a real `template-injection` finding in `ci.yml`: the PR base-ref was interpolated directly into a `run:` bash block via `${{ github.event.pull_request.base.ref }}`. Now injected via `env:` so a maliciously-named branch can't break out of the bash context.
- Disabled the Go module cache in the release workflow (`actions/setup-go` `cache: false`). Stops a poisoned cache from another job ending up baked into a release artifact.

### Added
- **actionlint** as a CI job (`actions-lint`). Runs on every PR/push, catches workflow-level bugs and Actions-specific security anti-patterns. shellcheck integration filtered to severity=error so style suggestions don't gate.
- **zizmor** weekly scan workflow (`actions-security.yml`) at Mon 06:30 UTC. SARIF results upload to the Security tab; high-severity findings open or comment on a `security`-labelled GitHub issue (same pattern as `vuln-scan.yml`).
- **`.github/zizmor.yml`** config: documents the tag-pinning + Dependabot policy (vs. SHA-pinning) and disables a small number of audits that are noise at v0.x (`artipacked`, `dependabot-cooldown`).

## [0.8.0] - 2026-06-16

### Added
- **MCP (Model Context Protocol) server** in-process, off by default. Exposes 9 read-only tools to AI agents — 5 diagnostic (`list_traces`, `get_trace`, `list_active_spans`, `tracing_stats`, `health`) backed directly by the tracing ring buffer, and 4 query (`query_point`, `list_packages`, `get_package`, `get_package_layers`) backed by the existing application services. The diagnostic tools are the payoff for the tracing infrastructure built in PR #13: an agent can now debug ortus through a structured conversation rather than `kubectl logs`.
- Two MCP transports: **streamable HTTP** on its own port (default 9091, separate from the public REST API so a NetworkPolicy can isolate it) for remote agents, and **stdio** via `./ortus mcp` for Claude Desktop integration.
- Bearer-token authentication from `ORTUS_MCP_TOKEN` env var (never the config file). Constant-time comparison against timing attacks. Loopback hosts (`127.0.0.1`, `localhost`, `::1`) exempt from the token requirement — local processes are considered trusted.
- New config block `mcp.{enabled,host,port,path}` + `ORTUS_MCP_TOKEN` env var.
- `doc/MCP.md` with the tool catalogue, auth model, Claude Desktop integration walkthrough, and limitations.

### Build
- Added `github.com/modelcontextprotocol/go-sdk` v1.6.1 as a direct dependency (official Anthropic Go SDK).

## [0.7.1] - 2026-06-13

### Build
- Bump Go toolchain from 1.25.8 to 1.26.4 across the build chain: `flake.nix` (`pkgs.go_1_24` → `pkgs.go_1_26`), `flake.lock` (nixpkgs bumped to 2026-06-10 to expose `go_1_26`), `go.mod` (`go 1.26.0` + new `toolchain go1.26.4` directive), `.github/workflows/ci.yml` and `release.yml` (`GO_VERSION` env). Clears 10 stdlib CVEs the Security job was flagging (GO-2026-{5039,5037,4982,4980,4971,4947,4946,4918,4870,4865} in `net/textproto`, `crypto/x509`, `html/template`, `net`, `net/http`, `crypto/tls`). `govulncheck ./...` now reports 0 reachable vulnerabilities.

### Added
- `.github/dependabot.yml` — weekly Dependabot updates for `github-actions` and `gomod` (latter also bumps the `toolchain` directive in `go.mod`). OTel and AWS/Azure SDKs grouped into single PRs to avoid version-skew between sibling modules.
- `.github/workflows/vuln-scan.yml` — weekly scheduled `govulncheck` run on master. Pulls the toolchain version from `go.mod` via `go-version-file`. On finding, opens (or comments on) a GitHub issue tagged `security`, so newly-disclosed CVEs become visible even between PRs.

## [0.7.0] - 2026-06-13

### Fixed
- Prometheus `path` label no longer explodes per package ID (issue #14). The HTTP metrics middleware now uses the matched gorilla/mux route template ("/api/v1/packages/{packageId}") as the `path` label, so 100 different package IDs collapse to one label combination instead of 100. Test contract in `internal/adapters/http/metrics_test.go`.
- HTTP metrics middleware is now actually wired into the router. Previously the `Collector.Middleware` method existed but was never installed, so `ortus_http_requests_total` and `ortus_http_request_duration_seconds` were never emitted by real requests.

### Added
- OTLP push export for metrics. The MeterProvider now bundles a Prometheus reader (kept for the existing `/metrics` scrape) with an optional OTLP `PeriodicReader`. Configure via `metrics.otlp.{enabled,endpoint,transport,insecure,headers,interval}` or `ORTUS_METRICS_OTLP_*` env vars. Endpoint falls back to `tracing.endpoint` when unset so a single collector can serve both signals.

### Changed
- **Breaking (internal)**: removed the `output.MetricsCollector` port and its `NoOpMetrics` no-op. Services now receive `metric.Meter` directly (OTel-native API). Each service defines its own instruments — there is no central metric registry. Call sites that wrote `s.metrics.IncQueryCount(id, ok)` now write `s.queryCount.Add(ctx, 1, metric.WithAttributes(...))`. Tests use `noop.NewMeterProvider().Meter("test")` from `go.opentelemetry.io/otel/metric/noop`.
- HTTP request instruments (`ortus.http.requests`, `ortus.http.request.duration`) moved from the `metrics` package to `internal/adapters/http/` where the label values originate, keeping `metrics` mux-free.
- `metrics` package is now a thin lifecycle wrapper around the OTel `MeterProvider`. The Prometheus-shaped public methods (`IncQueryCount`, `ObserveQueryDuration`, `Middleware`, etc.) are gone.

### Build
- Added dependencies: `go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp`, `…/otlpmetricgrpc`.

## [0.6.0] - 2026-06-13

### Fixed (review iteration)
- RingBuffer now finalizes a trace only when its root has ended AND every span has ended, instead of evicting as soon as the root ends (OTel permits children to outlive their parent)
- RingBuffer `isRoot` detection now also treats spans with remote parents as local roots, so distributed-trace continuations land in the buffer correctly
- `tracer.sprint()` no longer silently drops unsupported attribute types — handles `error`, `fmt.Stringer`, and falls back to `fmt.Sprintf("%v", v)`
- `App.Startup` span status now reflects real outcome (Error if any startup step failed); previously always set to OK after `RecordError`
- `TraceFilter.Status` docstring corrected to match the OTel `codes.Code` casing ("Ok", "Error", "Unset")
- `--tracing-endpoint` help text and `TracingConfig.Endpoint` comment corrected to describe host:port (no URL parsing happens in the exporter setup)

### Added
- OpenTelemetry tracing across HTTP, application services, repository, storage, watcher, and sync — every named operation produces a span, enforced by a coverage test
- In-memory trace-grouped ring buffer with separate FIFO pools for success and error traces (default 256 each); error traces never get evicted by routine successes
- `ListActive()` snapshot of in-flight spans so hanging operations remain visible (essential for diagnosing things that never finish)
- `X-Trace-Id` response header on every HTTP response, including 4xx/5xx and panics
- slog `SpanContextHandler` auto-injects `trace_id` and `span_id` into any `logger.*Context` call that carries a span
- Panic recovery in background goroutines (watcher event handler, sync scheduler, metrics server) with panic recorded on the active span and full stack via `RecordError`
- Outbound HTTP instrumentation: `otelhttp` transport for the HTTP storage adapter, `otelaws` middleware for S3, `otelhttp` transport for Azure Blob — retries and per-attempt latency now visible as child spans
- OTLP exporter error handler routes failures through slog at Warn level and exposes a counter via `telemetry.OTelErrorCount()`
- New CLI flags: `--tracing`, `--tracing-endpoint`, `--tracing-transport`, `--tracing-sample-ratio` and matching `ORTUS_TRACING_*` env vars + `tracing:` config block
- `doc/TRACING.md` reference documenting the configuration surface, the span catalogue, and the MCP integration contract

### Changed
- Prometheus metrics now produced via the OTel meter API and exported in Prometheus format — metric names and labels unchanged, scrape configs keep working
- Application/domain code depends on a hexagonal `output.Tracer` port rather than OTel directly; the OTel adapter lives in `internal/adapters/telemetry`

### Build
- Bump CI to Go 1.25.8 and golangci-lint to v2.12.2 to match the toolchain required by the new OpenTelemetry dependencies

## [0.5.1] - 2025-12-27

### Fixed
- Packages now show `ready=true` on server restart when R-tree indexes already exist

## [0.5.0] - 2025-12-26

### Fixed
- GeoPackage spatial index creation now works without `geometry_columns` table
- SpatiaLite's `CreateSpatialIndex()` replaced with direct R-tree virtual table creation
- Query performance improved from ~6 seconds to ~8-150ms for large GeoPackages

### Changed
- Database opened in read-write mode to allow R-tree index creation
- R-tree indexes are persisted in GeoPackage files for faster subsequent starts
- Point queries now use R-tree pre-filter + ST_Contains for precise geometry matching

## [0.4.1] - 2025-12-25

### Added
- `--disable-frontend` CLI flag to disable the web frontend at `/`
- `server.frontend_enabled` config option (default: `true`)
- Environment variable `ORTUS_SERVER_FRONTEND_ENABLED` support

## [0.4.0] - 2025-12-25

### Added
- Embedded web frontend at root path (`/`) for interactive coordinate queries
- Support for major European coordinate systems: WGS84, Web Mercator, ETRS89/UTM zones 32N & 33N, DHDN/Gauß-Krüger zones 2 & 3
- Mobile-first responsive design with dynamic labels adapting to selected coordinate system
- Geolocation button to use current device position
- Expandable result cards with feature properties, geometry preview, and license information

## [0.3.1] - 2025-12-23

### Fixed
- `derivePackageID` edge cases: properly handles empty paths and files named only with extension (e.g., ".gpkg")
- Race condition in package removal: captures both ID and path in single lock acquisition
- Sync service rate limiting: initializes `lastAPISync` to allow immediate first API call
- Concurrent sync prevention: adds mutex to prevent scheduled and API-triggered syncs from running simultaneously
- Watcher event precedence: create events now override pending delete events (handles quick delete+recreate)

### Changed
- Refactored watcher `eventLoop` into smaller functions to reduce cognitive complexity

### Added
- Comprehensive tests for `derivePackageID` edge cases
- Tests for watcher helper functions (`fsnotifyOpToOperation`, `isGeoPackageFile`, `Operation.String`)

## [0.3.0] - 2025-12-22

### Added
- Automatic removal of packages deleted from remote storage during sync
- `packages_removed` field in sync API response
- Proper file deletion detection in local file watcher (fixed fsnotify operation handling)

### Changed
- `Sync()` now returns `SyncStats` with both `Added` and `Removed` counts
- File watcher now correctly uses fsnotify operation types instead of file existence check

### Fixed
- File watcher `determineOperation` now correctly detects file deletions using fsnotify events
- Local cache files are now deleted when packages are removed from remote storage

## [0.2.0] - 2025-12-22

### Added
- Remote Storage Sync: Periodic synchronization with S3/Azure/HTTP to detect and load new GeoPackages
- Sync API endpoint `POST /api/v1/sync` with rate limiting (2 requests/minute, 30s cooldown)
- `SyncConfig` for configurable sync intervals (`ORTUS_SYNC_ENABLED`, `ORTUS_SYNC_INTERVAL`)
- Storage type constants (`StorageTypeLocal`, `StorageTypeS3`, `StorageTypeAzure`, `StorageTypeHTTP`)
- ADR-0011 documenting Remote Storage Sync design decisions
- Docker CI/CD pipeline with multi-architecture support (amd64, arm64)
- Automated Docker image builds and security scanning
- Claude Code hooks for local Docker validation (hadolint, trivy)
- VERSION file for centralized version management
- CHANGELOG.md for tracking changes

### Changed
- HTTP server now accepts optional `SyncService` dependency
- App lifecycle manages SyncService start/stop

## [0.1.0] - 2024-12-21

### Added
- Initial release of Ortus GeoPackage query server
- REST API with point queries (`/api/v1/query`)
- Multiple GeoPackage support with hot-reload
- Automatic coordinate transformation (SRID support)
- Object storage integration (AWS S3, Azure Blob, HTTP, Local)
- TLS/HTTPS with Let's Encrypt via CertMagic
- Prometheus metrics endpoint
- Health checks (`/health`, `/health/live`, `/health/ready`)
- OpenAPI 3.0 specification and Swagger UI
- Multi-platform Docker support (Alpine and Ubuntu variants)
- Configurable geometry output in query results
- Comprehensive unit and integration tests

### Security
- Non-root user in Docker containers
- Read-only GeoPackage access
- CORS configuration support

[Unreleased]: https://github.com/jobrunner/ortus/compare/v0.5.1...HEAD
[0.5.1]: https://github.com/jobrunner/ortus/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/jobrunner/ortus/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/jobrunner/ortus/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/jobrunner/ortus/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/jobrunner/ortus/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/jobrunner/ortus/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/jobrunner/ortus/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/jobrunner/ortus/releases/tag/v0.1.0
