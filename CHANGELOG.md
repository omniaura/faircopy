# [1.31.0](https://github.com/omniaura/faircopy/compare/v1.30.0...v1.31.0) (2026-12-23)


### Bug Fixes

* **html:** move to parse5 8.1.1 for a security advisory ([#60](https://github.com/omniaura/faircopy/issues/60)) ([440f301](https://github.com/omniaura/faircopy/commit/440f3019401de1b56d5e0f46b3f1ff908a8a7e62))


### Features

* **rules:** report text once when rules catch it for the same reason ([#59](https://github.com/omniaura/faircopy/issues/59)) ([3fa6871](https://github.com/omniaura/faircopy/commit/3fa68713241608caec50603011cc2881e1a08b52))


### Performance Improvements

* **cli:** lint large projects on every core ([#58](https://github.com/omniaura/faircopy/issues/58)) ([82fce93](https://github.com/omniaura/faircopy/commit/82fce93bdba864549edf5d6387f12f44a66fde1b))

# [1.30.0](https://github.com/omniaura/faircopy/compare/v1.29.0...v1.30.0) (2026-12-23)


### Features

* **cli:** add init, rules and explain, and per-file rules ([#57](https://github.com/omniaura/faircopy/issues/57)) ([81849e9](https://github.com/omniaura/faircopy/commit/81849e9a97d3c6c9a8e4b79b2710ade144f2d64c))

# [1.29.0](https://github.com/omniaura/faircopy/compare/v1.28.2...v1.29.0) (2026-12-23)


### Features

* **cli:** name files in JSON, show every finding on GitHub, and add SARIF ([#56](https://github.com/omniaura/faircopy/issues/56)) ([5780e7a](https://github.com/omniaura/faircopy/commit/5780e7a5dd643a67bf0f7dea99a86501912c57f1))
* **react,solid:** read text inside conditions, lists and props ([#54](https://github.com/omniaura/faircopy/issues/54)) ([130c864](https://github.com/omniaura/faircopy/commit/130c8647ebd7e046416404a1bd74cc9e0240037b))
* **rules:** leave everyday phrases alone, and allow a phrase on any rule ([#55](https://github.com/omniaura/faircopy/issues/55)) ([da569a4](https://github.com/omniaura/faircopy/commit/da569a4a7dc630ba514db38e57ac95592bc99302))

## [1.28.2](https://github.com/omniaura/faircopy/compare/v1.28.1...v1.28.2) (2026-12-23)


### Performance Improvements

* parse each passage once instead of once per rule ([#53](https://github.com/omniaura/faircopy/issues/53)) ([b60424f](https://github.com/omniaura/faircopy/commit/b60424f630950c260436607413137fdaf674b221))

## [1.28.1](https://github.com/omniaura/faircopy/compare/v1.28.0...v1.28.1) (2026-12-23)


### Bug Fixes

* **core:** report a phrase once when two packs share a rule id ([#52](https://github.com/omniaura/faircopy/issues/52)) ([c1ae764](https://github.com/omniaura/faircopy/commit/c1ae764231056de653098de01200b9b07b2400d8))

# [1.28.0](https://github.com/omniaura/faircopy/compare/v1.27.3...v1.28.0) (2026-12-06)


### Features

* **go:** bring Go engine to 1:1 parity with JS rules, adapters, core, and voice profiles ([#51](https://github.com/omniaura/faircopy/issues/51)) ([e18bf6f](https://github.com/omniaura/faircopy/commit/e18bf6fe1c7cc8a8f0fdfe6dff188b55ff86f18a))

## [1.27.3](https://github.com/omniaura/faircopy/compare/v1.27.2...v1.27.3) (2026-11-07)


### Bug Fixes

* **rules-nlp:** skip possessive determiners in noun strings and add a fixture corpus ([#50](https://github.com/omniaura/faircopy/issues/50)) ([052d178](https://github.com/omniaura/faircopy/commit/052d178ec562a4083c84ce0eeee914e37a98ef1c)), closes [#17](https://github.com/omniaura/faircopy/issues/17) [#17](https://github.com/omniaura/faircopy/issues/17)

## [1.27.2](https://github.com/omniaura/faircopy/compare/v1.27.1...v1.27.2) (2026-11-07)


### Bug Fixes

* **rules:** stop noun strings at clause boundaries and compare rounded grades ([#49](https://github.com/omniaura/faircopy/issues/49)) ([c8fe203](https://github.com/omniaura/faircopy/commit/c8fe2037a0990570f21148c279175d7ecdd07132)), closes [#43](https://github.com/omniaura/faircopy/issues/43) [#44](https://github.com/omniaura/faircopy/issues/44) [#43](https://github.com/omniaura/faircopy/issues/43) [#44](https://github.com/omniaura/faircopy/issues/44)

## [1.27.1](https://github.com/omniaura/faircopy/compare/v1.27.0...v1.27.1) (2026-11-07)


### Bug Fixes

* **rules-nlp:** count each no-n-things match on its own clone [DITTO-2120] ([#47](https://github.com/omniaura/faircopy/issues/47)) ([0d7e244](https://github.com/omniaura/faircopy/commit/0d7e244dc1b19f615023035ed5175e07b2c2b640))

# [1.27.0](https://github.com/omniaura/faircopy/compare/v1.26.0...v1.27.0) (2026-11-03)


### Features

* **chat:** review drafts by writing context with one preset registry [DITTO-1422] ([#45](https://github.com/omniaura/faircopy/issues/45)) ([7d23673](https://github.com/omniaura/faircopy/commit/7d236733ad9f6101573b6cfd8e81ef4dfb467e77))

# [1.26.0](https://github.com/omniaura/faircopy/compare/v1.25.0...v1.26.0) (2026-10-21)


### Features

* **chat:** add a review API server and voice profiles ([#42](https://github.com/omniaura/faircopy/issues/42)) ([4d94767](https://github.com/omniaura/faircopy/commit/4d94767e25c73bf77cc642c721d28080c310d903))
* **chat:** add informal profile and embedded review contract ([#41](https://github.com/omniaura/faircopy/issues/41)) ([eef6e14](https://github.com/omniaura/faircopy/commit/eef6e14fcf2bc24a2642be0f5076e02800dc064d))

# [1.25.0](https://github.com/omniaura/faircopy/compare/v1.24.1...v1.25.0) (2026-10-19)


### Features

* lint Markdown and HTML prose with explicit coverage ([#40](https://github.com/omniaura/faircopy/issues/40)) ([071228d](https://github.com/omniaura/faircopy/commit/071228d2bb3290fffd0ff82e98a019f804fae720))

## [1.24.1](https://github.com/omniaura/faircopy/compare/v1.24.0...v1.24.1) (2026-10-18)


### Bug Fixes

* **release:** preflight npm trusted publishing and make lockstep releases resumable ([#37](https://github.com/omniaura/faircopy/issues/37)) ([f66b03e](https://github.com/omniaura/faircopy/commit/f66b03e009704b4f7648bc85288d48a2e53f1afc)), closes [#30](https://github.com/omniaura/faircopy/issues/30)

# [1.24.0](https://github.com/omniaura/faircopy/compare/v1.23.0...v1.24.0) (2026-10-18)


### Features

* **rules-default:** flag standalone importance announcements ([#39](https://github.com/omniaura/faircopy/issues/39)) ([cb369e0](https://github.com/omniaura/faircopy/commit/cb369e0b1632eb917f9634387de13039dc831ecf))

# [1.23.0](https://github.com/omniaura/faircopy/compare/v1.22.0...v1.23.0) (2026-09-22)


### Features

* **go:** add configurable Go message adapter ([#28](https://github.com/omniaura/faircopy/issues/28)) ([b5e75d1](https://github.com/omniaura/faircopy/commit/b5e75d1c475dd022b638da0128efb0f580479330))

# [1.22.0](https://github.com/omniaura/faircopy/compare/v1.21.1...v1.22.0) (2026-09-22)


### Features

* **templ:** add Go template adapter ([#25](https://github.com/omniaura/faircopy/issues/25)) ([c7bc4b6](https://github.com/omniaura/faircopy/commit/c7bc4b68ba20b1a002c5e12223a0dce8a0942aae))

## [1.21.1](https://github.com/omniaura/faircopy/compare/v1.21.0...v1.21.1) (2026-09-15)


### Bug Fixes

* **release:** retry the post-publish registry check through CDN propagation ([#27](https://github.com/omniaura/faircopy/issues/27)) ([c583513](https://github.com/omniaura/faircopy/commit/c583513dec857c6a62297f8fe280e2425a3611c1))

# [1.21.0](https://github.com/omniaura/faircopy/compare/v1.20.0...v1.21.0) (2026-09-14)


### Features

* **rules-nlp:** add no-n-things rule for the counted placeholder tell ([#26](https://github.com/omniaura/faircopy/issues/26)) ([7a086c7](https://github.com/omniaura/faircopy/commit/7a086c79ed66fa6b4b17eca4fdb4062e77ae1726))

# [1.20.0](https://github.com/omniaura/faircopy/compare/v1.19.0...v1.20.0) (2026-08-31)


### Features

* **rules-nlp:** add no-weak-verbs rule ([2102a85](https://github.com/omniaura/faircopy/commit/2102a854eab091c266e74bccbc8dc9b6711b39b9))

# [1.19.0](https://github.com/omniaura/faircopy/compare/v1.18.1...v1.19.0) (2026-08-25)


### Features

* **rules-nlp:** add no-noun-strings rule ([bd17a6e](https://github.com/omniaura/faircopy/commit/bd17a6e6ced311d32003ae609b03e2590a149ec7))

## [1.18.1](https://github.com/omniaura/faircopy/compare/v1.18.0...v1.18.1) (2026-08-22)


### Bug Fixes

* **no-non-inclusive-language:** default multi-word phrases to exact matching ([4e43044](https://github.com/omniaura/faircopy/commit/4e430447b920b2a32ecc636a51e4f94347b615ff))

# [1.18.0](https://github.com/omniaura/faircopy/compare/v1.17.0...v1.18.0) (2026-08-22)


### Features

* **rules-nlp:** add no-llm-speak rule ([3f10cf4](https://github.com/omniaura/faircopy/commit/3f10cf40a0a647c8039c9673798b54375ead9af7))

# [1.17.0](https://github.com/omniaura/faircopy/compare/v1.16.0...v1.17.0) (2026-08-20)


### Features

* **rules-nlp:** add no-non-inclusive-language-nlp rule ([d948725](https://github.com/omniaura/faircopy/commit/d94872563de79f1b181e3e564776edbe4807ea3b))

# [1.16.0](https://github.com/omniaura/faircopy/compare/v1.15.0...v1.16.0) (2026-08-19)


### Features

* **rules-default:** add no-cliches rule ([36c3852](https://github.com/omniaura/faircopy/commit/36c3852f979e8c4b77022f6833649d6ea9bad2a1))
* **rules-default:** add no-complex-sentences readability rule ([ae78cc1](https://github.com/omniaura/faircopy/commit/ae78cc125ce559de196e37be19ef335da2a5fe60))
* **rules-default:** add no-filler-words lint rule ([8118c55](https://github.com/omniaura/faircopy/commit/8118c55ece6b5e8ea44149437dbda25b8bf560f3)), closes [#1](https://github.com/omniaura/faircopy/issues/1)
* **rules-default:** add no-non-inclusive-language rule ([99d97a9](https://github.com/omniaura/faircopy/commit/99d97a9948823117da3eaa5d2822bf73da5885fe))
* **rules-default:** add no-passive-voice lint rule ([5ff7ad1](https://github.com/omniaura/faircopy/commit/5ff7ad1a1f0c69b818ff5308a4be975268dc2c4a))
* **rules-default:** add no-redundant-phrases rule ([419f9a7](https://github.com/omniaura/faircopy/commit/419f9a79304d6ce7f7bc9c9f1e0fdb1e89ae5611))
* **rules-default:** add no-repetitive-sentence-startings rule ([063c048](https://github.com/omniaura/faircopy/commit/063c048e8e5f2ad08373e93db53be42bb507bf59))
* **rules-nlp:** add no-absolute-intensifiers rule ([92f2b56](https://github.com/omniaura/faircopy/commit/92f2b560c030b7cbe8f775c933d543705d2229ce))
* **rules-nlp:** add no-adverb-overuse rule ([0a674a1](https://github.com/omniaura/faircopy/commit/0a674a1cd4cf843b7a72e7619376f8e199b0aa1b))
* **rules-nlp:** add no-adverb-overuse rule with tests and docs ([af8a211](https://github.com/omniaura/faircopy/commit/af8a2111a95d7e103f8f1fe0ca8dbacc45b6659d))
* **rules-nlp:** add no-complex-readability rule ([72ca06d](https://github.com/omniaura/faircopy/commit/72ca06de211ac7017ee2a674371d8bca1a9d26bb))
* **rules-nlp:** add no-overly-complex-sentences rule ([0b6de15](https://github.com/omniaura/faircopy/commit/0b6de152aa1250b8528c71d2d9e0555bcab6e09e))
* **rules-nlp:** add no-overused-adverbs rule ([4b4e113](https://github.com/omniaura/faircopy/commit/4b4e11387887b16b67d008f647602d1945b625ae))
* **rules-nlp:** add no-vague-comparatives and no-qualifier-creep rules ([94c7a93](https://github.com/omniaura/faircopy/commit/94c7a93ce1dfc4b181d4a42089d9db0f0be80854))
* **rules-nlp:** add sentence-complexity rule ([c3017b3](https://github.com/omniaura/faircopy/commit/c3017b3de8d53d91c404a99a4bfe602aebb79c11)), closes [#sentence-complexity](https://github.com/omniaura/faircopy/issues/sentence-complexity)

# [1.15.0](https://github.com/omniaura/faircopy/compare/v1.14.0...v1.15.0) (2026-07-12)


### Features

* **core:** add ignore comment directives ([#24](https://github.com/omniaura/faircopy/issues/24)) ([dc4c686](https://github.com/omniaura/faircopy/commit/dc4c686b2474de0f3608875b3606403e05434265))

# [1.14.0](https://github.com/omniaura/faircopy/compare/v1.13.0...v1.14.0) (2026-05-11)


### Features

* **rules-nlp:** add no-superlative-claims rule ([#23](https://github.com/omniaura/faircopy/issues/23)) ([770ce91](https://github.com/omniaura/faircopy/commit/770ce919ce6edd85ef72300beb50e57e0565fd6f))

# [1.13.0](https://github.com/omniaura/faircopy/compare/v1.12.0...v1.13.0) (2026-05-11)


### Features

* **rules-nlp:** add no-future-promises rule ([#22](https://github.com/omniaura/faircopy/issues/22)) ([c8a2550](https://github.com/omniaura/faircopy/commit/c8a2550c9b280b449c313698054bb7dd8b2a7125))

# [1.12.0](https://github.com/omniaura/faircopy/compare/v1.11.0...v1.12.0) (2026-05-11)


### Features

* **rules-nlp:** add no-jargon rule ([#21](https://github.com/omniaura/faircopy/issues/21)) ([4bbe834](https://github.com/omniaura/faircopy/commit/4bbe8340fd76e475264c01cb4a7771876d852f51))

# [1.11.0](https://github.com/omniaura/faircopy/compare/v1.10.0...v1.11.0) (2026-05-10)


### Features

* **rules-nlp:** add meaningless modifier rule ([#19](https://github.com/omniaura/faircopy/issues/19)) ([c4b4f36](https://github.com/omniaura/faircopy/commit/c4b4f3601bd6109f5d5ddfe548e85fd03e5e8ae0))

# [1.10.0](https://github.com/omniaura/faircopy/compare/v1.9.0...v1.10.0) (2026-05-10)


### Features

* **rules-nlp:** add vague quantifier rule ([#18](https://github.com/omniaura/faircopy/issues/18)) ([872c99f](https://github.com/omniaura/faircopy/commit/872c99f57f77fb088bcf6197dffbb70926d31eab))

# [1.9.0](https://github.com/omniaura/faircopy/compare/v1.8.0...v1.9.0) (2026-05-10)


### Features

* **rules-nlp:** flag hedge words ([#13](https://github.com/omniaura/faircopy/issues/13)) ([0fbc63c](https://github.com/omniaura/faircopy/commit/0fbc63c70973919918c94f29cabfb30a71cf24e4))

# [1.8.0](https://github.com/omniaura/faircopy/compare/v1.7.0...v1.8.0) (2026-05-10)


### Features

* **rules-nlp:** add pronoun and buzzword rules ([#11](https://github.com/omniaura/faircopy/issues/11)) ([1f5b0c9](https://github.com/omniaura/faircopy/commit/1f5b0c9e435e2b94411fb72182b0b9e8f8d57865))

# [1.7.0](https://github.com/omniaura/faircopy/compare/v1.6.0...v1.7.0) (2026-05-10)


### Features

* **rules-nlp:** flag redundant fixed phrases ([#12](https://github.com/omniaura/faircopy/issues/12)) ([2749462](https://github.com/omniaura/faircopy/commit/27494625885b781b32fd40aa0b51d9262d074277))

# [1.6.0](https://github.com/omniaura/faircopy/compare/v1.5.0...v1.6.0) (2026-05-10)


### Features

* add expletive opener NLP rule ([#10](https://github.com/omniaura/faircopy/issues/10)) ([07023de](https://github.com/omniaura/faircopy/commit/07023dec228cab611e9e80c8db1a3ffd34fb5ef0))

# [1.5.0](https://github.com/omniaura/faircopy/compare/v1.4.0...v1.5.0) (2026-05-03)


### Features

* **rules-nlp:** flag empty transformation claims ([#9](https://github.com/omniaura/faircopy/issues/9)) ([c798ecf](https://github.com/omniaura/faircopy/commit/c798ecf8e12da92ef033f84420e280fadae1068b))

# [1.4.0](https://github.com/omniaura/faircopy/compare/v1.3.0...v1.4.0) (2026-04-27)


### Features

* Add optional NLP ruleset with bare rule IDs ([#8](https://github.com/omniaura/faircopy/issues/8)) ([ff249ca](https://github.com/omniaura/faircopy/commit/ff249ca9483aacece3d3b443037cdf9d1b994884))

# [1.3.0](https://github.com/omniaura/faircopy/compare/v1.2.1...v1.3.0) (2026-04-27)


### Features

* add nlp copy rules ([#6](https://github.com/omniaura/faircopy/issues/6)) ([90fb076](https://github.com/omniaura/faircopy/commit/90fb076c98fe8ba412cbfe0bfa4851e4311c9257))

## [1.2.1](https://github.com/omniaura/faircopy/compare/v1.2.0...v1.2.1) (2026-04-27)


### Bug Fixes

* trigger release ([52067de](https://github.com/omniaura/faircopy/commit/52067dee0d155fd76147208ce696a24f45371bc2))

# [1.2.0](https://github.com/omniaura/faircopy/compare/v1.1.1...v1.2.0) (2026-04-24)


### Features

* add agent compact reporting ([#3](https://github.com/omniaura/faircopy/issues/3)) ([688fc25](https://github.com/omniaura/faircopy/commit/688fc25e782e185785e9efd5faa6c1f9c8f18bdf))

## [1.1.1](https://github.com/omniaura/faircopy/compare/v1.1.0...v1.1.1) (2026-04-23)


### Bug Fixes

* trigger release to publish all packages via trusted publisher ([aa75154](https://github.com/omniaura/faircopy/commit/aa75154477fc4ef43ab3f470c1ecdefd74a50fe3))

# [1.1.0](https://github.com/omniaura/faircopy/compare/v1.0.6...v1.1.0) (2026-04-23)


### Features

* add @faircopy/react and @faircopy/solid adapters ([3e711a4](https://github.com/omniaura/faircopy/commit/3e711a48cfd6b64ea2dcab49954c06f59f13f42f))

## [1.0.6](https://github.com/omniaura/faircopy/compare/v1.0.5...v1.0.6) (2026-04-23)


### Bug Fixes

* add repository.url to packages missing it for npm provenance ([029ffad](https://github.com/omniaura/faircopy/commit/029ffad970b43009e538645040bacb45f366e6fd))

## [1.0.5](https://github.com/omniaura/faircopy/compare/v1.0.4...v1.0.5) (2026-04-23)


### Bug Fixes

* upgrade npm to 11.5.1+ for OIDC trusted publishing support ([3826ef5](https://github.com/omniaura/faircopy/commit/3826ef53addbdc661baa32a98db48f950a4dad90))
* use Node 24 which ships with npm 11 for OIDC trusted publishing ([5540d3a](https://github.com/omniaura/faircopy/commit/5540d3a4cfe7e08a7be71a25bce41b357ebf8a61))

## [1.0.4](https://github.com/omniaura/faircopy/compare/v1.0.3...v1.0.4) (2026-04-23)


### Bug Fixes

* use npm publish per-package for OIDC trusted publisher support ([78c0916](https://github.com/omniaura/faircopy/commit/78c0916f93bf9564db466976cafc62427df5e337))

## [1.0.3](https://github.com/omniaura/faircopy/compare/v1.0.2...v1.0.3) (2026-04-23)


### Bug Fixes

* remove NPM_TOKEN, use OIDC trusted publishing like solid-grab ([0e8bb8c](https://github.com/omniaura/faircopy/commit/0e8bb8c8bb6d74f2aa60d0098fd9fe83999f7248))

## [1.0.2](https://github.com/omniaura/faircopy/compare/v1.0.1...v1.0.2) (2026-04-23)


### Bug Fixes

* add NPM_TOKEN auth to publish step ([2c8731a](https://github.com/omniaura/faircopy/commit/2c8731ab628914c1704e374ead47fe9d7bb377a5))

## [1.0.1](https://github.com/omniaura/faircopy/compare/v1.0.0...v1.0.1) (2026-04-23)


### Bug Fixes

* bump all workspace packages in release prepareCmd ([3c84a4b](https://github.com/omniaura/faircopy/commit/3c84a4b6fae4579aa3f06f726a8971fead20f9a9))
* remove glob dep from bump script, use fs.readdirSync ([2a8dce7](https://github.com/omniaura/faircopy/commit/2a8dce7012b03fb9d8d91cde165292e2e4a8fce4))
* use node script to bump workspace package versions for release ([ce574eb](https://github.com/omniaura/faircopy/commit/ce574ebd29cba8833672001735be65180a3cfcc1))

# 1.0.0 (2026-04-23)


### Bug Fixes

* drop bun from CI, use npx for semantic-release ([c0ceeee](https://github.com/omniaura/faircopy/commit/c0ceeeea63ad1730309e78986745d03873a2dbd0))
* install bun before pnpm test in CI and Release workflows ([2b6dea5](https://github.com/omniaura/faircopy/commit/2b6dea56f30b1e924e2f0165acf92eeae18b5e4b))
* resolve user project node_modules when loading config ([2f52648](https://github.com/omniaura/faircopy/commit/2f526480881b1839bfc003ff7d323634b6624791))
* update pnpm lockfile for faircopy workspace deps ([cf7b09f](https://github.com/omniaura/faircopy/commit/cf7b09f7a8d1a08d1f4ac0ee7f77ad4180942064))


### Features

* add READMEs, faircopy meta-package, and ./cli export ([6fd777e](https://github.com/omniaura/faircopy/commit/6fd777ef00529d97fa3fc25d190114b8f31e16ba))
* M1 — three rules, Astro adapter, defineConfig ([1b00b1a](https://github.com/omniaura/faircopy/commit/1b00b1a04479a6cbf0cf1dfe2440db450959c6f5))
* M2 — Claude Code stop hook + agent skill plugin ([2b36ce2](https://github.com/omniaura/faircopy/commit/2b36ce2429c9db89012511b1bbeb20952813a4c4))
* scaffold faircopy monorepo (M0) ([0010d17](https://github.com/omniaura/faircopy/commit/0010d179e35d65a8c1b9ca7d22718250100ac91b))
