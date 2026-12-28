# Changelog

## [6.6.5](https://github.com/trycourier/courier-cli/compare/v6.6.4...v6.6.5) (2026-12-28)


### Documentation

* **api:** remove the provider title from the API reference ([#200](https://github.com/trycourier/courier-cli/issues/200)) ([9d7d70f](https://github.com/trycourier/courier-cli/commit/9d7d70fffba1d54e150de599efe41b4655b2a11a))

## [6.6.4](https://github.com/trycourier/courier-cli/compare/v6.6.3...v6.6.4) (2026-12-28)


### Chores

* **api:** regenerate SDK ([#198](https://github.com/trycourier/courier-cli/issues/198)) ([640f135](https://github.com/trycourier/courier-cli/commit/640f13595a20ee2e05f777c0167b19b8988e4b4c))

## [6.6.3](https://github.com/trycourier/courier-cli/compare/v6.6.2...v6.6.3) (2026-12-18)


### Documentation

* **api:** list GPT-6.3 Astra in JourneyAINode model ids [C-23640] ([#195](https://github.com/trycourier/courier-cli/issues/195)) ([87de683](https://github.com/trycourier/courier-cli/commit/87de68344111f07063d1f7649bd1225c850c93f4))
* fix Go install path, CLI flag examples, and Node requirement ([#197](https://github.com/trycourier/courier-cli/issues/197)) ([2a5a494](https://github.com/trycourier/courier-cli/commit/2a5a494450572c187bd87025e10294e7673bfec1))

## [6.6.2](https://github.com/trycourier/courier-cli/compare/v6.6.1...v6.6.2) (2026-12-15)


### Bug Fixes

* **api:** document the 409 when another save changed the draft [C-23367] ([#193](https://github.com/trycourier/courier-cli/issues/193)) ([681c05b](https://github.com/trycourier/courier-cli/commit/681c05b7548c3d844781e308129b6e7ec6d36f47))

## [6.6.1](https://github.com/trycourier/courier-cli/compare/v6.6.0...v6.6.1) (2026-12-11)


### Documentation

* **api:** describe Handlebars variables by content scope on Elemental fields ([#191](https://github.com/trycourier/courier-cli/issues/191)) ([60896cc](https://github.com/trycourier/courier-cli/commit/60896ccc539e8802897f8bdfa400f893ca8461cc))

## [6.6.0](https://github.com/trycourier/courier-cli/compare/v6.5.2...v6.6.0) (2026-12-10)


### Features

* **api:** add background_color to Elemental text runs ([#189](https://github.com/trycourier/courier-cli/issues/189)) ([144c29a](https://github.com/trycourier/courier-cli/commit/144c29a9bec32ecceaa853443fb2ea933df9aad3))

## [6.5.2](https://github.com/trycourier/courier-cli/compare/v6.5.1...v6.5.2) (2026-12-08)


### Bug Fixes

* **api:** accept full alignment on text elements ([#188](https://github.com/trycourier/courier-cli/issues/188)) ([896b84e](https://github.com/trycourier/courier-cli/commit/896b84eea1afdc73c3f55ab66914da4a1a422b2d))
* **api:** match text element fields and list limits to what the API accepts ([#186](https://github.com/trycourier/courier-cli/issues/186)) ([b084d9a](https://github.com/trycourier/courier-cli/commit/b084d9ab7af000d07173f9e94a59b12ed89f708d))

## [6.5.1](https://github.com/trycourier/courier-cli/compare/v6.5.0...v6.5.1) (2026-12-07)


### Bug Fixes

* **api:** require type on every Elemental node in requests ([#184](https://github.com/trycourier/courier-cli/issues/184)) ([d484578](https://github.com/trycourier/courier-cli/commit/d4845789174e127ec9163fd6130e8849f95d2275))


### Documentation

* **api:** correct wait_period and x-idempotency-expiration descriptions ([#185](https://github.com/trycourier/courier-cli/issues/185)) ([af7d7ec](https://github.com/trycourier/courier-cli/commit/af7d7ec205364804c20a66126e19e82fac9f641b))
* **api:** re-adding a list subscriber keeps their preferences ([#182](https://github.com/trycourier/courier-cli/issues/182)) ([7254594](https://github.com/trycourier/courier-cli/commit/72545945ea9a52a1fb47378bbc48981efb76110f))

## [6.5.0](https://github.com/trycourier/courier-cli/compare/v6.4.3...v6.5.0) (2026-12-07)


### Features

* **api:** accept automation step conditions, Elemental text runs, typed audience values and JSON Patch values ([#181](https://github.com/trycourier/courier-cli/issues/181)) ([a8cb9e0](https://github.com/trycourier/courier-cli/commit/a8cb9e0c3d4d06a75779af33c503c88f464b69a9))


### Bug Fixes

* **agent-tools:** keep slash ids in one path segment, drop null and empty query values, refuse misplaced arguments ([#177](https://github.com/trycourier/courier-cli/issues/177)) ([1596707](https://github.com/trycourier/courier-cli/commit/1596707cd1d053dfa0b3fd09ff76f91e65d88418))
* **api:** drop `if` from ElementalMetaNode [C-23114] ([#179](https://github.com/trycourier/courier-cli/issues/179)) ([a6d1262](https://github.com/trycourier/courier-cli/commit/a6d126256b335009ea1c1fcb9948b3e63d229175))
* **api:** tenant template published_at is null for a never-published draft [C-23174] ([#180](https://github.com/trycourier/courier-cli/issues/180)) ([33dcf60](https://github.com/trycourier/courier-cli/commit/33dcf60c6948e27ff8b7eefaf8683723a5da613f))

## [6.4.3](https://github.com/trycourier/courier-cli/compare/v6.4.2...v6.4.3) (2026-12-03)


### Bug Fixes

* **api:** metrics take lookback or start/end, not both, and lookback has no default ([#176](https://github.com/trycourier/courier-cli/issues/176)) ([bcb42c3](https://github.com/trycourier/courier-cli/commit/bcb42c3ff30b5c0cc24fc940197ce3a8c666f7d9))


### Chores

* **api:** regenerate SDK ([#174](https://github.com/trycourier/courier-cli/issues/174)) ([aaa66ab](https://github.com/trycourier/courier-cli/commit/aaa66abfaa9b0d8b87766aa67fdd494cf1327842))

## [6.4.2](https://github.com/trycourier/courier-cli/compare/v6.4.1...v6.4.2) (2026-12-03)


### Chores

* **api:** regenerate SDK ([#169](https://github.com/trycourier/courier-cli/issues/169)) ([8480ce4](https://github.com/trycourier/courier-cli/commit/8480ce4db4f69bf2fc16490cbe533f4253b75437))


### Documentation

* **api:** say profile preferences are the legacy store and a replace keeps them [C-22760] ([#172](https://github.com/trycourier/courier-cli/issues/172)) ([fe0af93](https://github.com/trycourier/courier-cli/commit/fe0af93a65a6ac672ea8d5fe133eee070361ea2f))
* **api:** say replaces start from the draft and rollbacks replace it; real tenant template versions [C-22756] ([#171](https://github.com/trycourier/courier-cli/issues/171)) ([9a13b87](https://github.com/trycourier/courier-cli/commit/9a13b872c3247e2ff4f60a3bd523d08fbde8cf29))
* **api:** say template name and tags aren't versioned, and tenant template reads report v0 [C-22756] ([#173](https://github.com/trycourier/courier-cli/issues/173)) ([ee476f4](https://github.com/trycourier/courier-cli/commit/ee476f45bdec7333fc5866341238bd60053451a3))

## [6.4.1](https://github.com/trycourier/courier-cli/compare/v6.4.0...v6.4.1) (2026-12-03)


### Bug Fixes

* **api:** say journey versions come back in one page, with the journey's created time ([#167](https://github.com/trycourier/courier-cli/issues/167)) ([2962999](https://github.com/trycourier/courier-cli/commit/2962999d80de09d7e75309b0f49cfbbfb4c41cb8))

## [6.4.0](https://github.com/trycourier/courier-cli/compare/v6.3.0...v6.4.0) (2026-12-03)


### Features

* **api:** journey template versions, optional recipient _type, accurate descriptions ([#165](https://github.com/trycourier/courier-cli/issues/165)) ([bae20f5](https://github.com/trycourier/courier-cli/commit/bae20f519206b3de8616b0554c6788155ff1f8dd))


### Bug Fixes

* **api:** content replace requires version ([#166](https://github.com/trycourier/courier-cli/issues/166)) ([9d2912a](https://github.com/trycourier/courier-cli/commit/9d2912ad3b2772ccc2fceaa83c3a114c6ee58061))
* **api:** correct request shapes the MCP end-to-end run found ([#164](https://github.com/trycourier/courier-cli/issues/164)) ([299a5cc](https://github.com/trycourier/courier-cli/commit/299a5ccde9c6984dbd09e7158b09f14b44666320))
* **api:** say what deleting a provider does to routing strategies ([#286](https://github.com/trycourier/courier-cli/issues/286)) ([#163](https://github.com/trycourier/courier-cli/issues/163)) ([241471d](https://github.com/trycourier/courier-cli/commit/241471da11922a10033ad996e880c377449af92f))


### Chores

* **api:** regenerate SDK ([#161](https://github.com/trycourier/courier-cli/issues/161)) ([ae0e2a0](https://github.com/trycourier/courier-cli/commit/ae0e2a04e0d17c21ddb7156feae239f25fb64533))

## [6.3.0](https://github.com/trycourier/courier-cli/compare/v6.2.0...v6.3.0) (2026-11-24)


### Features

* **api:** remove `scope` from v2 notification, journey and broadcast template content ([#159](https://github.com/trycourier/courier-cli/issues/159)) ([42a0bfe](https://github.com/trycourier/courier-cli/commit/42a0bfe8fffd3766e29227eefa7270e7cb8c5b9b))

## [6.2.0](https://github.com/trycourier/courier-cli/compare/v6.1.0...v6.2.0) (2026-11-23)


### Features

* **api:** document `scope` on Elemental content [C-23066] ([#158](https://github.com/trycourier/courier-cli/issues/158)) ([f176219](https://github.com/trycourier/courier-cli/commit/f1762195d50ecb3affb569412576a73eeec70252))


### Chores

* add context7.json to claim the Context7 library ([#156](https://github.com/trycourier/courier-cli/issues/156)) ([3b721fa](https://github.com/trycourier/courier-cli/commit/3b721faaf10a734df2f2b117fa87c4b67b0f3ab2))

## [6.1.0](https://github.com/trycourier/courier-cli/compare/v6.0.1...v6.1.0) (2026-11-19)


### Features

* **api:** add POST /feedback for agent and tool feedback [C-22903] ([#155](https://github.com/trycourier/courier-cli/issues/155)) ([daa3938](https://github.com/trycourier/courier-cli/commit/daa3938299e0fd4bbdc27ad559d436bec35792af))


### Documentation

* **api:** list GPT-6.2 Astra and Sol as JourneyAINode models [C-22881] ([#153](https://github.com/trycourier/courier-cli/issues/153)) ([1b6c48d](https://github.com/trycourier/courier-cli/commit/1b6c48d135b3b3941ed5bba706ef114f0ac971a1))

## [6.0.1](https://github.com/trycourier/courier-cli/compare/v6.0.0...v6.0.1) (2026-11-17)


### Chores

* **api:** regenerate SDK ([#151](https://github.com/trycourier/courier-cli/issues/151)) ([6971e3d](https://github.com/trycourier/courier-cli/commit/6971e3dfab65f3c6917550da3eff9cc74745b796))


### Documentation

* **api:** add gpt-6.1-terra to AI node model ids [C-22053] ([#149](https://github.com/trycourier/courier-cli/issues/149)) ([50ccfad](https://github.com/trycourier/courier-cli/commit/50ccfadfacfd2c129d16affc6aea03e8391c0f9a))
* **api:** list Claude Fable 5.2 as a JourneyAINode model [C-22567] ([#152](https://github.com/trycourier/courier-cli/issues/152)) ([e44e9d8](https://github.com/trycourier/courier-cli/commit/e44e9d8a5cd0cff3fbc101a2ac9aeed8484c628f))

## [6.0.0](https://github.com/trycourier/courier-cli/compare/v5.13.0...v6.0.0) (2026-10-29)


### ⚠ BREAKING CHANGES

* **api:** PATCH /providers/{id} takes JSON Patch operations [C-22022] ([#147](https://github.com/trycourier/courier-cli/issues/147))

### Features

* **api:** PATCH /providers/{id} takes JSON Patch operations [C-22022] ([#147](https://github.com/trycourier/courier-cli/issues/147)) ([23449e3](https://github.com/trycourier/courier-cli/commit/23449e34ae49346cfc66ddea3787b8e173ee769e))

## [5.13.0](https://github.com/trycourier/courier-cli/compare/v5.12.0...v5.13.0) (2026-10-23)


### Features

* **api:** journey run steps return error and skip_reason ([#144](https://github.com/trycourier/courier-cli/issues/144)) ([2ca0f33](https://github.com/trycourier/courier-cli/commit/2ca0f33e90e25f044b3667bbc761dc18dbae8b17))


### Chores

* **api:** regenerate SDK ([#146](https://github.com/trycourier/courier-cli/issues/146)) ([10966b7](https://github.com/trycourier/courier-cli/commit/10966b785fde81a3b95499e5c13cc84ca59daa7e))

## [5.12.0](https://github.com/trycourier/courier-cli/compare/v5.11.1...v5.12.0) (2026-10-21)


### Features

* **api:** add PATCH /providers/{id} for partial provider updates [C-21790] ([#143](https://github.com/trycourier/courier-cli/issues/143)) ([07c52ef](https://github.com/trycourier/courier-cli/commit/07c52ef81543c417d48968a643132d4451672ec0))
* **api:** expose email From, Reply-to, CC and BCC on notification templates [C-21709] ([#142](https://github.com/trycourier/courier-cli/issues/142)) ([d824f54](https://github.com/trycourier/courier-cli/commit/d824f54d7adaae2689a6defb3a42bb5f52af37a3))


### Documentation

* **api:** describe the AI node model constraint [C-21614] ([#139](https://github.com/trycourier/courier-cli/issues/139)) ([92f257c](https://github.com/trycourier/courier-cli/commit/92f257c4a8920c509e5a0d43b0c2b3689a7d1558))
* **api:** document provider settings.rate_limit [C-21732] ([#141](https://github.com/trycourier/courier-cli/issues/141)) ([c7d04cd](https://github.com/trycourier/courier-cli/commit/c7d04cdf06c786072a4e9317e3775912a0544a3e))

## [5.11.1](https://github.com/trycourier/courier-cli/compare/v5.11.0...v5.11.1) (2026-09-24)


### Documentation

* **api:** use OpenAPI 3.0 example on the preview schemas ([#137](https://github.com/trycourier/courier-cli/issues/137)) ([a462f16](https://github.com/trycourier/courier-cli/commit/a462f16ffb40d4ea2bcda6b645056beeb4e6dfce))

## [5.11.0](https://github.com/trycourier/courier-cli/compare/v5.10.0...v5.11.0) (2026-09-24)


### Features

* **api:** cross-client previews endpoints ([#135](https://github.com/trycourier/courier-cli/issues/135)) ([bb79e24](https://github.com/trycourier/courier-cli/commit/bb79e24318d49781b0a363bcbfe76d2abc954a8a))

## [5.10.0](https://github.com/trycourier/courier-cli/compare/v5.9.0...v5.10.0) (2026-09-24)


### Features

* **api:** add GET /preferences/logs [C-21018] ([bba0c18](https://github.com/trycourier/courier-cli/commit/bba0c185580b4f39f0fb67fb3ef40ecaf5526918))

## [5.9.0](https://github.com/trycourier/courier-cli/compare/v5.8.0...v5.9.0) (2026-09-23)


### Features

* **api:** filter notification templates by tag [C-21172] ([#131](https://github.com/trycourier/courier-cli/issues/131)) ([70f23c3](https://github.com/trycourier/courier-cli/commit/70f23c313b6fe888663a09854346229b04da451d))

## [5.8.0](https://github.com/trycourier/courier-cli/compare/v5.7.0...v5.8.0) (2026-09-23)


### Features

* **api:** publish the secondary and tertiary action styles [C-19961] ([#129](https://github.com/trycourier/courier-cli/issues/129)) ([11a082c](https://github.com/trycourier/courier-cli/commit/11a082c2570e9241b7ad3c47bc0b13f2ec1b98c9))

## [5.7.0](https://github.com/trycourier/courier-cli/compare/v5.6.0...v5.7.0) (2026-09-22)


### Features

* **api:** add cancelation_token to journey create, replace, and get ([#128](https://github.com/trycourier/courier-cli/issues/128)) ([dfa3039](https://github.com/trycourier/courier-cli/commit/dfa30395115aceb219598ddb1cf0ea4d2cc0bdb7))


### Documentation

* **api:** correct the digest schedule contract, and make `schedules` optional ([#126](https://github.com/trycourier/courier-cli/issues/126)) ([861e22b](https://github.com/trycourier/courier-cli/commit/861e22bfd4431f649ff46b25bd0eda6cd722a28c))

## [5.6.0](https://github.com/trycourier/courier-cli/compare/v5.5.0...v5.6.0) (2026-09-15)


### Features

* **api:** digest configuration, per-recipient schedules, and release ([#124](https://github.com/trycourier/courier-cli/issues/124)) ([e6ede45](https://github.com/trycourier/courier-cli/commit/e6ede454bbecbbc6ab6682426ba21086d44e1a13))


### Documentation

* **api:** group the topic digest endpoints under Digests, and match the docs voice ([#125](https://github.com/trycourier/courier-cli/issues/125)) ([2834dbf](https://github.com/trycourier/courier-cli/commit/2834dbfa0191471118a6856130a636edc5bf21d4))
* **api:** stop teaching an aud_ prefix that Courier does not issue ([#122](https://github.com/trycourier/courier-cli/issues/122)) ([fbfc170](https://github.com/trycourier/courier-cli/commit/fbfc17096fb33e482bbe828726a56315c86a7819))

## [5.5.0](https://github.com/trycourier/courier-cli/compare/v5.4.4...v5.5.0) (2026-09-04)


### Features

* **api:** document the expiry_date contract and allow boolean patch values ([#118](https://github.com/trycourier/courier-cli/issues/118)) ([0f2c304](https://github.com/trycourier/courier-cli/commit/0f2c304376e92f6313063db26ab3743e8360bc6b))

## [5.4.4](https://github.com/trycourier/courier-cli/compare/v5.4.3...v5.4.4) (2026-09-03)


### Documentation

* **api:** document the channel-block requirement on template creation ([#115](https://github.com/trycourier/courier-cli/issues/115)) ([90afa18](https://github.com/trycourier/courier-cli/commit/90afa182a3222bfd33c9d1b6f22105f6bb27199e))

## [5.4.3](https://github.com/trycourier/courier-cli/compare/v5.4.2...v5.4.3) (2026-08-29)


### Bug Fixes

* **api:** text content is not required ([#113](https://github.com/trycourier/courier-cli/issues/113)) ([04c8fce](https://github.com/trycourier/courier-cli/commit/04c8fce34037f8d1fd3be604fce70a58e1a4a739))

## [5.4.2](https://github.com/trycourier/courier-cli/compare/v5.4.1...v5.4.2) (2026-08-29)


### Bug Fixes

* **api:** correct two Elemental field names the REST API rejects ([#111](https://github.com/trycourier/courier-cli/issues/111)) ([c40d84f](https://github.com/trycourier/courier-cli/commit/c40d84f9043829d4aa5df82ab9ccbaefdb5fb19c))

## [5.4.1](https://github.com/trycourier/courier-cli/compare/v5.4.0...v5.4.1) (2026-08-28)


### Bug Fixes

* **api:** give Elemental nodes their properties in every SDK ([#109](https://github.com/trycourier/courier-cli/issues/109)) ([7dd51ae](https://github.com/trycourier/courier-cli/commit/7dd51ae258b1e7b368ece1b4f04768d03ee6ba9a))

## [5.4.0](https://github.com/trycourier/courier-cli/compare/v5.3.0...v5.4.0) (2026-08-28)


### Features

* **api:** document channel on journey send nodes [C-20309] ([#107](https://github.com/trycourier/courier-cli/issues/107)) ([44fbb32](https://github.com/trycourier/courier-cli/commit/44fbb32c6d7c81288db7a1d2b59bac925ac7fc30))

## [5.3.0](https://github.com/trycourier/courier-cli/compare/v5.2.0...v5.3.0) (2026-08-27)


### Features

* **api:** document Slack and MS Teams on journey send nodes, and fix over-strict MsTeams tenant requirements [C-20302] ([#105](https://github.com/trycourier/courier-cli/issues/105)) ([0952553](https://github.com/trycourier/courier-cli/commit/0952553c8a549336b8274e900efa7414ccf314a8))

## [5.2.0](https://github.com/trycourier/courier-cli/compare/v5.1.0...v5.2.0) (2026-08-26)


### Features

* **api:** document the template send metrics endpoint ([#102](https://github.com/trycourier/courier-cli/issues/102)) ([8c575b5](https://github.com/trycourier/courier-cli/commit/8c575b575ff9ded9eb3b1400f60eccd4bb343d50))

## [5.1.0](https://github.com/trycourier/courier-cli/compare/v5.0.0...v5.1.0) (2026-08-19)


### Features

* **api:** add automation and journey run log endpoints ([#101](https://github.com/trycourier/courier-cli/issues/101)) ([542db5d](https://github.com/trycourier/courier-cli/commit/542db5df0d89d5fd7a713de352647a0b6ccc6e43))
* **api:** document section_id and section_name on a user's topic preference ([#100](https://github.com/trycourier/courier-cli/issues/100)) ([1463a6d](https://github.com/trycourier/courier-cli/commit/1463a6daad4c406402e104d47b0b4853f9e799d1))


### Chores

* **api:** regenerate SDK ([#98](https://github.com/trycourier/courier-cli/issues/98)) ([4a1c7d5](https://github.com/trycourier/courier-cli/commit/4a1c7d5719f6df5433d4d73251cd530a8ad5b5f8))

## [5.0.0](https://github.com/trycourier/courier-cli/compare/v4.0.0...v5.0.0) (2026-08-17)


### ⚠ BREAKING CHANGES

* **api:** match the spec to the backend — apn/expo token types and the phantom notifications.duplicate ([#96](https://github.com/trycourier/courier-cli/issues/96))

### Features

* **api:** match the spec to the backend — apn/expo token types and the phantom notifications.duplicate ([#96](https://github.com/trycourier/courier-cli/issues/96)) ([50bd69b](https://github.com/trycourier/courier-cli/commit/50bd69b323e6a8cb84af5fd8b4a38e0818fa586d))

## [4.0.0](https://github.com/trycourier/courier-cli/compare/v3.13.1...v4.0.0) (2026-08-17)


### ⚠ BREAKING CHANGES

* **api:** nest the AWS SNS target_arn under aws_sns on the user profile ([#94](https://github.com/trycourier/courier-cli/issues/94))

### Features

* **api:** nest the AWS SNS target_arn under aws_sns on the user profile ([#94](https://github.com/trycourier/courier-cli/issues/94)) ([4550519](https://github.com/trycourier/courier-cli/commit/455051923a5ba87baf2a0b830932871f24ce6b7d))

## [3.13.1](https://github.com/trycourier/courier-cli/compare/v3.13.0...v3.13.1) (2026-08-13)


### Documentation

* **api:** describe every broadcast id path parameter ([#91](https://github.com/trycourier/courier-cli/issues/91)) ([486776e](https://github.com/trycourier/courier-cli/commit/486776e3d9e2f251a3bef73e9fafbec253df3d39))
* **api:** say what the bulk job endpoints return ([#93](https://github.com/trycourier/courier-cli/issues/93)) ([e9978e7](https://github.com/trycourier/courier-cli/commit/e9978e7c671a8cdcfc5d490331af98cdd004ae36))

## [3.13.0](https://github.com/trycourier/courier-cli/compare/v3.12.2...v3.13.0) (2026-08-13)


### Chores

* **api:** regenerate SDK ([#86](https://github.com/trycourier/courier-cli/issues/86)) ([e59fe4e](https://github.com/trycourier/courier-cli/commit/e59fe4eb6d19388ab2a335b0410f65d4c71a81a8))
* release 3.13.0 ([609119b](https://github.com/trycourier/courier-cli/commit/609119b4afa27cccf07c6327b54136136d25690b))


### Documentation

* **api:** give every request body an example, and correct the archive status code ([#90](https://github.com/trycourier/courier-cli/issues/90)) ([720e8a4](https://github.com/trycourier/courier-cli/commit/720e8a44d9b3a33d7a6a7f72cd8a0c4fd2a67756))
* sync README from api-spec ([#82](https://github.com/trycourier/courier-cli/issues/82)) ([794fcf1](https://github.com/trycourier/courier-cli/commit/794fcf1664ec0f7d5f0b98d3cb44f84b4b4abfab))

## 3.12.2 (2026-07-29)

Full Changelog: [v3.12.1...v3.12.2](https://github.com/trycourier/courier-cli/compare/v3.12.1...v3.12.2)

### Chores

* **deps:** bump courier-go to v4.22.0 ([#75](https://github.com/trycourier/courier-cli/issues/75)) ([0374cba](https://github.com/trycourier/courier-cli/commit/0374cba725ca3cd426ab105946308e4b5defcab8))

## 3.12.1 (2026-07-23)

Full Changelog: [v3.12.0...v3.12.1](https://github.com/trycourier/courier-cli/compare/v3.12.0...v3.12.1)

## 3.12.0 (2026-07-20)

Full Changelog: [v3.11.2...v3.12.0](https://github.com/trycourier/courier-cli/compare/v3.11.2...v3.12.0)

### Features

* Document POST /notifications/{id}/duplicate [C-18607] ([#165](https://github.com/trycourier/courier-cli/issues/165)) ([3e1c7f9](https://github.com/trycourier/courier-cli/commit/3e1c7f937cdef899737f99a5b3d5563ce2314ebf))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([7cd231c](https://github.com/trycourier/courier-cli/commit/7cd231c7cb4917b51abdc1d2f7d4851a280d8116))

## 3.11.2 (2026-07-10)

Full Changelog: [v3.11.1...v3.11.2](https://github.com/trycourier/courier-cli/compare/v3.11.1...v3.11.2)

### Bug Fixes

* **ci:** pin npm to 11.6.2 so publish-npm runs on Node 20 ([#70](https://github.com/trycourier/courier-cli/issues/70)) ([42dd6b1](https://github.com/trycourier/courier-cli/commit/42dd6b1ad8f6c2b4468409ab22ad146dd1972556))

## 3.11.1 (2026-07-10)

Full Changelog: [v3.11.0...v3.11.1](https://github.com/trycourier/courier-cli/compare/v3.11.0...v3.11.1)

### Documentation

* **openapi:** canonical type-id prefixes across all examples ([#162](https://github.com/trycourier/courier-cli/issues/162)) ([3bc3acc](https://github.com/trycourier/courier-cli/commit/3bc3acca33818f5b9a77dcddcd8e811ebaf5e5ed))
* **openapi:** use canonical type-id prefixes in id examples ([#160](https://github.com/trycourier/courier-cli/issues/160)) ([ed8cfff](https://github.com/trycourier/courier-cli/commit/ed8cfffbf0b33f1b5226dd2a75c4d6ab938f5284))

## 3.11.0 (2026-07-09)

Full Changelog: [v3.10.2...v3.11.0](https://github.com/trycourier/courier-cli/compare/v3.10.2...v3.11.0)

### Features

* Add bulk user preference upsert and replace endpoints ([35dc84e](https://github.com/trycourier/courier-cli/commit/35dc84ec3bdfa8a4754435c535c3a3baac974979))
* Preferences v3 REST fields: section/topic description + publish body ([723c055](https://github.com/trycourier/courier-cli/commit/723c05574571f98dacd7a27b6955fafb92d2398d))


### Bug Fixes

* **openapi:** drop invalid empty required:[] on PublishPreferencesRequest ([79f7197](https://github.com/trycourier/courier-cli/commit/79f71971fa882184848dea73857bae41b2242725))

## 3.10.2 (2026-07-09)

Full Changelog: [v3.10.1...v3.10.2](https://github.com/trycourier/courier-cli/compare/v3.10.1...v3.10.2)

### Chores

* **internal:** codegen related update ([89c3feb](https://github.com/trycourier/courier-cli/commit/89c3febabe1faa4dd9fb21067c757e8421101923))
* update api-spec with new message resend endpoint ([8cb681b](https://github.com/trycourier/courier-cli/commit/8cb681bbbe87ef86c5e37a4c04015a6630c459f9))


### Documentation

* **openapi:** add 202 response description for resend endpoint ([8416433](https://github.com/trycourier/courier-cli/commit/8416433b3532415e9bdb6c36c73256b78d9aac82))

## 3.10.1 (2026-07-07)

Full Changelog: [v3.10.0...v3.10.1](https://github.com/trycourier/courier-cli/compare/v3.10.0...v3.10.1)

### Documentation

* **openapi:** document audiences filter combinator (SUP-686) ([2e309d9](https://github.com/trycourier/courier-cli/commit/2e309d9374f0411a277bd6b26e93b04eba9f7224))

## 3.10.0 (2026-07-06)

Full Changelog: [v3.9.2...v3.10.0](https://github.com/trycourier/courier-cli/compare/v3.9.2...v3.10.0)

### Features

* **openapi:** Journeys cancel-by-token endpoint + send-node experiments (C-18986) ([7f6b9d7](https://github.com/trycourier/courier-cli/commit/7f6b9d725dd3d89cc4fa1a84d4e06bed445dca15))


### Documentation

* **openapi:** reword Cancel journey runs 400 description (re-trigger deploy) ([107488f](https://github.com/trycourier/courier-cli/commit/107488f23713758a0a16b2e2db9aa8843fd235c4))
* **openapi:** reword Cancel journey runs description (re-trigger deploy) ([84cc226](https://github.com/trycourier/courier-cli/commit/84cc226e012f17b45021be64b7e9b5caf06cea74))
* **openapi:** tighten Journeys cancel/experiment copy (C-19177) ([05719a4](https://github.com/trycourier/courier-cli/commit/05719a4195b46eb8efacced080c4cfba9e30e087))

## 3.9.2 (2026-06-25)

Full Changelog: [v3.9.1...v3.9.2](https://github.com/trycourier/courier-cli/compare/v3.9.1...v3.9.2)

### Documentation

* **openapi:** add full response examples to every endpoint ([0ade4bb](https://github.com/trycourier/courier-cli/commit/0ade4bb6898626832d74b46589df25a100790a92))
* **openapi:** reword Cancel Submission description ([d8545ae](https://github.com/trycourier/courier-cli/commit/d8545ae21ef4e49634c1e3a836deec36e7c6ef49))
* **openapi:** reword Get Submission Checks description ([f4fd52f](https://github.com/trycourier/courier-cli/commit/f4fd52f8fe349dfc7c712168c31b28c43321bd9e))
* **openapi:** reword Replace Submission Checks description ([9a01913](https://github.com/trycourier/courier-cli/commit/9a01913f76d1d98673c190f46b7ab1ded6f342e3))

## 3.9.1 (2026-06-24)

Full Changelog: [v3.9.0...v3.9.1](https://github.com/trycourier/courier-cli/compare/v3.9.0...v3.9.1)

## 3.9.0 (2026-06-24)

Full Changelog: [v3.8.0...v3.9.0](https://github.com/trycourier/courier-cli/compare/v3.8.0...v3.9.0)

### Features

* **preferences:** workspace preference sections & nested topics endpoints ([ced78ac](https://github.com/trycourier/courier-cli/commit/ced78acb5d924aaed2936342c581e13422a88e66))

## 3.8.0 (2026-06-23)

Full Changelog: [v3.7.0...v3.8.0](https://github.com/trycourier/courier-cli/compare/v3.7.0...v3.8.0)

### Features

* **csharp:** enable NuGet publishing as TryCourier ([f15694c](https://github.com/trycourier/courier-cli/commit/f15694cfcab5788c9e82125d1531dc17cdab062b))
* **journeys:** add content + locale endpoints to journey-scoped templates ([5d18f43](https://github.com/trycourier/courier-cli/commit/5d18f43c9cd13ecfb2eb6bd4a0660e6ed0c97ec2))


### Documentation

* **journeys:** clarify checksum usage + re-trigger docs sync for journey content endpoints ([f9884e8](https://github.com/trycourier/courier-cli/commit/f9884e8a2182948eb7a08168078ceb9795b2c1c2))

## 3.7.0 (2026-06-17)

Full Changelog: [v3.6.0...v3.7.0](https://github.com/trycourier/courier-cli/compare/v3.6.0...v3.7.0)

### Features

* **openapi:** add DELETE /users/{id}/preferences/{topicId} ([5c640b2](https://github.com/trycourier/courier-cli/commit/5c640b2e62acd5703d14c0bdd67bb0dd9455cef7))


### Chores

* **internal:** codegen related update ([8c3f9cf](https://github.com/trycourier/courier-cli/commit/8c3f9cfea5e5f593bc32ceb6f7885d918c1e9d88))

## 3.6.0 (2026-06-12)

Full Changelog: [v3.5.0...v3.6.0](https://github.com/trycourier/courier-cli/compare/v3.5.0...v3.6.0)

### Features

* **digests:** document digest REST endpoints in OpenAPI spec ([7919535](https://github.com/trycourier/courier-cli/commit/79195351cc9157f274403a61c7bd35f44c4b0ef0))

## 3.5.0 (2026-05-28)

Full Changelog: [v3.4.2...v3.5.0](https://github.com/trycourier/courier-cli/compare/v3.4.2...v3.5.0)

### Features

* [C-18380] Journeys API reference: copy + naming cleanup ([3e5f0cd](https://github.com/trycourier/courier-cli/commit/3e5f0cd321b17598cf89d2e9fcc0a364bbc379d2))
* [SUP-607] Add DELETE endpoint for Courier Create tenant templates ([5ad24c4](https://github.com/trycourier/courier-cli/commit/5ad24c484316bfbfe4e89a50ea3f98d55c897ea2))
* **api:** add journeys methods and journeys:templates resource ([f4afb09](https://github.com/trycourier/courier-cli/commit/f4afb0962c0d224f65d5c3d2061629787ada86b1))
* **cli:** add `--raw-output`/`-r` option to print raw (non-JSON) strings ([780a9c0](https://github.com/trycourier/courier-cli/commit/780a9c0e5dc5f889e1756e00b7712b58fd1c2cf6))
* **cli:** alias parameters in data with `x-stainless-cli-data-alias` ([4c52102](https://github.com/trycourier/courier-cli/commit/4c5210271156ddab475383aa6d512d915c43e7b6))
* **cli:** send filename and content type when reading input from files ([8de2857](https://github.com/trycourier/courier-cli/commit/8de28579f6a831bfdc78ec33b16bcf31c55d06bb))
* Mark `settings` as required on POST /brands ([43c6c14](https://github.com/trycourier/courier-cli/commit/43c6c147fc2bfd91ee4d0a40159c89be1cfcc54e))
* support passing path and query params over stdin ([29f9b3f](https://github.com/trycourier/courier-cli/commit/29f9b3f993fbd72360b1ce65e77b26e03bbfce8f))


### Bug Fixes

* **cli:** correctly load zsh autocompletion ([c58ffcd](https://github.com/trycourier/courier-cli/commit/c58ffcd91a7c0fb5255b638a34a61c2c8146759c))
* flags for nullable body scalar fields are strictly typed ([41b8096](https://github.com/trycourier/courier-cli/commit/41b809656f1b5a1d4ba73b91e9c60533f032e5f0))
* treat text/plan with format: binary as raw upload ([4f2da7c](https://github.com/trycourier/courier-cli/commit/4f2da7c98e65d31400b0c016672b1f0509b568dd))


### Chores

* **ci:** support manually triggering release workflow ([99e6955](https://github.com/trycourier/courier-cli/commit/99e6955357951c874d777c4a26a920d602b7ec72))
* **cli:** fall back to JSON when using default "explore" with non-TTY ([09aeebd](https://github.com/trycourier/courier-cli/commit/09aeebd03bb1402bd278940cdeb8ea69b01517b6))
* **cli:** switch long lists of positional args over to param structs ([389c820](https://github.com/trycourier/courier-cli/commit/389c8207c4c54f657dfd310ce5ab1d8d751cc357))
* **cli:** use `ShowJSONOpts` as argument to `formatJSON` instead of many positionals ([747c709](https://github.com/trycourier/courier-cli/commit/747c7090e140eb34ff022c5d9e42454618efe5c4))
* **internal:** codegen related update ([b152ea0](https://github.com/trycourier/courier-cli/commit/b152ea0392fc2ee9857dde8affe7746cc07fa0cd))
* **internal:** codegen related update ([cd851ac](https://github.com/trycourier/courier-cli/commit/cd851acc33bb7aa94374078ce84ca0e69064eec3))
* **internal:** codegen related update ([0f66682](https://github.com/trycourier/courier-cli/commit/0f66682369f79620f487884c535e41ad96304d95))
* **internal:** codegen related update ([8f3872f](https://github.com/trycourier/courier-cli/commit/8f3872f856ca43e04183c8f965f8e0e7ec1e0177))
* **internal:** more robust bootstrap script ([3934247](https://github.com/trycourier/courier-cli/commit/39342478242318700e674e0ed42b1950e7bce5a1))
* redact api-key headers in debug logs ([26b9617](https://github.com/trycourier/courier-cli/commit/26b96175c773dae96c8eb7a877126c309f71040f))


### Documentation

* **api:** update notification parameter descriptions ([40e76a4](https://github.com/trycourier/courier-cli/commit/40e76a403eab7c2c445e532fcbce8494b9cef78a))

## 3.4.2 (2026-04-14)

Full Changelog: [v3.4.1...v3.4.2](https://github.com/trycourier/courier-cli/compare/v3.4.1...v3.4.2)

### Chores

* **internal:** regenerate SDK with no functional changes ([f00bb03](https://github.com/trycourier/courier-cli/commit/f00bb03b74254edfad802f08c495e228f43fc509))

## 3.4.1 (2026-04-13)

Full Changelog: [v3.4.0...v3.4.1](https://github.com/trycourier/courier-cli/compare/v3.4.0...v3.4.1)

### Bug Fixes

* **cli:** fix incompatible Go types for flag generated as array of maps ([213bd1d](https://github.com/trycourier/courier-cli/commit/213bd1d825283670c97ead0231a72fe72071d582))
* fix for failing to drop invalid module replace in link script ([ecb6b7b](https://github.com/trycourier/courier-cli/commit/ecb6b7b4bc868ef0ffede0efd7fd614b277c7282))


### Chores

* **cli:** additional test cases for `ShowJSONIterator` ([7a49de2](https://github.com/trycourier/courier-cli/commit/7a49de24ba244acf937ed42fcdd14b2b38583bd4))


### Documentation

* **api:** update usage text for providers update method ([797aaf8](https://github.com/trycourier/courier-cli/commit/797aaf8b1d7a31cf2981022e2df0bc3ab4441163))

## 3.4.0 (2026-04-09)

Full Changelog: [v3.3.0...v3.4.0](https://github.com/trycourier/courier-cli/compare/v3.3.0...v3.4.0)

### Features

* allow `-` as value representing stdin to binary-only file parameters in CLIs ([a902634](https://github.com/trycourier/courier-cli/commit/a902634508d62e7aeaed7f7a32689e7955e38105))
* **api:** add put-content/element/locale to notifications, remove draft resource ([73eb073](https://github.com/trycourier/courier-cli/commit/73eb0735e93404b04352079a847b0bccba564390))
* better error message if scheme forgotten in CLI `*_BASE_URL`/`--base-url` ([2efc982](https://github.com/trycourier/courier-cli/commit/2efc9824db1675e76ed76ec684ecbb8535cf6a92))
* binary-only parameters become CLI flags that take filenames only ([a9fe67e](https://github.com/trycourier/courier-cli/commit/a9fe67e4100a9d864ca53a6e3340e8ac6b574c1f))


### Bug Fixes

* fall back to main branch if linking fails in CI ([431a672](https://github.com/trycourier/courier-cli/commit/431a672eb91d5c3fff0c8347d0b2cc38c3aad7ce))
* fix quoting typo ([de9edff](https://github.com/trycourier/courier-cli/commit/de9edffc25bc25741d1a856b52071c330c36f15b))


### Chores

* **cli:** let `--format raw` be used in conjunction with `--transform` ([1dfbfc5](https://github.com/trycourier/courier-cli/commit/1dfbfc55e22eebc1944bb3d11848f094311ee092))
* **internal:** regenerate SDK with no functional changes ([8c16167](https://github.com/trycourier/courier-cli/commit/8c161672c1fc1cf23c6cd83f5534b845807098e6))
* mark all CLI-related tests in Go with `t.Parallel()` ([3fb3d21](https://github.com/trycourier/courier-cli/commit/3fb3d215383204aa49743d2be374636da370afa6))
* modify CLI tests to inject stdout so mutating `os.Stdout` isn't necessary ([cf2b66d](https://github.com/trycourier/courier-cli/commit/cf2b66de2f94d4dbc2dc391e116a6f71548939f8))
* switch some CLI Go tests from `os.Chdir` to `t.Chdir` ([e6cd02b](https://github.com/trycourier/courier-cli/commit/e6cd02bbbbbaf8b7ff84f948d9483977c06cd30a))

## 3.3.0 (2026-04-02)

Full Changelog: [v3.2.0...v3.3.0](https://github.com/trycourier/courier-cli/compare/v3.2.0...v3.3.0)

### Features

* add default description for enum CLI flags without an explicit description ([823fab6](https://github.com/trycourier/courier-cli/commit/823fab6fa75bcfc8ee2e8d5dca70b2f7db36a967))
* **api:** add create/retrieve/archive/publish/replace methods, event-id param to notifications ([f586c70](https://github.com/trycourier/courier-cli/commit/f586c70a88de4be8995c0ef384eefe56a326e1de))
* **api:** add providers CRUD and catalog list endpoints ([63678ee](https://github.com/trycourier/courier-cli/commit/63678ee1d1186dae6503dca94c243144d366b470))
* **api:** add routing-strategies resource ([b890b18](https://github.com/trycourier/courier-cli/commit/b890b182dece67bd2c4d7f85ec800e22bc59c1bd))
* set CLI flag constant values automatically where `x-stainless-const` is set ([614f808](https://github.com/trycourier/courier-cli/commit/614f808e7334e3adae68d5496319a666f50be09c))


### Bug Fixes

* avoid reading from stdin unless request body is form encoded or json ([492dabf](https://github.com/trycourier/courier-cli/commit/492dabffb192428fcd123625cdbc5272c7aee16a))
* better support passing client args in any position ([1dad6ae](https://github.com/trycourier/courier-cli/commit/1dad6ae70c2fa1647dc1ba5fce44c53bef9fd00a))
* cli no longer hangs when stdin is attached to a pipe with empty input ([5fe52d1](https://github.com/trycourier/courier-cli/commit/5fe52d1a064f7c4b2346bbacc350ac737ead2081))
* fix for off-by-one error in pagination logic ([07c0b32](https://github.com/trycourier/courier-cli/commit/07c0b323427405e86bc80b01d489e79b1b6db3d5))
* handle empty data set using `--format explore` ([4f47249](https://github.com/trycourier/courier-cli/commit/4f4724971e9e79203aecada10d2f04316270ae70))
* improve linking behavior when developing on a branch not in the Go SDK ([4dd8baf](https://github.com/trycourier/courier-cli/commit/4dd8bafb13bed2cf62ff5f3ea77e92a151d11154))
* improved workflow for developing on branches ([f99f909](https://github.com/trycourier/courier-cli/commit/f99f909d00174b9325924e53d23c8e0939d2b1b7))
* no longer require an API key when building on production repos ([d125b34](https://github.com/trycourier/courier-cli/commit/d125b3498d30b59ee7c28a062ff54c3df942e9e0))
* only set client options when the corresponding CLI flag or env var is explicitly set ([a428dd5](https://github.com/trycourier/courier-cli/commit/a428dd5b300cb862478eab3a6f40cbe30af4a9bd))
* use `RawJSON` when iterating items with `--format explore` in the CLI ([9894736](https://github.com/trycourier/courier-cli/commit/98947362639207cd34f9bb54f1841f895b06fbb0))


### Chores

* **ci:** skip lint on metadata-only changes ([b5909a3](https://github.com/trycourier/courier-cli/commit/b5909a34bd3d5322acb1d0d3da42c8907372e12a))
* **internal:** regenerate SDK with no functional changes ([c40831e](https://github.com/trycourier/courier-cli/commit/c40831e9e4a5fd779811dea448c1871ff337ecd1))
* **internal:** regenerate SDK with no functional changes ([310af9f](https://github.com/trycourier/courier-cli/commit/310af9fe454d1f9d69021cb9a505e6990899bdcb))
* **internal:** tweak CI branches ([8302597](https://github.com/trycourier/courier-cli/commit/83025978a62b26ceac906e634c3e68af4ee9f1ad))
* **internal:** update gitignore ([fd4e24e](https://github.com/trycourier/courier-cli/commit/fd4e24e16d3cd271b9b75121b38b792f86490e33))
* omit full usage information when missing required CLI parameters ([f4fe315](https://github.com/trycourier/courier-cli/commit/f4fe3151a945021ad870b883fe1c7fe00a19b4ad))


### Documentation

* add AGENTS.md for AI coding assistants ([b846ec0](https://github.com/trycourier/courier-cli/commit/b846ec0c161d736684ac085157bb56a2b896aaf0))
* document next branch for Stainless and CI parity ([94b0b79](https://github.com/trycourier/courier-cli/commit/94b0b79e0d2c4eeb5d918ffd8cf7e21e6b998d5a))

## 3.2.0 (2026-03-12)

Full Changelog: [v3.1.6...v3.2.0](https://github.com/trycourier/courier-cli/compare/v3.1.6...v3.2.0)

### Features

* [feat] add journeys api ([ad19639](https://github.com/trycourier/courier-cli/commit/ad196390441597a2bd3a754468dbd0cfa9dfc120))
* add `--max-items` flag for paginated/streaming endpoints ([1b04d3a](https://github.com/trycourier/courier-cli/commit/1b04d3ac7ba4296f61e0b0c857e2275032b0dbe0))
* support passing required body params through pipes ([a555982](https://github.com/trycourier/courier-cli/commit/a555982030cb1767e781eeeb88c72a4de084fde9))


### Bug Fixes

* fix for encoding arrays with `any` type items ([e5d46ce](https://github.com/trycourier/courier-cli/commit/e5d46ce9dfc8fce75ad022d7056b9844d0aed4c2))
* fix for test cases with newlines in YAML and better error reporting ([58be601](https://github.com/trycourier/courier-cli/commit/58be601bf0eb0189a091a3da87bbfbcf69efff4d))


### Chores

* **ci:** skip uploading artifacts on stainless-internal branches ([7d89ba3](https://github.com/trycourier/courier-cli/commit/7d89ba38e9ff375908207f077ae745123343fa11))
* **internal:** codegen related update ([05da3b8](https://github.com/trycourier/courier-cli/commit/05da3b8bce65dc6b4418aafa51e163bbc29e8275))
* **internal:** regenerate SDK with no functional changes ([ba5bcbe](https://github.com/trycourier/courier-cli/commit/ba5bcbe571ab9a11c640e7d1546efae702fe5d2d))
* **internal:** remove Homebrew distribution support ([53995d5](https://github.com/trycourier/courier-cli/commit/53995d50cd79d160eee41c9e1f858a104dbaa1d9))
* remove custom code ([4f5ec1b](https://github.com/trycourier/courier-cli/commit/4f5ec1bfba96d8d9c36125f7b99b9af1e100f15c))
* restore custom npm distribution and README patches ([404d643](https://github.com/trycourier/courier-cli/commit/404d6438fc8c38236624bbb1c94a0b4ab4dabaee))

## 3.1.6 (2026-03-04)

Full Changelog: [v3.1.5...v3.1.6](https://github.com/trycourier/courier-cli/compare/v3.1.5...v3.1.6)

### Bug Fixes

* add Node shim so npm creates bin symlink on install ([b1d475e](https://github.com/trycourier/courier-cli/commit/b1d475efd1672a48b5e6fdde1af4c516475b7bec))

## 3.1.5 (2026-03-04)

Full Changelog: [v3.1.4...v3.1.5](https://github.com/trycourier/courier-cli/compare/v3.1.4...v3.1.5)

### Documentation

* add README for npm package page ([823c5eb](https://github.com/trycourier/courier-cli/commit/823c5eb0591f55a0255f5943bebbe7b4c5075d85))

## 3.1.4 (2026-03-03)

Full Changelog: [v3.1.3...v3.1.4](https://github.com/trycourier/courier-cli/compare/v3.1.3...v3.1.4)

### Bug Fixes

* update npm for OIDC trusted publishing support ([71f7928](https://github.com/trycourier/courier-cli/commit/71f792878fb739fcc9d328ac217ac88fe3b1d04d))

## 3.1.3 (2026-03-03)

Full Changelog: [v3.1.2...v3.1.3](https://github.com/trycourier/courier-cli/compare/v3.1.2...v3.1.3)

### Bug Fixes

* **api:** remove duplicate token parameter from users tokens add-single ([be432e1](https://github.com/trycourier/courier-cli/commit/be432e12162da46bdab567473b988bddcb39adca))
* switch npm publish to OIDC trusted publishing ([a01b06f](https://github.com/trycourier/courier-cli/commit/a01b06fca86221c7c9a883ee98ff459913b2d2f1))

## 3.1.2 (2026-03-03)

Full Changelog: [v3.1.1...v3.1.2](https://github.com/trycourier/courier-cli/compare/v3.1.1...v3.1.2)

### Bug Fixes

* use correct NPM_AUTH_TOKEN secret name for npm publish ([a291c22](https://github.com/trycourier/courier-cli/commit/a291c22c1f7e5d6d4596c6cfa0c443e52f020863))

## 3.1.1 (2026-03-03)

Full Changelog: [v3.1.0...v3.1.1](https://github.com/trycourier/courier-cli/compare/v3.1.0...v3.1.1)

### Bug Fixes

* decouple npm publish from goreleaser success ([b8b4e71](https://github.com/trycourier/courier-cli/commit/b8b4e7156836daa210bed3116bea170f119a091b))

## 3.1.0 (2026-03-03)

Full Changelog: [v3.0.0...v3.1.0](https://github.com/trycourier/courier-cli/compare/v3.0.0...v3.1.0)

### Features

* add npm distribution wrapper for Go CLI binary ([5756f2c](https://github.com/trycourier/courier-cli/commit/5756f2ce7c9d2373ade8545ab0ce94bab40a74d4))


### Chores

* **internal:** add Homebrew distribution support ([5fee3a3](https://github.com/trycourier/courier-cli/commit/5fee3a3383e57665b7be7daca582980629c749c6))

## 3.0.0 (2026-03-02)

Full Changelog: [v3.0.0...v3.0.0](https://github.com/trycourier/courier-cli/compare/v3.0.0...v3.0.0)

### Bug Fixes

* **cli:** set go_sdk_package to resolve v4 module path ([c8b39bd](https://github.com/trycourier/courier-cli/commit/c8b39bd082497d823d6872cbc967ee7426610c33))


### Chores

* sync repo ([e6a9cbd](https://github.com/trycourier/courier-cli/commit/e6a9cbd2015d7c7b6d96688b0f81210bc4e22f63))

## 3.0.0 (2026-03-02)

Full Changelog: [v0.0.1...v3.0.0](https://github.com/trycourier/courier-cli/compare/v0.0.1...v3.0.0)

### Bug Fixes

* **cli:** set go_sdk_package to resolve v4 module path ([c8b39bd](https://github.com/trycourier/courier-cli/commit/c8b39bd082497d823d6872cbc967ee7426610c33))


### Chores

* sync repo ([e6a9cbd](https://github.com/trycourier/courier-cli/commit/e6a9cbd2015d7c7b6d96688b0f81210bc4e22f63))
