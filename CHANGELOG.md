# Changelog

## [4.2.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v4.1.0...v4.2.0) (2026-12-23)


### Features

* **config:** exclude .age, flake.lock, and bun.lock by default ([#675](https://github.com/editorconfig-checker/editorconfig-checker/issues/675)) ([1140ca5](https://github.com/editorconfig-checker/editorconfig-checker/commit/1140ca5421b52c48944d209a3cd7d3a86c1cb5c9))


### Performance Improvements

* check trailing whitespace without a regexp ([#679](https://github.com/editorconfig-checker/editorconfig-checker/issues/679)) ([1ed9e11](https://github.com/editorconfig-checker/editorconfig-checker/commit/1ed9e11fa2a1bf95ab927ccb01b77033e7a27faa))

## [4.1.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v4.0.2...v4.1.0) (2026-12-18)


### Features

* exclude more binary file extensions by default ([#665](https://github.com/editorconfig-checker/editorconfig-checker/issues/665)) ([d223877](https://github.com/editorconfig-checker/editorconfig-checker/commit/d22387782dbabee105f25634a3791a9abe9aff14))
* warn when explicitly passed file is skipped ([#639](https://github.com/editorconfig-checker/editorconfig-checker/issues/639)) ([d2e1355](https://github.com/editorconfig-checker/editorconfig-checker/commit/d2e1355b4dc90835e5570df187158401f47ef75a))


### Bug Fixes

* accept max_line_length = off and unset, report an invalid value once ([#663](https://github.com/editorconfig-checker/editorconfig-checker/issues/663)) ([e292405](https://github.com/editorconfig-checker/editorconfig-checker/commit/e2924054b3346f891cf6d9929aeafc3d88cc34e7))
* accept uppercase values for editorconfig properties ([#646](https://github.com/editorconfig-checker/editorconfig-checker/issues/646)) ([66b485a](https://github.com/editorconfig-checker/editorconfig-checker/commit/66b485ab46952b532bf57a48a1644f9f5a650acb))
* check each line of a file with end_of_line = cr ([#664](https://github.com/editorconfig-checker/editorconfig-checker/issues/664)) ([4596ccf](https://github.com/editorconfig-checker/editorconfig-checker/commit/4596ccf48c751affdb145e3f5dea0546c0743005))
* **encoding:** allow backspace control character in text files ([#634](https://github.com/editorconfig-checker/editorconfig-checker/issues/634)) ([a453f70](https://github.com/editorconfig-checker/editorconfig-checker/commit/a453f70e611cf95b97a23242416a02a0ff8cda74)), refs [#591](https://github.com/editorconfig-checker/editorconfig-checker/issues/591)
* escape file paths and messages in github-actions output ([#654](https://github.com/editorconfig-checker/editorconfig-checker/issues/654)) ([e1f0a3a](https://github.com/editorconfig-checker/editorconfig-checker/commit/e1f0a3acd21c3a2f7d3b001a09a1766c2ceaf4e1))
* exclude generated GitHub Actions workflow lockfile ([#667](https://github.com/editorconfig-checker/editorconfig-checker/issues/667)) ([b2ab6d5](https://github.com/editorconfig-checker/editorconfig-checker/commit/b2ab6d51f79b2b0bfddfcd97518c306dba4968a6))
* honor charset when applying --fix ([#647](https://github.com/editorconfig-checker/editorconfig-checker/issues/647)) ([24aa7d9](https://github.com/editorconfig-checker/editorconfig-checker/commit/24aa7d9cdf16d770746c3120f92c13254ee6fc2b))
* ignore a carriage return inside an LF line ([#658](https://github.com/editorconfig-checker/editorconfig-checker/issues/658)) ([03fff05](https://github.com/editorconfig-checker/editorconfig-checker/commit/03fff05778c7091fbdf782284c59166070b8d3b6))
* keep checking a file past a line longer than 64 KiB ([#643](https://github.com/editorconfig-checker/editorconfig-checker/issues/643)) ([2d5e114](https://github.com/editorconfig-checker/editorconfig-checker/commit/2d5e114c83580c7683f25fb9820ef9ae6df2d5ed))
* report a file that cannot be read instead of panicking ([#644](https://github.com/editorconfig-checker/editorconfig-checker/issues/644)) ([f89bd1e](https://github.com/editorconfig-checker/editorconfig-checker/commit/f89bd1ed09376abd04b569ac8b3c6637822f5f2e))
* report a file that cannot be read when validating it instead of panicking ([#672](https://github.com/editorconfig-checker/editorconfig-checker/issues/672)) ([c8eb78f](https://github.com/editorconfig-checker/editorconfig-checker/commit/c8eb78f78a6812c0a0e3b5a64eb63550b5881dee))
* report an unparsable max_line_length instead of skipping the check ([#659](https://github.com/editorconfig-checker/editorconfig-checker/issues/659)) ([e2cb1f3](https://github.com/editorconfig-checker/editorconfig-checker/commit/e2cb1f3a45a449627c2c5a613319bbaf6bba4ac1))
* use git ls-files -z so files with non-ASCII names are checked ([#650](https://github.com/editorconfig-checker/editorconfig-checker/issues/650)) ([0d3fd11](https://github.com/editorconfig-checker/editorconfig-checker/commit/0d3fd118e38ea5e609b69647f8124add1d9f6642))
* use of 'amount of' in user-facing messages ([#662](https://github.com/editorconfig-checker/editorconfig-checker/issues/662)) ([719b7fa](https://github.com/editorconfig-checker/editorconfig-checker/commit/719b7faae4461a1314f524fce9aeeaa2f933aad7))


### Performance Improvements

* compile the indent_size pattern once per indent size ([#671](https://github.com/editorconfig-checker/editorconfig-checker/issues/671)) ([8eeb512](https://github.com/editorconfig-checker/editorconfig-checker/commit/8eeb5123a98ccf7fe20b375dc92a29bb59e00efc))

## [4.0.2](https://github.com/editorconfig-checker/editorconfig-checker/compare/v4.0.1...v4.0.2) (2026-09-16)


### Bug Fixes

* **encoding:** detect 7-bit content with control characters as ASCII ([#629](https://github.com/editorconfig-checker/editorconfig-checker/issues/629)) ([289dc53](https://github.com/editorconfig-checker/editorconfig-checker/commit/289dc53dadbce83eefcddb5e178947150d789805)), closes [#627](https://github.com/editorconfig-checker/editorconfig-checker/issues/627)
* keep the file's existing line ending when adding a final newline ([#622](https://github.com/editorconfig-checker/editorconfig-checker/issues/622)) ([cea460f](https://github.com/editorconfig-checker/editorconfig-checker/commit/cea460f0b9952babe8021eece0fd489888f71122))

## [4.0.1](https://github.com/editorconfig-checker/editorconfig-checker/compare/v4.0.0...v4.0.1) (2026-09-04)


### Bug Fixes

* bump golang.org/x/mod to v0.40.0 ([3d2215c](https://github.com/editorconfig-checker/editorconfig-checker/commit/3d2215c10a8495b6eee06863d1582685431a46e8))
* **ci:** build docker images for all our platforms ([a34a6ee](https://github.com/editorconfig-checker/editorconfig-checker/commit/a34a6eeac71bea7a428d4f6333a1683633750c3a))
* update pre-commit-config to use v4 of our repo ([fcd68bf](https://github.com/editorconfig-checker/editorconfig-checker/commit/fcd68bffdacddb356f8c9f7cbfb838744302d17d))

## [4.0.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.11.1...v4.0.0) (2026-09-03)


### ⚠ BREAKING CHANGES

* internalize our packages ([#619](https://github.com/editorconfig-checker/editorconfig-checker/issues/619))<br>It will no longer be possible to import our internal packages in your code. If you rely on one of our packages please let us know by opening an issue.
* migrate to goreleaser dockers_v2. ([#617](https://github.com/editorconfig-checker/editorconfig-checker/issues/617))<br>This means we stop publishing the arch-suffixed images like `3.11.2-amd64` or `3.11.2-arm64v8`. All these architectures are still provided in the multiarch tag `3.11.2`.
* rename ec to editorconfig-checker ([#371](https://github.com/editorconfig-checker/editorconfig-checker/issues/371))
* `.ecrc` is no longer discovered as a default config file name. Rename `.ecrc` to `.editorconfig-checker.json`, or pass the file explicitly with `--config .ecrc`.
* Docker image tags no longer carry a leading `v`. Pull `3.12.0`, `3.12` and `3` instead of `v3.12.0`, `v3.12` and `v3`
* the deprecated `SpacesAftertabs` configuration key has been removed, use `SpacesAfterTabs` instead.
* stop accepting latin1 files as utf-8. ([#598](https://github.com/editorconfig-checker/editorconfig-checker/issues/598))<br>Previously `charset=utf-8` was satisfied with files encoded as `latin1`. While most of the `latin1` range is identical to `utf-8`, not all is. If you request `utf-8` but have `latin1` encoded files expect these files to be reported as violations now.

### Features

* add safe EditorConfig autofixes ([#612](https://github.com/editorconfig-checker/editorconfig-checker/issues/612)) ([2f4962c](https://github.com/editorconfig-checker/editorconfig-checker/commit/2f4962c596d85445720acee9e67853a93ff8fabd))
* auto-detect `github-actions` output format in CI ([#606](https://github.com/editorconfig-checker/editorconfig-checker/issues/606)) ([271c500](https://github.com/editorconfig-checker/editorconfig-checker/commit/271c500a31a9984b8f5221863d82d6b79e3f5631))
* remove support for the deprecated `.ecrc` config file name ([#603](https://github.com/editorconfig-checker/editorconfig-checker/issues/603)) ([2062751](https://github.com/editorconfig-checker/editorconfig-checker/commit/2062751696a47f09fdca5249b8ae7e42b8471b2a))


### Bug Fixes

* add missing space in wrong indentation type error message ([#610](https://github.com/editorconfig-checker/editorconfig-checker/issues/610)) ([e0f1b56](https://github.com/editorconfig-checker/editorconfig-checker/commit/e0f1b561a2cee12b77c83259125bc1e4a01a9c52))
* allow builds with Go 1.26 ([#615](https://github.com/editorconfig-checker/editorconfig-checker/issues/615)) ([343018a](https://github.com/editorconfig-checker/editorconfig-checker/commit/343018a4a3fc5cb2a9b51e36046203a1d0cdfae3))
* consolidate error blocks that are interleaved with other errors ([#601](https://github.com/editorconfig-checker/editorconfig-checker/issues/601)) ([76b6313](https://github.com/editorconfig-checker/editorconfig-checker/commit/76b6313bc26a546591020c4d4c1c35848393c95d))
* correct end line in codeclimate formatter output ([#602](https://github.com/editorconfig-checker/editorconfig-checker/issues/602)) ([2476e7c](https://github.com/editorconfig-checker/editorconfig-checker/commit/2476e7c6716c9c496fe1cbee1da3fb8c13e32b78))
* correct the -disable-end-of-line flag description ([#600](https://github.com/editorconfig-checker/editorconfig-checker/issues/600)) ([1615efc](https://github.com/editorconfig-checker/editorconfig-checker/commit/1615efcaed1a5fb93179a4f8b6ad554332053825))
* drop a path whose content type could not be read ([#599](https://github.com/editorconfig-checker/editorconfig-checker/issues/599)) ([46995b1](https://github.com/editorconfig-checker/editorconfig-checker/commit/46995b1db09d5371b2e684bca693d9e56f7fcaaa))
* handle `unset` for `end_of_line` and `insert_final_newline` ([#594](https://github.com/editorconfig-checker/editorconfig-checker/issues/594)) ([123ba31](https://github.com/editorconfig-checker/editorconfig-checker/commit/123ba319dcad0e048aaa182db1c6f4e37e13b573)), closes [#580](https://github.com/editorconfig-checker/editorconfig-checker/issues/580)
* remove ambiguity between potential folder and file matches ([#611](https://github.com/editorconfig-checker/editorconfig-checker/issues/611)) ([4c4f7d4](https://github.com/editorconfig-checker/editorconfig-checker/commit/4c4f7d4c30900263dbb37d0c84568c4c719e4792))
* remove leading `v` from Docker image tags ([#607](https://github.com/editorconfig-checker/editorconfig-checker/issues/607)) ([3827a6c](https://github.com/editorconfig-checker/editorconfig-checker/commit/3827a6c595a1001dc3958448b9b4e645975b3068))
* remove retired goreportcard badge ([2a9dd32](https://github.com/editorconfig-checker/editorconfig-checker/commit/2a9dd32f6e2543ac331eadaadec23f8494d6e499))
* stop accepting latin1 files as utf-8. ([#598](https://github.com/editorconfig-checker/editorconfig-checker/issues/598))&lt;br&gt;Previously `charset=utf-8` was satisfied with files encoded as `latin1`. While most of the `latin1` range is identical to `utf-8`, not all is. If you request `utf-8` but have `latin1` encoded files expect these files to be reported as violations now. ([4d84a77](https://github.com/editorconfig-checker/editorconfig-checker/commit/4d84a778c96073290eb6130fbefdaa9c77b8c2aa))
* typo in config, `SpacesAftertabs` =&gt; `SpacesAfterTabs` ([#604](https://github.com/editorconfig-checker/editorconfig-checker/issues/604)) ([bbc3f03](https://github.com/editorconfig-checker/editorconfig-checker/commit/bbc3f035076dd4d1249baecafb29c8e10bf65a91))


### Miscellaneous Chores

* internalize our packages ([#619](https://github.com/editorconfig-checker/editorconfig-checker/issues/619))&lt;br&gt;It will no longer be possible to import our internal packages in your code. If you rely on one of our packages please let us know by opening an issue. ([d42bcb7](https://github.com/editorconfig-checker/editorconfig-checker/commit/d42bcb7af0ba6e633a662467d8137a2ce6244e83))
* rename ec to editorconfig-checker ([#371](https://github.com/editorconfig-checker/editorconfig-checker/issues/371)) ([0e3b27f](https://github.com/editorconfig-checker/editorconfig-checker/commit/0e3b27f7e298718620ad0e60b66e6afc4dc52bb9))


### Continuous Integration

* migrate to goreleaser dockers_v2. ([#617](https://github.com/editorconfig-checker/editorconfig-checker/issues/617))&lt;br&gt;This means we stop publishing the arch-suffixed images like `3.11.2-amd64` or `3.11.2-arm64v8`. All these architectures are still provided in the multiarch tag `3.11.2`. ([d4c1442](https://github.com/editorconfig-checker/editorconfig-checker/commit/d4c14421f81ad8099dbfd45ad0dd3b2141a2986d))

## [3.11.1](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.11.0...v3.11.1) (2026-08-08)


### Features

* **immutable-release:** tell goreleaser to use the existing draft release ([a8e6136](https://github.com/editorconfig-checker/editorconfig-checker/commit/a8e6136975cbcd66d1e09d2967a4b64178864e50))

## [3.11.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.10.0...v3.11.0) (2026-08-08)


### Features

* **immutable-release:** goreleaser should publish its release ([4c08f2c](https://github.com/editorconfig-checker/editorconfig-checker/commit/4c08f2ccd339734ff92f2f04d146cd91af02d225))

## [3.10.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.9.0...v3.10.0) (2026-08-07)


### Features

* **immutable-releases:** ensure that despite the release being a draft the tag is created ([912f4a9](https://github.com/editorconfig-checker/editorconfig-checker/commit/912f4a986b7da0b22cfa3a055cc24a355dee7cbc))
* **immutable-releases:** set release-please to create draft releases ([2d48c2e](https://github.com/editorconfig-checker/editorconfig-checker/commit/2d48c2ecae1743614cefa660c2796e14cefd7520))
* **immutable-release:** tell release-please to create draft releases ([a685b54](https://github.com/editorconfig-checker/editorconfig-checker/commit/a685b542509d0349ce6215adf6088a242fa93d84))

## [3.9.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.8.0...v3.9.0) (2026-07-31)


### Features

* enable immutable releases ([6865c06](https://github.com/editorconfig-checker/editorconfig-checker/commit/6865c0606d7099ff7b8da5a3e1cd5aced3195a6d))

## [3.8.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.7.0...v3.8.0) (2026-06-25)


### Features

* exclude .gpg files ([#571](https://github.com/editorconfig-checker/editorconfig-checker/issues/571)) ([e5b53f4](https://github.com/editorconfig-checker/editorconfig-checker/commit/e5b53f488f7e52a2665316e34500e65a8f3740d8))


### Bug Fixes

* anchor node_modules and target default excludes at path start ([#568](https://github.com/editorconfig-checker/editorconfig-checker/issues/568)) ([c0c39af](https://github.com/editorconfig-checker/editorconfig-checker/commit/c0c39af8af2f692a36716481bc89ab4ee68d03e9))
* honor -no-color for .ecrc deprecation warning ([#575](https://github.com/editorconfig-checker/editorconfig-checker/issues/575)) ([dbb0dbb](https://github.com/editorconfig-checker/editorconfig-checker/commit/dbb0dbb2b100fedc87aa292476c9b7bf029e688e))

## [3.7.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.6.1...v3.7.0) (2026-05-25)


### Features

* **files:** expand glob patterns in passed-file args ([#190](https://github.com/editorconfig-checker/editorconfig-checker/issues/190)) ([#558](https://github.com/editorconfig-checker/editorconfig-checker/issues/558)) ([4c0f326](https://github.com/editorconfig-checker/editorconfig-checker/commit/4c0f326cfa71fb0dd80c0c71b1844b2550ed799e))


### Bug Fixes

* **cli:** auto-enable no-color when output format is github-actions ([#557](https://github.com/editorconfig-checker/editorconfig-checker/issues/557)) ([9f4014c](https://github.com/editorconfig-checker/editorconfig-checker/commit/9f4014ce0944f601472e5cbfaec31f711890c780))
* detect binary files before decoding to prevent false text ([#550](https://github.com/editorconfig-checker/editorconfig-checker/issues/550)) ([f47b30c](https://github.com/editorconfig-checker/editorconfig-checker/commit/f47b30c96713107bc4fe0b7a05e79a293c4874dd))

## [3.6.1](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.6.0...v3.6.1) (2026-01-22)


### Bug Fixes

* empty charset on xlf files ([#527](https://github.com/editorconfig-checker/editorconfig-checker/issues/527)) ([ebaf1b9](https://github.com/editorconfig-checker/editorconfig-checker/commit/ebaf1b91a7b75bbd09f39cea7dee2aa72891b3c6))
* github actions workflow example in readme ([#528](https://github.com/editorconfig-checker/editorconfig-checker/issues/528)) ([1e564b2](https://github.com/editorconfig-checker/editorconfig-checker/commit/1e564b21ad9dce1bb242ee1acc8b8cec6083ad86))

## [3.6.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.5.0...v3.6.0) (2025-11-25)


### Features

* add Rust target/ dir to default excludes ([#507](https://github.com/editorconfig-checker/editorconfig-checker/issues/507)) ([1c7d477](https://github.com/editorconfig-checker/editorconfig-checker/commit/1c7d4776466484f320b77525a83c3be919c59e90))


### Bug Fixes

* support when charset is not set ([#506](https://github.com/editorconfig-checker/editorconfig-checker/issues/506)) ([85fcb6b](https://github.com/editorconfig-checker/editorconfig-checker/commit/85fcb6b6a30d392ee92746603ea4aea44e756766)), closes [#505](https://github.com/editorconfig-checker/editorconfig-checker/issues/505)

## [3.5.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.4.1...v3.5.0) (2025-11-18)


### Features

* support charset config file setting ([#457](https://github.com/editorconfig-checker/editorconfig-checker/issues/457)) ([f216ce5](https://github.com/editorconfig-checker/editorconfig-checker/commit/f216ce52132e5fbe1d8c7abdcccd6627b264e285))

## [3.4.1](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.4.0...v3.4.1) (2025-10-09)


### Performance Improvements

* process files concurrently ([#488](https://github.com/editorconfig-checker/editorconfig-checker/issues/488)) ([4f39fde](https://github.com/editorconfig-checker/editorconfig-checker/commit/4f39fdec59cc2d5e62ce9a419531b08541a7d552))

## [3.4.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.3.0...v3.4.0) (2025-08-10)


### Features

* add *~ (emacs backup files) to default excludes ([#483](https://github.com/editorconfig-checker/editorconfig-checker/issues/483)) ([bbd722f](https://github.com/editorconfig-checker/editorconfig-checker/commit/bbd722fc4b83a22db08fc65231694cb688890226)), closes [#482](https://github.com/editorconfig-checker/editorconfig-checker/issues/482)
* add go.work, and go.work.sum files to default excludes ([#468](https://github.com/editorconfig-checker/editorconfig-checker/issues/468)) ([05296a5](https://github.com/editorconfig-checker/editorconfig-checker/commit/05296a5b5aaa5f4413a52bacd33f8449bbe863e5))

## [3.3.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.2.1...v3.3.0) (2025-05-07)


### Features

* add `.jj` (Jujutsu) directory to default exclude list ([#458](https://github.com/editorconfig-checker/editorconfig-checker/issues/458)) ([ac903a0](https://github.com/editorconfig-checker/editorconfig-checker/commit/ac903a0a7f5506a80b3c5d2e76584b5e277b896a))
* update default paths to exclude ([#462](https://github.com/editorconfig-checker/editorconfig-checker/issues/462)) ([84c5c55](https://github.com/editorconfig-checker/editorconfig-checker/commit/84c5c5579e96a9601f1b0ce51fec66257ceb0b24))


### Bug Fixes

* skip correct number of errors when consolidating errors ([#464](https://github.com/editorconfig-checker/editorconfig-checker/issues/464)) ([8c695f5](https://github.com/editorconfig-checker/editorconfig-checker/commit/8c695f5ef82063d657796dfc0b58e35b022d4b93))

## [3.2.1](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.2.0...v3.2.1) (2025-03-15)


### Bug Fixes

* check for exclusion before MIME type ([#447](https://github.com/editorconfig-checker/editorconfig-checker/issues/447)) ([cd9976b](https://github.com/editorconfig-checker/editorconfig-checker/commit/cd9976ba25738a02a2130a7fc5e729ed9d6b7251))
* empty format in the config file should be treated as Default ([#448](https://github.com/editorconfig-checker/editorconfig-checker/issues/448)) ([f8799d0](https://github.com/editorconfig-checker/editorconfig-checker/commit/f8799d0915e6c7a3c82941c14b5bafcf472283cf)), closes [#430](https://github.com/editorconfig-checker/editorconfig-checker/issues/430)
* **test:** make TestGetRelativePath work under Darwin ([#445](https://github.com/editorconfig-checker/editorconfig-checker/issues/445)) ([d956561](https://github.com/editorconfig-checker/editorconfig-checker/commit/d95656138c991c47847015902c75f46aeccb8d06))
* **test:** support running our test suite under `-trimpath`, closes [#397](https://github.com/editorconfig-checker/editorconfig-checker/issues/397) ([#439](https://github.com/editorconfig-checker/editorconfig-checker/issues/439)) ([fc78406](https://github.com/editorconfig-checker/editorconfig-checker/commit/fc78406ae4d64dc63256c5b37db61b770bf5e436))
* **test:** we no longer need -ldflags at all ([#444](https://github.com/editorconfig-checker/editorconfig-checker/issues/444)) ([9ffcae2](https://github.com/editorconfig-checker/editorconfig-checker/commit/9ffcae2b7d984c6bf48fde83aaf55ab8962a927a))

## [3.2.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.1.2...v3.2.0) (2025-01-25)


### Features

* add support for env var NO_COLOR ([#429](https://github.com/editorconfig-checker/editorconfig-checker/issues/429)) ([9135f53](https://github.com/editorconfig-checker/editorconfig-checker/commit/9135f531e762ad4c02f4bf45f03888771773da56))
* only output "0 errors found" when verbose output is enabled ([#423](https://github.com/editorconfig-checker/editorconfig-checker/issues/423)) ([1d29a8b](https://github.com/editorconfig-checker/editorconfig-checker/commit/1d29a8b16b4cde8d46f80db29e60330c5bd16095))


### Bug Fixes

* improve default excludes ([#427](https://github.com/editorconfig-checker/editorconfig-checker/issues/427)) ([d0cbd25](https://github.com/editorconfig-checker/editorconfig-checker/commit/d0cbd250caa46a07994b6161ccf2bb4910571a23))

## [3.1.2](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.1.1...v3.1.2) (2025-01-10)


### Bug Fixes

* provide both .tar.gz as well as .zip archives ([#416](https://github.com/editorconfig-checker/editorconfig-checker/issues/416)) ([00e9890](https://github.com/editorconfig-checker/editorconfig-checker/commit/00e9890847982b2503ec3a11ff539bf2ac4c34c6)), closes [#415](https://github.com/editorconfig-checker/editorconfig-checker/issues/415)

## [3.1.1](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.1.0...v3.1.1) (2025-01-08)


### Bug Fixes

* dockerfile expected binary at /, not /usr/bin/ [#410](https://github.com/editorconfig-checker/editorconfig-checker/issues/410) ([#411](https://github.com/editorconfig-checker/editorconfig-checker/issues/411)) ([2c82197](https://github.com/editorconfig-checker/editorconfig-checker/commit/2c821979c0b3ea291f65ec813cae3fa265603528))

## [3.1.0](https://github.com/editorconfig-checker/editorconfig-checker/compare/v3.0.3...v3.1.0) (2025-01-06)


### Features

* add zip version when compressing all binaries ([#321](https://github.com/editorconfig-checker/editorconfig-checker/issues/321)) ([#362](https://github.com/editorconfig-checker/editorconfig-checker/issues/362)) ([f1bb625](https://github.com/editorconfig-checker/editorconfig-checker/commit/f1bb625f2553952d4d8c72e3f97d17417f0c1ef7))
* consolidate adjacent error messages ([#360](https://github.com/editorconfig-checker/editorconfig-checker/issues/360)) ([cf4ae1c](https://github.com/editorconfig-checker/editorconfig-checker/commit/cf4ae1ccede331b2aa1b115f1de5257737de7eef))
* editorconfig-checker-disable-next-line ([#363](https://github.com/editorconfig-checker/editorconfig-checker/issues/363)) ([6116ec6](https://github.com/editorconfig-checker/editorconfig-checker/commit/6116ec6685b33652e9e25def9b8897ed4b015c7d))
* provide Codeclimate compatible report fromat ([#367](https://github.com/editorconfig-checker/editorconfig-checker/issues/367)) ([282c315](https://github.com/editorconfig-checker/editorconfig-checker/commit/282c315bd1c48f49cc1328de36e2ba4433c50249))
* support `.editorconfig-checker.json` config ([#375](https://github.com/editorconfig-checker/editorconfig-checker/issues/375)) ([cb0039c](https://github.com/editorconfig-checker/editorconfig-checker/commit/cb0039cfe68a11139011bcffe84b8ff62b3209bb))


### Bug Fixes

* actually use the correct end marker ([#405](https://github.com/editorconfig-checker/editorconfig-checker/issues/405)) ([3c03499](https://github.com/editorconfig-checker/editorconfig-checker/commit/3c034994cba21db7babd33672a0d26184ff88255))
* add `.ecrc` deprecation warning ([#389](https://github.com/editorconfig-checker/editorconfig-checker/issues/389)) ([d33b81c](https://github.com/editorconfig-checker/editorconfig-checker/commit/d33b81cc71c2eb740dd3e1c00f07dbc430b89087))
* this release-please marker ([#403](https://github.com/editorconfig-checker/editorconfig-checker/issues/403)) ([617c6d4](https://github.com/editorconfig-checker/editorconfig-checker/commit/617c6d44b5a8668de16bf67038dd5930e01c074e))
* typo in config, `SpacesAftertabs` =&gt; `SpacesAfterTabs` ([#386](https://github.com/editorconfig-checker/editorconfig-checker/issues/386)) ([25e3542](https://github.com/editorconfig-checker/editorconfig-checker/commit/25e3542ee45b0bd5cbdd450ba8eebee6ad3bba43))
