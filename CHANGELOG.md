# Changelog

## [3.10.0](https://github.com/Zxela/claude-monitor/compare/v3.9.3...v3.10.0) (2026-12-25)


### Features

* **session:** mark sessions ended from a SessionEnd hook, or abandoned after 4h ([#347](https://github.com/Zxela/claude-monitor/issues/347)) ([2b3ceea](https://github.com/Zxela/claude-monitor/commit/2b3ceea75673a41caa3659d5e764a148c38987fb))


### Bug Fixes

* **deps:** bump Go to 1.27.5 ([7bc1524](https://github.com/Zxela/claude-monitor/commit/7bc1524f6511f54ce05796c8c14eb529d0dba64f))
* **web:** check the budget against its own period's spend ([#355](https://github.com/Zxela/claude-monitor/issues/355)) ([12aedce](https://github.com/Zxela/claude-monitor/commit/12aedce7893ed837644c8ed78a09bd86fe5d2e9a)), refs [#351](https://github.com/Zxela/claude-monitor/issues/351)
* **web:** ignore app shortcuts while Cmd, Ctrl or Alt is held ([#357](https://github.com/Zxela/claude-monitor/issues/357)) ([a5cd86f](https://github.com/Zxela/claude-monitor/commit/a5cd86f0a23e59cbd20c70756ff22b4f48a9cf25))
* **web:** ignore outdated and cleared searches ([#356](https://github.com/Zxela/claude-monitor/issues/356)) ([5ecd30f](https://github.com/Zxela/claude-monitor/commit/5ecd30f5f2c324f616dbc11159d40f7aba4e9518))
* **web:** show live session updates in table view ([#354](https://github.com/Zxela/claude-monitor/issues/354)) ([bd93d85](https://github.com/Zxela/claude-monitor/commit/bd93d854e03256303ff3ea80137b63a5b4789a0c)), refs [#350](https://github.com/Zxela/claude-monitor/issues/350)

## [3.9.3](https://github.com/Zxela/claude-monitor/compare/v3.9.2...v3.9.3) (2026-12-01)


### Bug Fixes

* **session:** compute burn rate from the last 5 minutes of spend ([#342](https://github.com/Zxela/claude-monitor/issues/342)) ([291af1a](https://github.com/Zxela/claude-monitor/commit/291af1a8847a9fa0ca8fcb2d43dc5ae129e41f72)), closes [#321](https://github.com/Zxela/claude-monitor/issues/321)
* **session:** keep Awaiting user until a reply or 4h of silence ([#339](https://github.com/Zxela/claude-monitor/issues/339)) ([ced44c3](https://github.com/Zxela/claude-monitor/commit/ced44c34aff4093769136412d30aca3d09cb9ce2)), closes [#319](https://github.com/Zxela/claude-monitor/issues/319)
* **session:** split waiting into awaiting_user and awaiting_children ([#341](https://github.com/Zxela/claude-monitor/issues/341)) ([f08bf08](https://github.com/Zxela/claude-monitor/commit/f08bf087a502f4b0ce38f5559a750fc5b114840f)), closes [#320](https://github.com/Zxela/claude-monitor/issues/320)

## [3.9.2](https://github.com/Zxela/claude-monitor/compare/v3.9.1...v3.9.2) (2026-12-01)


### Bug Fixes

* **deps:** bump Go to 1.27.4 and gorilla/websocket past GO-2026-6278 ([#337](https://github.com/Zxela/claude-monitor/issues/337)) ([a8c6bdf](https://github.com/Zxela/claude-monitor/commit/a8c6bdf8a2814291d50974f8e17ed950aefab6b9))
* **store:** keep usage and errors when Event lines merge ([#336](https://github.com/Zxela/claude-monitor/issues/336)) ([2193be7](https://github.com/Zxela/claude-monitor/commit/2193be7c011a66eef884e91cd76254b2ac86fa55))

## [3.9.1](https://github.com/Zxela/claude-monitor/compare/v3.9.0...v3.9.1) (2026-10-31)


### Bug Fixes

* **pipeline:** drop unused path/filepath import ([#330](https://github.com/Zxela/claude-monitor/issues/330)) ([5a9a4f8](https://github.com/Zxela/claude-monitor/commit/5a9a4f8d6e7507a41956809d36c82efb8fa432ba))

## [3.9.0](https://github.com/Zxela/claude-monitor/compare/v3.8.6...v3.9.0) (2026-10-30)


### Features

* keep Claude Code's AI title and PR links on sessions ([#312](https://github.com/Zxela/claude-monitor/issues/312)) ([eb3845d](https://github.com/Zxela/claude-monitor/commit/eb3845d08ead057dabc29da5bb0e8e383a4eac44))


### Bug Fixes

* **pricing:** bill claude-haiku-5-5 prompts over 100K at the long-context rate ([#313](https://github.com/Zxela/claude-monitor/issues/313)) ([7836770](https://github.com/Zxela/claude-monitor/commit/783677063ead0999bbb5bde33e0a80a6b69b1350))
* **web:** keyboard access for search, table view, arrow keys and popovers ([#308](https://github.com/Zxela/claude-monitor/issues/308)) ([617139d](https://github.com/Zxela/claude-monitor/commit/617139ddda579f5db1ae8cd65b1f3a10ebbed7ae))
* **web:** raise low-contrast text to 4.5:1 and honour reduced motion ([#304](https://github.com/Zxela/claude-monitor/issues/304)) ([c3e5fd5](https://github.com/Zxela/claude-monitor/commit/c3e5fd5bb50ce51452b49bc4c101b89e2c92768c))
* **web:** show real connection state, flag stale stats, backfill feed on reconnect ([#302](https://github.com/Zxela/claude-monitor/issues/302)) ([9b237d1](https://github.com/Zxela/claude-monitor/commit/9b237d1a4923d5f1c275857bc8c1dcc902da5ed5))


### Performance Improvements

* resume ingest from saved file offsets ([#315](https://github.com/Zxela/claude-monitor/issues/315)) ([8a8a8ca](https://github.com/Zxela/claude-monitor/commit/8a8a8ca75a3606b13f41952e9f1c4eb87bd5f78e))

## [3.8.6](https://github.com/Zxela/claude-monitor/compare/v3.8.5...v3.8.6) (2026-10-30)


### Bug Fixes

* claim the port before init, and tidy shutdown ordering ([#300](https://github.com/Zxela/claude-monitor/issues/300)) ([a3de7c1](https://github.com/Zxela/claude-monitor/commit/a3de7c188323ab23b32bfbad34c59eecad7448ff))
* **deps:** bump Go toolchain to 1.27.3 and gate CI on govulncheck ([#282](https://github.com/Zxela/claude-monitor/issues/282)) ([9d552cb](https://github.com/Zxela/claude-monitor/commit/9d552cb01c5f906297ea8243df5e3fc46c02f11f))
* **docker:** make the image build and reachable, and build it in CI ([#285](https://github.com/Zxela/claude-monitor/issues/285)) ([2207b84](https://github.com/Zxela/claude-monitor/commit/2207b84225664504a7bc75bc0a3f4abf36e94d4d))
* **ingest:** stop silently dropping lines and failed batches ([#299](https://github.com/Zxela/claude-monitor/issues/299)) ([89077a4](https://github.com/Zxela/claude-monitor/commit/89077a4738f7c258ceef512644ef2d32123f0301))
* **install:** verify the tarball against the release's checksums.txt ([#301](https://github.com/Zxela/claude-monitor/issues/301)) ([d523dfe](https://github.com/Zxela/claude-monitor/commit/d523dfe2881f3a84cdf0d3f1692427c6de4bb4b8))
* **parser:** read thinking text and ignore Claude Code bookkeeping lines ([#292](https://github.com/Zxela/claude-monitor/issues/292)) ([5de5271](https://github.com/Zxela/claude-monitor/commit/5de52714a64ab4e4b056b920fc19d174bf4dcf06))
* **pipeline:** stop event, message and error counts growing on every restart ([#297](https://github.com/Zxela/claude-monitor/issues/297)) ([fe42a8d](https://github.com/Zxela/claude-monitor/commit/fe42a8df6bcbbefb118d0ab3393fc676695a97d7))
* **pricing:** add Claude 5.x model rates and reprice their stored events ([#283](https://github.com/Zxela/claude-monitor/issues/283)) ([ca17d41](https://github.com/Zxela/claude-monitor/commit/ca17d41b641163fb29e8afea7f2ca2c06eea139e))
* **security:** add CSP and nosniff headers; pin Swagger UI with SRI ([#290](https://github.com/Zxela/claude-monitor/issues/290)) ([2de90e0](https://github.com/Zxela/claude-monitor/commit/2de90e0e2eec425ae784d8531b44abb103190d0f))
* **security:** block DNS rebinding with a Host allowlist ([#286](https://github.com/Zxela/claude-monitor/issues/286)) ([6659c0d](https://github.com/Zxela/claude-monitor/commit/6659c0dfbeb5966f052b39520f1897fe2b3ac758))
* **security:** keep ~/.claude-monitor and history.db owner-only ([#288](https://github.com/Zxela/claude-monitor/issues/288)) ([8c44046](https://github.com/Zxela/claude-monitor/commit/8c44046586217a498687e718750418e3f64bf813))
* **store:** keep thinking and tool fields when a message spans several lines ([#310](https://github.com/Zxela/claude-monitor/issues/310)) ([2629ddf](https://github.com/Zxela/claude-monitor/commit/2629ddfe390e6878ba10f1b62a5ebafcf4a42d7e))
* **store:** stop keyless lines collapsing into one row and misfiling content ([#295](https://github.com/Zxela/claude-monitor/issues/295)) ([d2ba8cc](https://github.com/Zxela/claude-monitor/commit/d2ba8cc6878d8d06b4779dea44185d2889bd823e))
* **store:** stop startup re-ingest from undoing retention compaction ([#296](https://github.com/Zxela/claude-monitor/issues/296)) ([74551eb](https://github.com/Zxela/claude-monitor/commit/74551eb0552a926f38e8ae289b1d9803ef83087d))
* **web:** close replay on navigation and keep scrubbing responsive ([#305](https://github.com/Zxela/claude-monitor/issues/305)) ([4bee768](https://github.com/Zxela/claude-monitor/commit/4bee7683c5f66c932c66bcc2a085de5b39034ca6))
* **web:** escape session names and log-derived labels rendered as HTML ([#287](https://github.com/Zxela/claude-monitor/issues/287)) ([c0d3d26](https://github.com/Zxela/claude-monitor/commit/c0d3d26fcc2f56b2a6b310d46cae90d78b84fae1))
* **web:** keep table scroll and sidebar focus across live re-renders ([#306](https://github.com/Zxela/claude-monitor/issues/306)) ([cbca8fc](https://github.com/Zxela/claude-monitor/commit/cbca8fc4ca14afd4bae22c7b0654cd32eef65280))
* **web:** reload the feed after switching views with a session selected ([#289](https://github.com/Zxela/claude-monitor/issues/289)) ([455f5e5](https://github.com/Zxela/claude-monitor/commit/455f5e51bc24af97b0c338b30c4e40fdc834882e))
* **web:** session list counts and feed filter bugs ([#314](https://github.com/Zxela/claude-monitor/issues/314)) ([17c0abd](https://github.com/Zxela/claude-monitor/commit/17c0abd298c725c11f614ee9c261f0ed0e031794))
* **web:** stop screen readers announcing every event ([#303](https://github.com/Zxela/claude-monitor/issues/303)) ([97e9d14](https://github.com/Zxela/claude-monitor/commit/97e9d146c9a24a27eba5faa23bb6b6588276aa98))

## [3.8.5](https://github.com/Zxela/claude-monitor/compare/v3.8.4...v3.8.5) (2026-08-05)


### Bug Fixes

* **web:** define the missing type scale and stop views stacking in the shared mount ([#272](https://github.com/Zxela/claude-monitor/issues/272)) ([e7557eb](https://github.com/Zxela/claude-monitor/commit/e7557eb0f7f7052748397c3076d669a806414e2d))

## [3.8.4](https://github.com/Zxela/claude-monitor/compare/v3.8.3...v3.8.4) (2026-08-04)


### Bug Fixes

* **api:** correct OpenAPI spec drift and cover the per-repo 404 contract ([#262](https://github.com/Zxela/claude-monitor/issues/262)) ([d2abb41](https://github.com/Zxela/claude-monitor/commit/d2abb41ea38af35612e61987ddad67e4abf978e5))
* patched Go toolchain, enforced formatting, working hooks, and an OpenAPI conformance check ([#270](https://github.com/Zxela/claude-monitor/issues/270)) ([1d1fc7b](https://github.com/Zxela/claude-monitor/commit/1d1fc7bf26d943d4b1dec770e2276385c01bca00))
* unify reporting semantics (tool errors, windows, session counts) ([#256](https://github.com/Zxela/claude-monitor/issues/256)) ([d3f1c3d](https://github.com/Zxela/claude-monitor/commit/d3f1c3d9bdbd2b4b7ebf41711e5b07ad1c895487))

## [3.8.3](https://github.com/Zxela/claude-monitor/compare/v3.8.2...v3.8.3) (2026-06-12)


### Bug Fixes

* correct opus-4-8 pricing, heal inflated costs and restart-doubled error counts ([#253](https://github.com/Zxela/claude-monitor/issues/253)) ([0702343](https://github.com/Zxela/claude-monitor/commit/070234343df2b0b92fe5762aa6d609e3f0f81f6f))

## [3.8.2](https://github.com/Zxela/claude-monitor/compare/v3.8.1...v3.8.2) (2026-06-12)


### Bug Fixes

* preserve history scroll across re-renders so paging doesn't jump to top ([#250](https://github.com/Zxela/claude-monitor/issues/250)) ([6fdcb9d](https://github.com/Zxela/claude-monitor/commit/6fdcb9d9d5ff3e3f9c6869f7a0fe4bbfad5e940f))

## [3.8.1](https://github.com/Zxela/claude-monitor/compare/v3.8.0...v3.8.1) (2026-06-12)


### Bug Fixes

* index the tool_use→tool_result self-join so tool/skill stats stop scanning whole sessions ([#247](https://github.com/Zxela/claude-monitor/issues/247)) ([3f6acf8](https://github.com/Zxela/claude-monitor/commit/3f6acf889e4b3103946ff0f8d149a3f199d6cc3e))

## [3.8.0](https://github.com/Zxela/claude-monitor/compare/v3.7.1...v3.8.0) (2026-06-12)


### Features

* add Claude Fable 5 model pricing ([#243](https://github.com/Zxela/claude-monitor/issues/243)) ([95662b6](https://github.com/Zxela/claude-monitor/commit/95662b6bc5c995fc3eb7256994bb4a2aa5b2b6b6))


### Bug Fixes

* serve reads from a concurrent read-only pool so API queries don't queue behind writes ([#245](https://github.com/Zxela/claude-monitor/issues/245)) ([d17ff7c](https://github.com/Zxela/claude-monitor/commit/d17ff7c70087e20ce21646931bf5488b61aa31bc))

## [3.7.1](https://github.com/Zxela/claude-monitor/compare/v3.7.0...v3.7.1) (2026-06-02)


### Bug Fixes

* clear low/nit follow-ups from the workflow-logging audit ([#222](https://github.com/Zxela/claude-monitor/issues/222)) ([#240](https://github.com/Zxela/claude-monitor/issues/240)) ([6bcfd6d](https://github.com/Zxela/claude-monitor/commit/6bcfd6d006ece385482b87cb7b6a5749d019ebcd))

## [3.7.0](https://github.com/Zxela/claude-monitor/compare/v3.6.1...v3.7.0) (2026-06-01)


### Features

* surface skill & tool usage (feed legibility, analytics, history) ([#237](https://github.com/Zxela/claude-monitor/issues/237)) ([423b42d](https://github.com/Zxela/claude-monitor/commit/423b42d2daf279fa2f706ddddd1ee08cc8a8ddfd))


### Bug Fixes

* harden repo-attribution follow-ups from [#233](https://github.com/Zxela/claude-monitor/issues/233) review ([#236](https://github.com/Zxela/claude-monitor/issues/236)) ([7bcbeec](https://github.com/Zxela/claude-monitor/commit/7bcbeeca458bc71c8d9810a248acf362c7245a64))

## [3.6.1](https://github.com/Zxela/claude-monitor/compare/v3.6.0...v3.6.1) (2026-06-01)


### Bug Fixes

* harden repo attribution — start-pin, parent inheritance, stable cwd ([#233](https://github.com/Zxela/claude-monitor/issues/233)) ([4605cf5](https://github.com/Zxela/claude-monitor/commit/4605cf52167fc19a5628dbd15f1f47689ba4ee01))

## [3.6.0](https://github.com/Zxela/claude-monitor/compare/v3.5.2...v3.6.0) (2026-05-31)


### Features

* add Cost by Session analytics breakdown; mark Cost by Repo approximate ([93ea169](https://github.com/Zxela/claude-monitor/commit/93ea169a8a61f3c28a1b26e027db56313424a559))
* Cost by Session analytics (default); mark Cost by Repo approximate ([723c1a8](https://github.com/Zxela/claude-monitor/commit/723c1a8f66716128b4abd98c29b419747327398a))

## [3.5.2](https://github.com/Zxela/claude-monitor/compare/v3.5.1...v3.5.2) (2026-05-31)


### Bug Fixes

* correct windowed stats accuracy (P0) + UI bug sweep from feature audit ([77da8aa](https://github.com/Zxela/claude-monitor/commit/77da8aa3fc612cfcc8e9e4e160261056508ad672))
* resolve remaining audit backlog — backfills, search/FTS, history, counts, API ([e9af5e5](https://github.com/Zxela/claude-monitor/commit/e9af5e5e9f4c0e3da9de2501970a506069698530))
* windowed stats accuracy (P0) + UI bug sweep from automated feature audit ([312172a](https://github.com/Zxela/claude-monitor/commit/312172a2a491ed4ac94c808c354261854db76ab4))

## [3.5.1](https://github.com/Zxela/claude-monitor/compare/v3.5.0...v3.5.1) (2026-05-30)


### Bug Fixes

* add missing strings import in handlers.go ([#224](https://github.com/Zxela/claude-monitor/issues/224)) ([79e4554](https://github.com/Zxela/claude-monitor/commit/79e45549131658f593a8e5c665707a31d017057b))

## [3.5.0](https://github.com/Zxela/claude-monitor/compare/v3.4.0...v3.5.0) (2026-05-30)


### Features

* workflow/subagent attribution, first-class workflow logging, and audit cleanup ([#221](https://github.com/Zxela/claude-monitor/issues/221)) ([3dabc65](https://github.com/Zxela/claude-monitor/commit/3dabc65be851871c44bd4bbb36e8e68053db4802))

## [3.4.0](https://github.com/Zxela/claude-monitor/compare/v3.3.3...v3.4.0) (2026-04-25)


### Features

* split History 'Name' column into Session + Project ([69fa253](https://github.com/Zxela/claude-monitor/commit/69fa25300959decbcab1940ed69d4643f7cde952))


### Bug Fixes

* decouple live stats from windowed stats in topbar ([2139e0b](https://github.com/Zxela/claude-monitor/commit/2139e0b45abdcaeece705b3c9bd903aa085e8b7d))
* topbar live/windowed clarity + history session/project split ([ca37e58](https://github.com/Zxela/claude-monitor/commit/ca37e58dae42e5baa359b177f17da8c963b94af4))

## [3.3.3](https://github.com/Zxela/claude-monitor/compare/v3.3.2...v3.3.3) (2026-04-16)


### Bug Fixes

* add pull-requests: write permission to build-binaries job ([99796d6](https://github.com/Zxela/claude-monitor/commit/99796d6d48ff3e9f1cd4ee1166d701d1a663556d))
* add pull-requests: write to build-binaries job ([525b68a](https://github.com/Zxela/claude-monitor/commit/525b68a2547360bc49cb786d4f6fd03cb02b54d2))

## [3.3.2](https://github.com/Zxela/claude-monitor/compare/v3.3.1...v3.3.2) (2026-04-16)


### Bug Fixes

* add missing model pricing for Opus 4.5/4.7 and suppress synthetic warning ([2640c01](https://github.com/Zxela/claude-monitor/commit/2640c015107e9c50e660734bbedc2adbb22b30c5))
* add missing model pricing for Opus 4.5/4.7, suppress synthetic warning ([77de6ad](https://github.com/Zxela/claude-monitor/commit/77de6adefea5e21c6f5d6be87746070ed5fb683a))
* Homebrew tap not updated on releases ([c16a529](https://github.com/Zxela/claude-monitor/commit/c16a52900ee530998e88e13df2af63c17dc7fcde))
* Homebrew tap not updated on releases ([#206](https://github.com/Zxela/claude-monitor/issues/206)) ([cec947c](https://github.com/Zxela/claude-monitor/commit/cec947c0bb87bdc14cece08a230ae94be515c2e9))

## [3.3.1](https://github.com/Zxela/claude-monitor/compare/v3.3.0...v3.3.1) (2026-04-16)


### Bug Fixes

* handle all toolUseResult shapes — string, array, and object ([276634c](https://github.com/Zxela/claude-monitor/commit/276634cc8722a5b65a8bb153647703d944cc6abf))

## [3.3.0](https://github.com/Zxela/claude-monitor/compare/v3.2.0...v3.3.0) (2026-04-16)


### Features

* add /api/search/combined endpoint that falls back to full scan ([9c2e719](https://github.com/Zxela/claude-monitor/commit/9c2e71930f4800edc4a6cc1cbeb061781ac777d1))
* deep dive fixes — combined search, configurable preview length ([87f9b5d](https://github.com/Zxela/claude-monitor/commit/87f9b5d6fbdef428d74ef263118a73830a7f2820))
* make content preview length configurable via settings API ([505fe4b](https://github.com/Zxela/claude-monitor/commit/505fe4b252b1e11a2fb9c70c416213b70a181140))

## [3.2.0](https://github.com/Zxela/claude-monitor/compare/v3.1.3...v3.2.0) (2026-04-16)


### Features

* add session-spanning budget windows with time-window selector ([744ec0c](https://github.com/Zxela/claude-monitor/commit/744ec0c1e1e22e2d4383269e7af4372d01358728))
* broadcast dropped-events warning to UI when event buffer fills ([53d0bfc](https://github.com/Zxela/claude-monitor/commit/53d0bfc06d7a1c9cbbc39dffc82b4d54236ef4b6))
* capture and display extended thinking content in feed ([cb1d55c](https://github.com/Zxela/claude-monitor/commit/cb1d55c2efd6cae9fe20a0e97de3075f685d17d4))
* dynamic pricing table loaded from SQLite with warn-on-unknown-model ([6a0ea7c](https://github.com/Zxela/claude-monitor/commit/6a0ea7c163448da226c16b2b5b859587dbb5441e))


### Bug Fixes

* address code review issues in dynamic pricing — deterministic prefix match, price validation, error handling ([903f666](https://github.com/Zxela/claude-monitor/commit/903f6660408d87b925356ac56f371018ec3d72b0))
* call resolvePendingLinks after Upsert, not before ([ebb6750](https://github.com/Zxela/claude-monitor/commit/ebb67506e7c1eb3bea77f92d658e98219169e8c7))
* handle string-typed toolUseResult without crashing parser ([6457506](https://github.com/Zxela/claude-monitor/commit/6457506cd48ca1caa0c4f2087ef93b8dfba39491))
* narrow heuristic error detection to reduce false positives ([393ba38](https://github.com/Zxela/claude-monitor/commit/393ba38a56f487015667a663e0b09dded1abce91))
* prefer parentUuid over file-path inference for subagent session linking ([46866c8](https://github.com/Zxela/claude-monitor/commit/46866c89e11e3049744ea4fe259d49b3b9c0cc63))
* resolve test failure and staticcheck lint error ([03b9b71](https://github.com/Zxela/claude-monitor/commit/03b9b71904a4e09b582c72b42456e876e9f8c790))
* use single click handler on dropped-events dismiss button ([4c3b020](https://github.com/Zxela/claude-monitor/commit/4c3b0204a61225951cf27c3a08ff8938051c4a15))

## [3.1.3](https://github.com/Zxela/claude-monitor/compare/v3.1.2...v3.1.3) (2026-04-16)


### Bug Fixes

* install script binary lookup, table view, replay UI, keyboard shortcuts ([1f76482](https://github.com/Zxela/claude-monitor/commit/1f7648274c210f12edf35a3cd0a0e3e45a478a01))
* resolve open bugs — install script, table view, replay UI, keyboard shortcuts ([f5fae5c](https://github.com/Zxela/claude-monitor/commit/f5fae5cb4d4445333049db0ae4647509370f5d03))

## [3.1.2](https://github.com/Zxela/claude-monitor/compare/v3.1.1...v3.1.2) (2026-04-11)


### Bug Fixes

* add ARIA attributes, canvas accessibility, color contrast, mobile panel ([87f790f](https://github.com/Zxela/claude-monitor/commit/87f790f6d5b54166951ecf68da905bc765f674f5))
* add ARIA attributes, canvas accessibility, color contrast, mobile panel ([e4a9cc5](https://github.com/Zxela/claude-monitor/commit/e4a9cc51e83d18659bfd7342b920708e5514fccf)), closes [#174](https://github.com/Zxela/claude-monitor/issues/174)
* budget notification debounce, notification feature detection, sidebar toggle, search close-on-click ([2ce97c0](https://github.com/Zxela/claude-monitor/commit/2ce97c0eaa50e873e237df4a85151bd03ddfab02)), closes [#181](https://github.com/Zxela/claude-monitor/issues/181)
* decompress compressed event content on read, fix LoadMessageDedup SQL ([f057ef7](https://github.com/Zxela/claude-monitor/commit/f057ef75f5bedd08a97dfa8728af3d029568f549))
* decompress compressed event content on read, fix LoadMessageDedup SQL ([fa2abeb](https://github.com/Zxela/claude-monitor/commit/fa2abebac0b4c418d7ee06dc7eb676d044b3d30b)), closes [#169](https://github.com/Zxela/claude-monitor/issues/169)
* docker non-root user, .dockerignore, swagger redirect, favicon ([5c3114a](https://github.com/Zxela/claude-monitor/commit/5c3114accca26e1df997635314b0863a10d054b6))
* docker non-root user, .dockerignore, swagger redirect, favicon ([ce7c624](https://github.com/Zxela/claude-monitor/commit/ce7c62424a8ecf28e74bcdc5ccf7ecac59b90cb1)), closes [#172](https://github.com/Zxela/claude-monitor/issues/172)
* eliminate race condition in GracefulStop by routing shutdown through Run goroutine ([cbd46f3](https://github.com/Zxela/claude-monitor/commit/cbd46f3b327e2137213796170cc16b877ef1600f))
* help overlay escape key, focus trap, and close button ([c9b38a1](https://github.com/Zxela/claude-monitor/commit/c9b38a1c391032ec58653e94c9976b34f799e65c))
* help overlay escape key, focus trap, and close button ([a8e9c46](https://github.com/Zxela/claude-monitor/commit/a8e9c462032fd5d6fede890e1650107bb2367caf)), closes [#167](https://github.com/Zxela/claude-monitor/issues/167)
* homebrew formula binary name and makefile ldflags ([d67dbb1](https://github.com/Zxela/claude-monitor/commit/d67dbb1466d380c12cf441d52d057cc8e4109663))
* homebrew formula binary name, version sync, and makefile ldflags ([add46d5](https://github.com/Zxela/claude-monitor/commit/add46d501b1fc4b2fffa47c0cd2a48758c0a0e1c)), closes [#179](https://github.com/Zxela/claude-monitor/issues/179)
* prevent hub broadcast from blocking pipeline, add graceful shutdown ([882bff3](https://github.com/Zxela/claude-monitor/commit/882bff31805d6bf24ae2a62707879c77cdce2f05))
* prevent hub broadcast from blocking pipeline, add graceful shutdown ([9309a98](https://github.com/Zxela/claude-monitor/commit/9309a98dace9c9e395687a3757f7fb8b64236ad4)), closes [#171](https://github.com/Zxela/claude-monitor/issues/171)
* remove CORS middleware that reflected any Origin header ([8f33443](https://github.com/Zxela/claude-monitor/commit/8f334437766451e7357bcf4b7c46007505326f43))
* resolve all golangci-lint errors (errcheck, gocritic, gosimple) ([d640a10](https://github.com/Zxela/claude-monitor/commit/d640a10c66b24ed58fc67d7f07a5ea829af58206))
* stop session list from directly mutating shared state ([fdc0dbc](https://github.com/Zxela/claude-monitor/commit/fdc0dbc3fa5707ee76a396e21cd83471df55364a))
* stop session list from directly mutating shared state ([5926564](https://github.com/Zxela/claude-monitor/commit/5926564605febf75ba8377587b82fb15a2e7da9b)), closes [#170](https://github.com/Zxela/claude-monitor/issues/170)
* timeline view HiDPI hit-testing, close button, and listener cleanup ([671f8d2](https://github.com/Zxela/claude-monitor/commit/671f8d209798542dbd9d96e978e6eec63e40ee0f))
* timeline view HiDPI hit-testing, close button, and listener cleanup ([ffe7564](https://github.com/Zxela/claude-monitor/commit/ffe7564cddb7ab9ab3bca63579bcfe6cc0f5e594)), closes [#180](https://github.com/Zxela/claude-monitor/issues/180)
* trend data tests timezone sensitivity ([09b9335](https://github.com/Zxela/claude-monitor/commit/09b9335c4bf1bdcf6f6a7c888d7086432574025e))
* UX improvements — notification debounce, sidebar toggle, search close ([a8cce33](https://github.com/Zxela/claude-monitor/commit/a8cce334cfc03fcc376dfb46fde297a7435c1c13))


### Performance Improvements

* fix memory leaks, add debouncing, batch SQL flush ([81da544](https://github.com/Zxela/claude-monitor/commit/81da5441c4bc763543e909ed3d1ba0b3abaef561))
* fix memory leaks, add debouncing, batch SQL flush ([583c968](https://github.com/Zxela/claude-monitor/commit/583c968e1454eff501387c6661893bbf4974b604)), closes [#175](https://github.com/Zxela/claude-monitor/issues/175)

## [3.1.1](https://github.com/Zxela/claude-monitor/compare/v3.1.0...v3.1.1) (2026-04-09)


### Bug Fixes

* hub test race — drain buffered broadcast before assertion ([f896237](https://github.com/Zxela/claude-monitor/commit/f896237e6f6e49020fce2d50d5a85e6a8b450f48))

## [3.1.0](https://github.com/Zxela/claude-monitor/compare/v3.0.2...v3.1.0) (2026-04-09)


### Features

* **web:** add ESLint and Prettier with consistent formatting ([#156](https://github.com/Zxela/claude-monitor/issues/156)) ([aa397cb](https://github.com/Zxela/claude-monitor/commit/aa397cb01e92a6c3586412e115b3c5719f67b418))


### Bug Fixes

* add assertions to TestUpsert_ThreadSafe instead of discarding result ([#146](https://github.com/Zxela/claude-monitor/issues/146)) ([c35a36e](https://github.com/Zxela/claude-monitor/commit/c35a36e516dff370e7c476e7af9842e298649912))
* add Docker HEALTHCHECK for container orchestration support ([#147](https://github.com/Zxela/claude-monitor/issues/147)) ([c00e0fa](https://github.com/Zxela/claude-monitor/commit/c00e0facab0b973b462b6aff972d3d400cdf080f))
* extract populateMetaCacheForTest helper to avoid direct field manipulation in pipeline tests ([#151](https://github.com/Zxela/claude-monitor/issues/151)) ([1c30300](https://github.com/Zxela/claude-monitor/commit/1c303003d093ad8af04b84a61bea57155942b0c8))
* harden debug code check and add golangci-lint to CI ([#153](https://github.com/Zxela/claude-monitor/issues/153)) ([3fb9c49](https://github.com/Zxela/claude-monitor/commit/3fb9c4921a0a0406bbb2d206edf6a1da3ac8407e))
* improve watcher error handling and stale file cleanup performance ([#148](https://github.com/Zxela/claude-monitor/issues/148)) ([821051c](https://github.com/Zxela/claude-monitor/commit/821051c55e94aca1f42c3936c03c4af75feb2ef4))
* pin vite and chart.js versions to exact semver ([#152](https://github.com/Zxela/claude-monitor/issues/152)) ([2f430c2](https://github.com/Zxela/claude-monitor/commit/2f430c237227bbda9c58c81bab975349b471470e))
* pipeline + session improvements — log resolver errors, extract helpers, encapsulate dedup state ([#157](https://github.com/Zxela/claude-monitor/issues/157)) ([5a81452](https://github.com/Zxela/claude-monitor/commit/5a81452ca2506fd90009ae010a0c67c589dcf3db))
* wrap store errors, log rollback failures, extract TrendData helpers ([#155](https://github.com/Zxela/claude-monitor/issues/155)) ([e7e260e](https://github.com/Zxela/claude-monitor/commit/e7e260ef3621ed426a35b93a7dd3bf1c8ebeddc0))

## [3.0.2](https://github.com/Zxela/claude-monitor/compare/v3.0.1...v3.0.2) (2026-04-09)


### Bug Fixes

* move binary build into CI workflow to fix GITHUB_TOKEN event suppression ([#141](https://github.com/Zxela/claude-monitor/issues/141)) ([7ce4ac6](https://github.com/Zxela/claude-monitor/commit/7ce4ac6ac940f3c906b2bae6f7c467758a959f3e))

## [3.0.1](https://github.com/Zxela/claude-monitor/compare/v3.0.0...v3.0.1) (2026-04-09)


### Bug Fixes

* Phase 5 — UI polish, feed layout, graceful shutdown, percentile sort ([#139](https://github.com/Zxela/claude-monitor/issues/139)) ([f7293cc](https://github.com/Zxela/claude-monitor/commit/f7293ccb6bf7a3e3615a9ebefd4415af56175b3d))

## [3.0.0](https://github.com/Zxela/claude-monitor/compare/v2.2.0...v3.0.0) (2026-04-09)


### ⚠ BREAKING CHANGES

* major version bump to v2.0.0

### Features

* --docker auto-discovery of container .claude/projects mounts ([#11](https://github.com/Zxela/claude-monitor/issues/11)) ([535fc8b](https://github.com/Zxela/claude-monitor/commit/535fc8b29f28ce9d5d68d3ddf50e1cb5c44f8534))
* accessibility pass — focus rings, reduced motion, semantic HTML ([9baa262](https://github.com/Zxela/claude-monitor/commit/9baa26270e7c2386fa085fa931768b6a14bbe421))
* add --broadcast flag as shorthand for --bind 0.0.0.0 ([52b869b](https://github.com/Zxela/claude-monitor/commit/52b869b55bacede756fc0ff9f93f69ecf7f7f90b))
* add 'migrate' subcommand (status, rollback, up) ([352e820](https://github.com/Zxela/claude-monitor/commit/352e820fc4515c29f7c4d8ee4a9a5d8b7c0a546f))
* add /api/projects endpoint ([b844d04](https://github.com/Zxela/claude-monitor/commit/b844d0458ee183ea9b2c204143df271ad7e1c2d0))
* add /api/sessions/grouped endpoint with time buckets ([195fdba](https://github.com/Zxela/claude-monitor/commit/195fdbab5e5b4283f761ac29ad7f8eac317ed257))
* add /api/stats endpoint with server-side merge of history and live data ([bfd1d4f](https://github.com/Zxela/claude-monitor/commit/bfd1d4fee5fe7e31fc63a23103e4bc2671fabebd))
* add /api/version endpoint ([85fe021](https://github.com/Zxela/claude-monitor/commit/85fe02144ba0dc5601b15a89341f62b8bef6d8dc))
* add adaptive polling for recently-active session files ([#129](https://github.com/Zxela/claude-monitor/issues/129)) ([c6b507c](https://github.com/Zxela/claude-monitor/commit/c6b507cdd48f53d708e4d2fefbd68b651cb5d315)), closes [#103](https://github.com/Zxela/claude-monitor/issues/103)
* add agent display type, fix tool_use expand, fix tool_result parsing ([e1391a3](https://github.com/Zxela/claude-monitor/commit/e1391a3c0ade0f2b68446a29305f02982a4cea3a))
* add agent sequence view with Graph/Sequence toggle ([5696ba0](https://github.com/Zxela/claude-monitor/commit/5696ba05658075fcd4113f89eb75ee3f2278ff15))
* add AggregateStats, GetSessionSnapshots, and cache_hit_pct to SaveSession ([bf34c8f](https://github.com/Zxela/claude-monitor/commit/bf34c8f992535f315b37d6a86956c14ff52fbcf9))
* add budget popover with localStorage persistence ([54b4acb](https://github.com/Zxela/claude-monitor/commit/54b4acb6f73d040b08b1555d9f0ca2a1d6db591e))
* add cache hit % column to history view ([a3aae7e](https://github.com/Zxela/claude-monitor/commit/a3aae7ec828c40ccdacd2ea2708d1926db425a28))
* add Canvas 2D force-directed graph view ([787e0ad](https://github.com/Zxela/claude-monitor/commit/787e0ad0bea28c5a952914fad2098a5b41ab2d16))
* add Canvas 2D timeline/waterfall view with zoom and pan ([3713608](https://github.com/Zxela/claude-monitor/commit/37136082d3df2c57e99ab96d4de168513c23cb90))
* add centralized state management module ([4a4a052](https://github.com/Zxela/claude-monitor/commit/4a4a052960869ff6ef5ed16224fcb6b0e6953778))
* add feed entry and replay styles ([654ba68](https://github.com/Zxela/claude-monitor/commit/654ba689b179c0abefbd221b5df2c25b361ab501))
* add feed grouping for tool calls and parent/child session hierarchy ([3c642a7](https://github.com/Zxela/claude-monitor/commit/3c642a70a6437e639357980e4fa61cb1867b9924))
* add feed, replay, and budget state fields ([b1cbd94](https://github.com/Zxela/claude-monitor/commit/b1cbd9414deb735b2257c7e7ffb28621aa4702c6))
* add help overlay with keyboard shortcuts ([143cbc9](https://github.com/Zxela/claude-monitor/commit/143cbc99412b43cadc71c0809cc49ceca3a0e907))
* add history view with sortable columns ([5a7d6a0](https://github.com/Zxela/claude-monitor/commit/5a7d6a00da4cdbc65addc55986a276b95075138d))
* add install script with macOS quarantine fix ([5ac05c0](https://github.com/Zxela/claude-monitor/commit/5ac05c0de3c902acc5994e499f0fc797595ab1f2))
* add internal/update package for GitHub release checking ([90fd598](https://github.com/Zxela/claude-monitor/commit/90fd5981acc6bd5afeb813e506c88da992df34db))
* add keyboard navigation — ↑↓ focus, Enter select, ←→ expand/collapse ([b6a7754](https://github.com/Zxela/claude-monitor/commit/b6a775490be42821de44ecad5228b9480a4247b9))
* add live feed panel with type filters ([dea75f4](https://github.com/Zxela/claude-monitor/commit/dea75f43535ebc17d4c259e4bbc6ac71a4883a65))
* add Makefile for unified build commands ([eb29e80](https://github.com/Zxela/claude-monitor/commit/eb29e809624639e487778c8b8b3639b5da9ab035))
* add Makefile targets for migration management ([c9d4b37](https://github.com/Zxela/claude-monitor/commit/c9d4b3710a6a522fa6721b9804678892f1276c02))
* add migration 002 — parent_id column for subagent grouping ([f411841](https://github.com/Zxela/claude-monitor/commit/f411841e38ad52ba238b05df4b74c4fbe1389370))
* add migration 004 for cache_hit_pct column ([303be83](https://github.com/Zxela/claude-monitor/commit/303be833da42e20e5cec9ebecb3405121f01b02e))
* add migration registry with RunUp, RunDown, Status ([60b1d66](https://github.com/Zxela/claude-monitor/commit/60b1d66faa8715ba02c6fc0b5cf8ba729847426d))
* add OpenAPI spec, comprehensive API tests, --swagger flag ([cd7ef82](https://github.com/Zxela/claude-monitor/commit/cd7ef8247cb911103b249f3e52c1dc9f552a172b))
* add parentId to HistoryRow and historyShowSubagents state ([30aef8d](https://github.com/Zxela/claude-monitor/commit/30aef8d893d23366544477e5b2356b778f9af0bc))
* add per-model pricing lookup for cost calculation ([0a38777](https://github.com/Zxela/claude-monitor/commit/0a38777d7c18290610a4ca6984015dfee7f9d08a))
* add projectName to search results ([fe11ddf](https://github.com/Zxela/claude-monitor/commit/fe11ddf78d34d445448a3ce4e9e5785d400abdeb))
* add replay panel with SSE stream and scrubber ([999b970](https://github.com/Zxela/claude-monitor/commit/999b97053d8e00fcea34098103f398fdf3b62dcd))
* add scroll lock button and back-to-feed link ([e2f9169](https://github.com/Zxela/claude-monitor/commit/e2f91691747c08d1a7efab1691f339b4f4740faf))
* add search component with command-palette dropdown ([8670e54](https://github.com/Zxela/claude-monitor/commit/8670e54d7ff1aa37ad829e1dcaf3811662300cc5))
* add session card component (expanded + compact variants) ([9171808](https://github.com/Zxela/claude-monitor/commit/9171808b9d77504e1ad96db3961f9841517930f5))
* add session status tracking, StopReason extraction, thinking block support, and UI status badges ([164c079](https://github.com/Zxela/claude-monitor/commit/164c079186b34a2db1cd080725fded0583437cce))
* add shared message renderer for feed and replay ([0ea7a11](https://github.com/Zxela/claude-monitor/commit/0ea7a1185e49986512036b12bdc28ec0de86ff7c))
* add sortable table view ([d640f79](https://github.com/Zxela/claude-monitor/commit/d640f798b4ec04564c4afe90b0ba6da5d621ea69))
* add Stats type, fetchStats API, and stats/statsWindow state fields ([7ce388f](https://github.com/Zxela/claude-monitor/commit/7ce388fd251e11ad570090a106e88a5d2a3e3f3c))
* add styles for graph, table, history, budget, and help ([4d9eeb7](https://github.com/Zxela/claude-monitor/commit/4d9eeb7db7ce0e6996580c29e86d4c831256a260))
* add time-grouped session list component ([4e04cac](https://github.com/Zxela/claude-monitor/commit/4e04cacb10a2994ad954eca4e8483ee7cc4a19e3))
* add toolUseMap in feed-panel and toolUseId fields to ParsedMessage ([5941a82](https://github.com/Zxela/claude-monitor/commit/5941a824d8e7134a29594098c37a536ab86eff96))
* add top bar component with stats and search ([37702f8](https://github.com/Zxela/claude-monitor/commit/37702f81ac6bd313c6dcd3dad6e570a8f3f46c34))
* add TypeScript types and API client ([3b76ab4](https://github.com/Zxela/claude-monitor/commit/3b76ab46d2bad6ef53ab3d04a641e56bf74a4e3a))
* add version variable and --version flag ([f334778](https://github.com/Zxela/claude-monitor/commit/f3347785ddab6a3d57c8e93510611f61ee49ec58))
* add WebSocket client with auto-reconnect ([95a5ecd](https://github.com/Zxela/claude-monitor/commit/95a5ecd73f058da6afce3aa7fee0b0f325628bcc))
* agent dependency graph with force-directed layout ([266be36](https://github.com/Zxela/claude-monitor/commit/266be364f40abd043431b0bda754d3ba6edeaabf))
* Agent Swarm HQ — status-aware graph with attention tracking ([#87](https://github.com/Zxela/claude-monitor/issues/87)) ([8f1d936](https://github.com/Zxela/claude-monitor/commit/8f1d936757ebdbace20bced60cfc4cab7bb37198))
* auto-enable Docker discovery when socket exists ([5308ba8](https://github.com/Zxela/claude-monitor/commit/5308ba840257931fb4b31939b5c6b0bf24a81781))
* batch 1 — visual refresh, URL state, multi-session feed, current tool display ([5bca183](https://github.com/Zxela/claude-monitor/commit/5bca183927decc7e7cbad97148ff4ae54c6842ac))
* batch 2 — error tracking, error badges, feed panel actions, working count ([5f73c2b](https://github.com/Zxela/claude-monitor/commit/5f73c2b8639996d20fa12f72e728b01f7afdc277))
* batch 3 — stuck agent detection, stop button, health monitoring ([fe1f33b](https://github.com/Zxela/claude-monitor/commit/fe1f33b225142365c0f570d58c2538e08e479582))
* batch 4 — keyboard navigation, replay controls, search highlighting, filter solo mode ([78c0973](https://github.com/Zxela/claude-monitor/commit/78c09739d5df99bb1942f0e1a587d2eb216b63f0))
* batch 5 — responsive layout, accessibility, cost velocity metric ([1011580](https://github.com/Zxela/claude-monitor/commit/1011580582a35bbd9fc7dd3f19e0446706b3ad6c))
* batch 6 — history persistence, outcome tracking, notifications, comparison table, task descriptions ([8bd785c](https://github.com/Zxela/claude-monitor/commit/8bd785c5b78bcf64a8b52cc6434b3aea38288a9f))
* bootstrap session stats from historical JSONL on startup ([5589344](https://github.com/Zxela/claude-monitor/commit/5589344c75c5c83d3fd9f1bdcfdd97f916a36655))
* browser notifications for budget exceeded and agent errors ([6c6c5aa](https://github.com/Zxela/claude-monitor/commit/6c6c5aa8c8a5e72725776916b7a586ca84dfb234))
* budget alerts — configurable spend threshold with visual warning ([258c6ca](https://github.com/Zxela/claude-monitor/commit/258c6cab1e8a961f77fd8c04ef4192b1bf81e38d))
* burn rate gauge with cost intelligence panel ([#86](https://github.com/Zxela/claude-monitor/issues/86)) ([49370ec](https://github.com/Zxela/claude-monitor/commit/49370ec07114e752c983956edd9f177527a1dd2c))
* capture all dropped JSONL fields — tool durations, agent stats, system summaries ([1f8161e](https://github.com/Zxela/claude-monitor/commit/1f8161e0877e3ebdeeecbc9815d129c9ac724db9))
* check for updates on startup, broadcast via WebSocket ([16d73fa](https://github.com/Zxela/claude-monitor/commit/16d73facce796dfc50470f25f35508cca65e7698))
* classify Agent tool calls as 'agent' type, add click-to-navigate to subagent ([04af71a](https://github.com/Zxela/claude-monitor/commit/04af71a4e54a6fa39e032f7e04615b9ed53b59ec))
* collapsible sidebar with toggle button ([5c60a3d](https://github.com/Zxela/claude-monitor/commit/5c60a3da736772f3d70a94b6066b94ab5749e8a8))
* consolidate typography and color system ([3b1ee45](https://github.com/Zxela/claude-monitor/commit/3b1ee4535e9da1fbeb369ad99a34d17120dec7c8))
* cost & token analytics dashboard ([#84](https://github.com/Zxela/claude-monitor/issues/84)) ([0838b50](https://github.com/Zxela/claude-monitor/commit/0838b50248c372fb69cb822fa5f8a7d2fa1431a8))
* cost breakdown popover with donut chart, token bars, top sessions ([d831fa1](https://github.com/Zxela/claude-monitor/commit/d831fa1f5cdb0f7fb5be98a6348af4d9d8b1ee59))
* cross-session search — search all session content from the top bar ([d9c5ea3](https://github.com/Zxela/claude-monitor/commit/d9c5ea34bb43677460751c0e38e5353f62d7bcf0))
* CSV export, tool result inheritance, card animations, stat tooltips ([e3a5d79](https://github.com/Zxela/claude-monitor/commit/e3a5d79032dc78a405af2e720d6a278c1ec9df7f))
* data model v2 — schema, pipeline, and API redesign ([fd242be](https://github.com/Zxela/claude-monitor/commit/fd242be0503229ef1d98c10c728ccdcb2f8c2782))
* data model v2 — schema, pipeline, and API redesign ([#80](https://github.com/Zxela/claude-monitor/issues/80)) ([fd242be](https://github.com/Zxela/claude-monitor/commit/fd242be0503229ef1d98c10c728ccdcb2f8c2782))
* data model v2 foundation (Phase 1+2) ([f44a047](https://github.com/Zxela/claude-monitor/commit/f44a047caee5e4700be14b3206115b1392f2eb9a))
* differentiate status animations and improve scroll-lock positioning ([1255085](https://github.com/Zxela/claude-monitor/commit/1255085122665e4d9fa1b1f3f17ebc8353e776b1))
* expandable feed entries and improved session selection ([adbced2](https://github.com/Zxela/claude-monitor/commit/adbced28e46eea50e7689ec86b52dc1a3b2e25ba))
* expose watcher DroppedEvents counter in /health and /api/stats endpoints ([#130](https://github.com/Zxela/claude-monitor/issues/130)) ([826d470](https://github.com/Zxela/claude-monitor/commit/826d470dac8296cfe21359113c3c30f3b68f30cc)), closes [#99](https://github.com/Zxela/claude-monitor/issues/99)
* extract tool result content instead of showing [tool_result] ([26c15f6](https://github.com/Zxela/claude-monitor/commit/26c15f69a33271d8105f3e0c3f602ed91e2c6b39))
* feed panel shows all sessions by default (multi-session mode) ([62a03de](https://github.com/Zxela/claude-monitor/commit/62a03de175d3bfa0a53ad87a3390d6ca94e3a3f8))
* feed type filters — toggle visibility of user/assistant/tools/results/hooks ([c29c054](https://github.com/Zxela/claude-monitor/commit/c29c054a4bdd1d54e570c0f1e8a950649a600e2c))
* feed UX improvements — hover grouping, turn summaries, sidebar fixes ([4e1c1e0](https://github.com/Zxela/claude-monitor/commit/4e1c1e0fc190069b012662df06687fd292c5c815))
* frontend types and components update (Tasks [#9](https://github.com/Zxela/claude-monitor/issues/9), [#10](https://github.com/Zxela/claude-monitor/issues/10)) ([e6ed525](https://github.com/Zxela/claude-monitor/commit/e6ed5255d793fc5924c6ec73b86ea553c31e1a50))
* group subagent sessions under parents in history view ([836d4c3](https://github.com/Zxela/claude-monitor/commit/836d4c3a8f5e1aa080630410a12f26d7d377e434))
* hide idle subagents from active panel after 5 minutes ([ed2b9af](https://github.com/Zxela/claude-monitor/commit/ed2b9afb11384bea637eabe27d6619b2d3538a0d))
* hook events, agent/skill detail, and improved feed ([10d99c8](https://github.com/Zxela/claude-monitor/commit/10d99c8a0e392f4a4b3e80d9381e3dd66fdbe4e4))
* idle subagent toggle, stop committing build assets ([38a4a38](https://github.com/Zxela/claude-monitor/commit/38a4a38720aadb3f2fb8050a302cfa6ac033ee74))
* improved top bar stats — active count, total spend, active cost, smarter cost formatting ([5189e33](https://github.com/Zxela/claude-monitor/commit/5189e33d4ffaacc3cce6f73b1e0d02f65dfae882))
* initialize Vite + TypeScript frontend scaffold ([02d35ca](https://github.com/Zxela/claude-monitor/commit/02d35cac43997b765465e55cf62274bc3dc2fa2c))
* inline pixel sprites in session cards + cost rate per session ([ff0aa6a](https://github.com/Zxela/claude-monitor/commit/ff0aa6a8664c9f79e33673819c17dfc737edee38))
* keyboard shortcuts and help overlay ([d78ca8b](https://github.com/Zxela/claude-monitor/commit/d78ca8b9c77f3187d9ea8ff2d53ae64bddfddbd7))
* link team agents to team lead session as children ([ba0a65d](https://github.com/Zxela/claude-monitor/commit/ba0a65de03c3f9ac0a46d5b46a56d5d16b02335b))
* load recent messages when selecting a session ([2c1c331](https://github.com/Zxela/claude-monitor/commit/2c1c331a30b4e210c0586648f66fe03c9b4c09fd))
* missing API endpoints + automatic retention compaction ([6824ba4](https://github.com/Zxela/claude-monitor/commit/6824ba4ba32c525a6ab8d4c5550c2378daebb108))
* persist and return parent_id in session history ([7c37074](https://github.com/Zxela/claude-monitor/commit/7c37074ac71e4db2aec5ff18b29f214c09ad6e8c))
* persist session/view in URL hash, restore on load ([72dd24a](https://github.com/Zxela/claude-monitor/commit/72dd24a3c25fc10a11e4aee6774555ff54dce15f))
* persist ToolUseIDs + per-event metadata in DB ([#111](https://github.com/Zxela/claude-monitor/issues/111), [#112](https://github.com/Zxela/claude-monitor/issues/112)) ([#134](https://github.com/Zxela/claude-monitor/issues/134)) ([8e4eee1](https://github.com/Zxela/claude-monitor/commit/8e4eee1942f8b78180d339e12ebbadca3dc25ff4))
* phase 1 polish — QA fixes, Homebrew, Claude Code hook ([#88](https://github.com/Zxela/claude-monitor/issues/88)) ([8a194f8](https://github.com/Zxela/claude-monitor/commit/8a194f8b36297a2fa190c57208cd1002d1f80446))
* pipeline package — staged event processing (Task [#6](https://github.com/Zxela/claude-monitor/issues/6)) ([223c7a2](https://github.com/Zxela/claude-monitor/commit/223c7a2a7dc977ebad5e8e88972251118016fbb0))
* production readiness overhaul — security, performance, UX, and architecture ([6887256](https://github.com/Zxela/claude-monitor/commit/688725631501baab656b456e8cc4fd6eb09d1f2c))
* remove redundant table view, keep history as the single tabular view ([e7615b8](https://github.com/Zxela/claude-monitor/commit/e7615b8bc82e72cda190d133e4d6c1a34fe5d18d))
* rename toggle to Minimize all, default subagents collapsed ([90e037f](https://github.com/Zxela/claude-monitor/commit/90e037fea2fce9d8f1fd7b59c58fcaf8ee9f1aa7))
* replace CREATE TABLE with migration 1, integrate with store.Open ([b98873b](https://github.com/Zxela/claude-monitor/commit/b98873b76af48a05de3b2c523921ac690ff990f1))
* replace force-directed graph with horizontal DAG pipeline view ([fff2377](https://github.com/Zxela/claude-monitor/commit/fff237752351d97a6516e39573339275504d6c62))
* replace horizontal canvas Gantt chart with vertical HTML timeline ([c91c9b7](https://github.com/Zxela/claude-monitor/commit/c91c9b7a271ec26956b8430a0d421f4482bb066c))
* replay keyboard controls — Space play/pause, R restart, ←→ step ([ea2a0f5](https://github.com/Zxela/claude-monitor/commit/ea2a0f55f898608b4a6caa3c6e299fdee5d97985))
* responsive hamburger menu for topbar on mobile ([8601587](https://github.com/Zxela/claude-monitor/commit/8601587dfc775af310a0d03535c6b1d5e903afcd))
* responsive layout for mobile/tablet, first-time onboarding tooltip ([9b55e6e](https://github.com/Zxela/claude-monitor/commit/9b55e6e69a903a86966a52b5d26d3dc3eb179ecf))
* restore horizontal canvas timeline with improved bar sizing ([71304c6](https://github.com/Zxela/claude-monitor/commit/71304c6a1e16ccf1a11708e8f8ffe2b31a6a476d))
* rewrite frontend components to use /api/stats and totalCost ([a983e0e](https://github.com/Zxela/claude-monitor/commit/a983e0e0031b3d19f72fd2453ae79d73bcba4846))
* session card progressive disclosure, cost tiers, and breakdown filter ([1e01816](https://github.com/Zxela/claude-monitor/commit/1e01816df9e3190b4f8cc01b2320cf5cd45496fd))
* session filtering (active/recent/all), collapsible subagents, pixel view filter ([848d65f](https://github.com/Zxela/claude-monitor/commit/848d65f197ff21ce29ceb02cbffcecb5d9564266))
* session names, fix subagent linking, reduce WebSocket noise ([d2b66b4](https://github.com/Zxela/claude-monitor/commit/d2b66b4ce05a0f6afbec4275f4f012aed9a1df4e))
* session replay — scrub, play/pause, speed control ([#3](https://github.com/Zxela/claude-monitor/issues/3)) ([e1af1c2](https://github.com/Zxela/claude-monitor/commit/e1af1c20b41034e78891cf5efd9b4af8ff421261))
* session timeline waterfall view ([d947ce4](https://github.com/Zxela/claude-monitor/commit/d947ce4eb606ab8bb42c75407f343b658d332292))
* show current tool on cards, click error count to filter ([9d10e98](https://github.com/Zxela/claude-monitor/commit/9d10e9806ef71f7379ad6040c5ec88bfcfee5107))
* show dismissable update banner in web UI ([ac48cad](https://github.com/Zxela/claude-monitor/commit/ac48cad15b4dc7e08abfb61a5a6f4f5b99165dc1))
* show token/cache/error stats in compact cards, widen sidebar to 283px ([944040f](https://github.com/Zxela/claude-monitor/commit/944040f9870c89c34b4f646fc6ae7f4d34c0331b))
* show tool call details in feed — file paths, commands, patterns ([1e4e60b](https://github.com/Zxela/claude-monitor/commit/1e4e60b3339fceb174283d45605032699a1a5655))
* start time groups collapsed by default ([88bad34](https://github.com/Zxela/claude-monitor/commit/88bad340e99b27d2163ca2b043375d0e829a33c5))
* store layer rewrite for v2 schema (Task [#4](https://github.com/Zxela/claude-monitor/issues/4)) ([f9f7e2c](https://github.com/Zxela/claude-monitor/commit/f9f7e2c5e43e87b68c80bb80c9271b5072a565d1))
* switch release-please to manifest mode for v2.0.0 ([172f5c1](https://github.com/Zxela/claude-monitor/commit/172f5c10d82442a260d390fd5f2c3e033ddc55be))
* unify Session type across backend and frontend (Option 3) ([91ecaec](https://github.com/Zxela/claude-monitor/commit/91ecaecec82bd2301c65205c7c37714326fcc791))
* visual grouping of tool calls with their results ([6adf7c6](https://github.com/Zxela/claude-monitor/commit/6adf7c6b3e6fdab7abd741fb04f307fb91cfe91d))
* wire all components into main entry point ([d08f490](https://github.com/Zxela/claude-monitor/commit/d08f490b61dfa644e9b5dde28b3a58a238a59b84))
* wire feed, replay, graph, table, history, budget, help into main ([c4343e4](https://github.com/Zxela/claude-monitor/commit/c4343e4caac97ae2fd196c25c9a8baa9a3915c0e))
* wire pipeline into main.go, rewrite all API endpoints (Tasks [#7](https://github.com/Zxela/claude-monitor/issues/7), [#8](https://github.com/Zxela/claude-monitor/issues/8), [#11](https://github.com/Zxela/claude-monitor/issues/11)) ([625a6f3](https://github.com/Zxela/claude-monitor/commit/625a6f383b7fd277124b08d87df0e0b1e226a015))


### Bug Fixes

* 3 code review issues — Sunday grouping, FTS5 injection, dead replay cache ([6c4ec5f](https://github.com/Zxela/claude-monitor/commit/6c4ec5fd1c1ba78c83c4094a0de4433fac5efedf))
* active count consistency, session name truncation, timeline contrast ([faba672](https://github.com/Zxela/claude-monitor/commit/faba672a157423700bafd1c1ac3c67829092663f))
* add 5s timeout to search handler to prevent DoS ([51c703a](https://github.com/Zxela/claude-monitor/commit/51c703aeb67085d9ef5b834116f9c29e82d4ead6))
* add ARIA labels, roles, and keyboard support for accessibility ([9eb7452](https://github.com/Zxela/claude-monitor/commit/9eb74528c422fed76b4267b649685841e5e597a7))
* add debug logging for silently ignored JSON unmarshal errors ([#136](https://github.com/Zxela/claude-monitor/issues/136)) ([19cc4af](https://github.com/Zxela/claude-monitor/commit/19cc4af07549fa35dc363c5825b3f26624435fd1)), closes [#114](https://github.com/Zxela/claude-monitor/issues/114)
* add error handling to all API calls in api.ts ([940a784](https://github.com/Zxela/claude-monitor/commit/940a784e1a65394877ecf7f9edd0d070685e3cc6))
* add mutex to prevent race on prevActive/savedToHistory maps ([6ab214e](https://github.com/Zxela/claude-monitor/commit/6ab214ed44b8d814b5bb33e5aae535357e6967ed))
* add padding around inline sprites in session cards ([2c9bf36](https://github.com/Zxela/claude-monitor/commit/2c9bf36f67eccdef2faca0acb33fa900623bded8))
* add release/dispatch triggers so builds run on manual releases ([7d778c3](https://github.com/Zxela/claude-monitor/commit/7d778c379d12c07b1a912e79aa08bd8a5f58af7b))
* add tooltips to top bar stats clarifying what they measure ([3f1a291](https://github.com/Zxela/claude-monitor/commit/3f1a291da2a8749a7ea4feb37a847f272243236a))
* address 4 code review issues from JSONL capture commit ([50670e6](https://github.com/Zxela/claude-monitor/commit/50670e69d51515572a18d613594241226a6db120))
* address code review — shared utils, perf, broken chevron ([7a20448](https://github.com/Zxela/claude-monitor/commit/7a20448821fbb8ad24c1edc6f850182175ef3041))
* address code review findings — XSS, race condition, polling, index ([8c26b71](https://github.com/Zxela/claude-monitor/commit/8c26b71894b3604bfbba2dbdcbac5e2300c62ede))
* address code review issues [#6](https://github.com/Zxela/claude-monitor/issues/6)-9 ([#10](https://github.com/Zxela/claude-monitor/issues/10)) ([f7f1216](https://github.com/Zxela/claude-monitor/commit/f7f1216e83d5640db324f96712b0182468d03599))
* address critical review findings across backend, frontend, and CI ([e34d7b8](https://github.com/Zxela/claude-monitor/commit/e34d7b852700b4ea3f1510c0f9a612db9fb6087f))
* ALL filter toggles off, tool_use/result colors, stop active flashing ([e8bfced](https://github.com/Zxela/claude-monitor/commit/e8bfcedd8ef0b23b721479349118ab4c2cc98a72))
* allow progress, custom-title, agent-name, and turn_duration through feed broadcast ([#115](https://github.com/Zxela/claude-monitor/issues/115), [#116](https://github.com/Zxela/claude-monitor/issues/116)) ([#135](https://github.com/Zxela/claude-monitor/issues/135)) ([5e5ba27](https://github.com/Zxela/claude-monitor/commit/5e5ba275fba7dc06cfe2039c56253e99be23b601))
* apply costByModel delta for active sessions already in SQLite ([f6adf6b](https://github.com/Zxela/claude-monitor/commit/f6adf6b144b3f5bbd264f75c544e2689ba1f4a79))
* backfill cache_hit_pct for pre-migration history rows ([e80fa37](https://github.com/Zxela/claude-monitor/commit/e80fa37a882038e74ef72742d2e0dbc35c644372))
* click parent session card to expand/collapse subagents ([55f9610](https://github.com/Zxela/claude-monitor/commit/55f9610111fe90864db952f161115d035e17d9ee))
* consistent active counts, eliminate render flashing ([83aad96](https://github.com/Zxela/claude-monitor/commit/83aad96f1c4c4cff1d39f45d8e14406b161d6df2))
* consolidate release pipeline into single workflow ([2f4b3a0](https://github.com/Zxela/claude-monitor/commit/2f4b3a01abadfd8ec512e09b6fe8731815d5abbf))
* correct cache hit % — separate read and creation tokens ([0550b14](https://github.com/Zxela/claude-monitor/commit/0550b1427c26110f216284ad0c7a4537dff71182))
* correct cache hit % in history view ([583ece1](https://github.com/Zxela/claude-monitor/commit/583ece19d328c8bc05f38f37f7079635bf006803))
* correct frontend field mismatches for cache tokens, message content, tool types, and cache hit % ([2017414](https://github.com/Zxela/claude-monitor/commit/2017414c15d510db3c7725e4c48541f0736c132c))
* cost calculation — deduplicate streaming chunks, update pricing, fix replay ([ade45a9](https://github.com/Zxela/claude-monitor/commit/ade45a963edfdffe377dd443ae8cd344a80d0650))
* create release in same workflow run after auto-merge ([68f5a90](https://github.com/Zxela/claude-monitor/commit/68f5a902e9e1419397058be9b0331ba03f7e8571))
* dedup index + API response consistency ([18f571b](https://github.com/Zxela/claude-monitor/commit/18f571beb855831b115941f31b952d09436f422d))
* default bind to 127.0.0.1 with --bind flag ([fb24f45](https://github.com/Zxela/claude-monitor/commit/fb24f458ab29aea40a8634e2309a752d190fe1e7))
* derive subagent names from task description instead of "subagents" ([c7e73ca](https://github.com/Zxela/claude-monitor/commit/c7e73ca60f82c055518414a4b51d59365aa78763))
* Docker discovery matches .claude mounts (not just .claude/projects) ([ec24605](https://github.com/Zxela/claude-monitor/commit/ec2460565556d15bdedc09aaaff3eafefc1e2209))
* escape backticks and template literals in feed content ([4070175](https://github.com/Zxela/claude-monitor/commit/40701753f739b32e00a6f93f040623982213fcc5))
* even spacing around inline sprites — centered alignment, uniform padding ([0bf0292](https://github.com/Zxela/claude-monitor/commit/0bf0292420528d2f08445a3943b00d55da6f28a9))
* expandable content visibility and periodic session refresh ([4a9f6fd](https://github.com/Zxela/claude-monitor/commit/4a9f6fd709ada0184cceaa02c71e31eba6026cdb))
* expanded feed entries show full content, responsive layout tweaks ([9ac84ea](https://github.com/Zxela/claude-monitor/commit/9ac84ea31b3b90c9394680eab2f4f049fe1e5a5f))
* expanding one parent doesn't expand all others ([f818289](https://github.com/Zxela/claude-monitor/commit/f818289bb6d52c7e81c725d18d79824801f22ff9))
* extract tag name from PR title instead of missing tagName field ([02c8bc5](https://github.com/Zxela/claude-monitor/commit/02c8bc50cec4e9dc3e966ab6de684043a5eadf37))
* feed entry format, scrollbars, expanded code blocks ([31fc169](https://github.com/Zxela/claude-monitor/commit/31fc16975d2c5013950e61692094f6bf265b613e))
* feed overhaul — visual hierarchy, tool/hook grouping, card consistency, 3 bug fixes ([b38b01f](https://github.com/Zxela/claude-monitor/commit/b38b01f96f12ca2f2eab8c3e27da59497c0fe5f3))
* feed quality + DB dedup + design consistency — 7 fixes from live testing ([7cc24de](https://github.com/Zxela/claude-monitor/commit/7cc24de1aa4869d9fe0098c6f070327ac5f4e5af))
* FTS5 corruption on event upsert + review fixes ([5bfe457](https://github.com/Zxela/claude-monitor/commit/5bfe457dc7c374312c65baefb35b00f2e511b03f))
* gate release workflow on CI success ([9dd3657](https://github.com/Zxela/claude-monitor/commit/9dd3657a690983f5069732fd881663c0619da303))
* graph view shows only active + recently active agents (2 min window) ([0c6334c](https://github.com/Zxela/claude-monitor/commit/0c6334c82aadad5d65452fb3a41942c750d07659))
* Haiku model pricing — versioned name wasn't matching pricing table ([ceee253](https://github.com/Zxela/claude-monitor/commit/ceee253f0a13387597721c42bf897dae1b964623))
* history DB now persists all inactive sessions, not just transitions ([553a080](https://github.com/Zxela/claude-monitor/commit/553a080f22a41fc445bcbca4a65e97f4cc2fbc69))
* history opens feed not replay, hide idle badges, real-time sidebar ([f093b0f](https://github.com/Zxela/claude-monitor/commit/f093b0f410aea559ea4bc675dbfa9de732d5095d))
* hook display shows event type and tool name ([6b31186](https://github.com/Zxela/claude-monitor/commit/6b31186ccb9134b6c99379d383be202f52b20e5f))
* hook events showing empty content ([51360e7](https://github.com/Zxela/claude-monitor/commit/51360e796996983aa615f2a632bd8ebcb18732c8))
* improve session filtering UX ([76b023d](https://github.com/Zxela/claude-monitor/commit/76b023de3513b3cd9f2864a9ec2bca19bcce8c56))
* include cache creation tokens in cache hit % denominator ([c139fc0](https://github.com/Zxela/claude-monitor/commit/c139fc0f4836ef94473af258c4e89b576cea17c3))
* log skipped lines with byte offset, remove wildcard CORS from SSE ([b51a564](https://github.com/Zxela/claude-monitor/commit/b51a564670b682370a22c36382c49b35c4515b02))
* log skipped lines with byte offset, remove wildcard CORS from SSE ([bd2b234](https://github.com/Zxela/claude-monitor/commit/bd2b234af8caf25965ccca0df698af827cbefd54))
* make release pipeline idempotent to prevent duplicate tag errors ([9fa69fb](https://github.com/Zxela/claude-monitor/commit/9fa69fb31f7643f34b31b0d81e15445398ad3851))
* match old design polish — card accents, feed animations, statusbar ([5a015c5](https://github.com/Zxela/claude-monitor/commit/5a015c559b1f352dfb72be4c6beb98623b3c6a99))
* merge release workflow into CI so releases require passing tests ([f74f89f](https://github.com/Zxela/claude-monitor/commit/f74f89f2db7a870c3eb55c0431792791e34282ab))
* move expand button inline after truncated text ([ee66907](https://github.com/Zxela/claude-monitor/commit/ee66907fe5fbafae87698ab345516242631f0710))
* normalize JSON tag totalCostUSD to totalCost in Session struct ([8edb1fa](https://github.com/Zxela/claude-monitor/commit/8edb1fa9240aae2fafe80517bc59634884df6a54))
* onboarding persistence + rewrite OpenAPI spec for v2 ([#85](https://github.com/Zxela/claude-monitor/issues/85)) ([82e1f6e](https://github.com/Zxela/claude-monitor/commit/82e1f6e22ba80e7ef80cf026189bac8a34f6690c))
* parse usage from message.usage, compute cost from tokens, fix cache field name ([9a3461b](https://github.com/Zxela/claude-monitor/commit/9a3461b7cf230bf1b8a67d98d716a4a111ef4fc4))
* persist history immediately on startup, not after 30s delay ([89db651](https://github.com/Zxela/claude-monitor/commit/89db6510b5c4d69fc82097aa451e598899e2a8aa))
* Phase 1 — parse error logging, hook extraction, JSON encode safety, compact support, timestamp contrast ([#126](https://github.com/Zxela/claude-monitor/issues/126)) ([0cd2b1f](https://github.com/Zxela/claude-monitor/commit/0cd2b1fd481f08c1554f2ca575cb76dba8bd65e8))
* pinned events — always show errors + agents regardless of window size ([e7fec69](https://github.com/Zxela/claude-monitor/commit/e7fec6909d3942d45323de101c44e9811e618ee5))
* prevent expanded feed entries from overlapping following rows ([e9449c8](https://github.com/Zxela/claude-monitor/commit/e9449c8cbdd9b830a730aae03692021ec3c5b652))
* prevent MessageCount inflation from non-conversation types and streaming chunks ([74ea5f3](https://github.com/Zxela/claude-monitor/commit/74ea5f3c6ab8c37ebd38d29d61f8d4cead0d550c))
* read subagent names from .meta.json companion files ([ae4fd45](https://github.com/Zxela/claude-monitor/commit/ae4fd453e0bc85caadae02932553cca472a1085a))
* rebuild dedup maps from DB on session re-discovery after restart ([#101](https://github.com/Zxela/claude-monitor/issues/101)) ([#132](https://github.com/Zxela/claude-monitor/issues/132)) ([5270041](https://github.com/Zxela/claude-monitor/commit/5270041cf5702705852347966895d972079a03de))
* recalculate IsActive in Store.All() to prevent stale active sessions ([16523c8](https://github.com/Zxela/claude-monitor/commit/16523c8027df125117d7b34ddebbf3e280e27a24))
* redesign session cards, highlight errors in feed, improve naming ([7357e8c](https://github.com/Zxela/claude-monitor/commit/7357e8cd65f9272488410b72219908b447a84d78))
* release pipeline duplicate tag + QA test artifacts ([76495a3](https://github.com/Zxela/claude-monitor/commit/76495a3e3f711064077182cda41e9d1c4eb8af0e))
* remove card slide-in animation — caused flashing on every re-render ([98d2ce8](https://github.com/Zxela/claude-monitor/commit/98d2ce869d2a826ea8a6de357c1b666ec1aba94a))
* remove duplicate bootstrap check in broadcast loop ([f0ba5a9](https://github.com/Zxela/claude-monitor/commit/f0ba5a9069b1751216c14666aacca971f81f67a5))
* remove green border under Active Now section ([a4b583b](https://github.com/Zxela/claude-monitor/commit/a4b583be6aca63118f2341cbc42266fef687cea5))
* remove phantom 't' keyboard shortcut from help overlay, add QA docs ([cab7e66](https://github.com/Zxela/claude-monitor/commit/cab7e669349958e5144651e12a42f9c225485f3f))
* remove speculative stuck/outcome detection, add error feed filtering ([55fae30](https://github.com/Zxela/claude-monitor/commit/55fae30b1820e02ec66c29dbf1a1815324d414ae))
* remove WriteTimeout that kills WebSocket and SSE ([249929c](https://github.com/Zxela/claude-monitor/commit/249929ca9d5b358a7b4c8b6ac6f199a53fdb475d))
* replace full-clear dedup map wipe with LRU-style eviction ([#100](https://github.com/Zxela/claude-monitor/issues/100)) ([#131](https://github.com/Zxela/claude-monitor/issues/131)) ([a4c68d9](https://github.com/Zxela/claude-monitor/commit/a4c68d9d5a673db174155735cba71900b11ba46e))
* restore old HTML styling, subagent nesting, and collapse state ([4665716](https://github.com/Zxela/claude-monitor/commit/46657164e8ed03b2d6c661440628aeaf957c04ee))
* restore visual density, Active/Recent/All filter, colored feed pills ([474a3b7](https://github.com/Zxela/claude-monitor/commit/474a3b71ccb04e9cf9745779cd5e3391912e9e37))
* return transient session in requireSession to avoid store pollution ([03c53b6](https://github.com/Zxela/claude-monitor/commit/03c53b6cda96399da80050b88b552efcc4ad2d25))
* review agent findings — last_insert_rowid, dead code, stale comment ([3c5b76e](https://github.com/Zxela/claude-monitor/commit/3c5b76e75c58a9eefd1ab85a38e85b54219a8a4d))
* run go mod tidy — fix CI lint failure ([c0b100a](https://github.com/Zxela/claude-monitor/commit/c0b100af972ea4bc66dcdabf5bd1504fd480cbe0))
* search API returns [] not null when no results (fixes CI test) ([ef299e5](https://github.com/Zxela/claude-monitor/commit/ef299e5cd10ad6ff9ccad33528ce6a6e44042388))
* search UX — smart preview, click-to-reveal, no horizontal scroll ([3348cb3](https://github.com/Zxela/claude-monitor/commit/3348cb3b5dc429d157965623cee547a511e89209))
* security docs, npm vulns, semantic HTML, memory bounds, docker leak ([d6a3445](https://github.com/Zxela/claude-monitor/commit/d6a34454721f0bb5681d1fa79ed1b42afb3c1ad2))
* separate agent name from task description in feed display ([29dbf43](https://github.com/Zxela/claude-monitor/commit/29dbf43b03f26e8781a4c35bfcfaf7890152066a))
* sessions leave active tab after 30s, history always re-fetches ([01229ee](https://github.com/Zxela/claude-monitor/commit/01229eeb2c29fb4465632bd1b46dbe4b971405b0))
* sessions panel border-right extends full height when groups collapsed ([f2dd46e](https://github.com/Zxela/claude-monitor/commit/f2dd46e96611af5e2eaa39abb707d6f2fa51cceb))
* show — for cache% on history rows missing cacheCreationTokens ([86c187a](https://github.com/Zxela/claude-monitor/commit/86c187a90560351a09af4bb4b87bed68d68610f9))
* show SESSION HISTORY label and REPLAY button for non-active sessions ([7ff4c2e](https://github.com/Zxela/claude-monitor/commit/7ff4c2e8f91231e0c7d6945c2518485509d483c4))
* sidebar subagent UX — inline children, remove replay button, auto-reveal ([38ebbfe](https://github.com/Zxela/claude-monitor/commit/38ebbfe6ab158f910391417c62573b2a22f9fec9))
* simplify and improve codebase after review ([9a10f99](https://github.com/Zxela/claude-monitor/commit/9a10f99ccb11e1572468bc4d20cc3856a68c0d15))
* skip manual release creation when release-please already handled it ([41b730e](https://github.com/Zxela/claude-monitor/commit/41b730e5451b02a96dfaa7842be6c8e768cf5953))
* split release pipeline — auto-merge in CI, release on PR close ([04334ea](https://github.com/Zxela/claude-monitor/commit/04334eaf8e67606b0355cb3e590277a2161e6841))
* SQLite max connections + resolver TOCTOU race ([acba9bc](https://github.com/Zxela/claude-monitor/commit/acba9bc7d148e04a2389039b67544903181f2626))
* store sprite interval ID, pause animation when tab hidden (closes [#9](https://github.com/Zxela/claude-monitor/issues/9)) ([f7f1216](https://github.com/Zxela/claude-monitor/commit/f7f1216e83d5640db324f96712b0182468d03599))
* strip [hook:X] and [tool: X] prefixes from content, fix expand ([fc2507b](https://github.com/Zxela/claude-monitor/commit/fc2507b38694c83b313bf46f9ff2bc30293172af))
* timeline only shows conversation events, clamps durations ([11a8db1](https://github.com/Zxela/claude-monitor/commit/11a8db15fd916d833e2b0591f3992b9b3fead94d))
* topbar matches old design — segmented layout, flash animation ([569fa13](https://github.com/Zxela/claude-monitor/commit/569fa137df5fdcec6de959f8716a6894d1dd6e2d))
* topbar stats exclude subagents to avoid double-counting ([4fdeba7](https://github.com/Zxela/claude-monitor/commit/4fdeba77b0d56acc59c2843912b96df01767e80d))
* topbar stats not updating on initial load, search dropdown z-index ([12df3fc](https://github.com/Zxela/claude-monitor/commit/12df3fce28797a5769ef1c521133808f39e72314))
* update autorelease label after manual release creation ([1949b4b](https://github.com/Zxela/claude-monitor/commit/1949b4b63979dc091203f44c4e13c7e88027bed4))
* use actual JSONL timestamps for startedAt and lastActive ([279c670](https://github.com/Zxela/claude-monitor/commit/279c6709ddb0992d6464bc307f839033ef3ec97b))
* use config-file/manifest-file inputs for release-please manifest mode ([f462eda](https://github.com/Zxela/claude-monitor/commit/f462edae9fd61e86da3ba39f6d387c547a02ea61))
* use explicit equality check for release_created output ([8e7a629](https://github.com/Zxela/claude-monitor/commit/8e7a6291b3c5973acfabb4142a2c80e8596b144a))
* use go-version-file, add CGO_ENABLED=0, compress release assets ([8d7e4f3](https://github.com/Zxela/claude-monitor/commit/8d7e4f3d5361da185216cd5637411f4425af0cda))
* use merge commit for release PRs (not squash) for Release Please compatibility ([17003f8](https://github.com/Zxela/claude-monitor/commit/17003f8fe633768308fdf65eaa4796768457edce))
* use short agent ID for subagent names instead of task prompt ([0ead099](https://github.com/Zxela/claude-monitor/commit/0ead099fc03fa6109b65c636023a2a3899024cf7))
* UX issues from Playwright review (10 findings) ([e8cff0f](https://github.com/Zxela/claude-monitor/commit/e8cff0f43b86ee215bc6c96c0cd9f080b5bd3893))
* UX iteration 1+2 — sidebar groups, display names, boilerplate ([d225abb](https://github.com/Zxela/claude-monitor/commit/d225abbc22f201dddcb319e1eb0ec45a8f269f89))
* UX iteration 3+4 — 8 fixes from 6 Playwright testing loops ([c88a288](https://github.com/Zxela/claude-monitor/commit/c88a2882419d0d68263b6b5e2f940f9d9930d8cb))
* WebSocket CORS, search index perf, race conditions, error masking ([9add626](https://github.com/Zxela/claude-monitor/commit/9add626aa681ffc857f3dba52c2971490382769b))
* widen feed timestamp column to fit 12-hour AM/PM format ([d558a3d](https://github.com/Zxela/claude-monitor/commit/d558a3de5e4310ed2d9b6b6658a15b63e9b7e7d5))
* wrap WebSocket JSON.parse in try/catch ([9cc4b61](https://github.com/Zxela/claude-monitor/commit/9cc4b61b1ec20af09639e5fff17810f793e09764))
* XSS in update banner, cycle guard in history view, expand button DOM fix ([b7723e3](https://github.com/Zxela/claude-monitor/commit/b7723e3b8e0f90520f98c0dd2481036513b026b0))


### Performance Improvements

* debounce UI renders with requestAnimationFrame ([f5fa41b](https://github.com/Zxela/claude-monitor/commit/f5fa41bed0c15d94906e4ea6da6b3540bca53215))
* debounce UI renders with requestAnimationFrame ([e049e8d](https://github.com/Zxela/claude-monitor/commit/e049e8d6823f84e338fd90cc3ce2a5d102a2f76a))

## [2.2.0](https://github.com/Zxela/claude-monitor/compare/v2.1.2...v2.2.0) (2026-04-09)


### Features

* add adaptive polling for recently-active session files ([#129](https://github.com/Zxela/claude-monitor/issues/129)) ([c6b507c](https://github.com/Zxela/claude-monitor/commit/c6b507cdd48f53d708e4d2fefbd68b651cb5d315)), closes [#103](https://github.com/Zxela/claude-monitor/issues/103)

## [2.1.2](https://github.com/Zxela/claude-monitor/compare/v2.1.1...v2.1.2) (2026-04-09)


### Bug Fixes

* Phase 1 — parse error logging, hook extraction, JSON encode safety, compact support, timestamp contrast ([#126](https://github.com/Zxela/claude-monitor/issues/126)) ([0cd2b1f](https://github.com/Zxela/claude-monitor/commit/0cd2b1fd481f08c1554f2ca575cb76dba8bd65e8))

## [2.1.1](https://github.com/Zxela/claude-monitor/compare/v2.1.0...v2.1.1) (2026-04-03)


### Bug Fixes

* add release/dispatch triggers so builds run on manual releases ([7d778c3](https://github.com/Zxela/claude-monitor/commit/7d778c379d12c07b1a912e79aa08bd8a5f58af7b))
* address critical review findings across backend, frontend, and CI ([e34d7b8](https://github.com/Zxela/claude-monitor/commit/e34d7b852700b4ea3f1510c0f9a612db9fb6087f))

## [2.1.0](https://github.com/Zxela/claude-monitor/compare/v2.0.0...v2.1.0) (2026-04-02)


### Features

* Agent Swarm HQ — status-aware graph with attention tracking ([#87](https://github.com/Zxela/claude-monitor/issues/87)) ([8f1d936](https://github.com/Zxela/claude-monitor/commit/8f1d936757ebdbace20bced60cfc4cab7bb37198))
* burn rate gauge with cost intelligence panel ([#86](https://github.com/Zxela/claude-monitor/issues/86)) ([49370ec](https://github.com/Zxela/claude-monitor/commit/49370ec07114e752c983956edd9f177527a1dd2c))
* cost & token analytics dashboard ([#84](https://github.com/Zxela/claude-monitor/issues/84)) ([0838b50](https://github.com/Zxela/claude-monitor/commit/0838b50248c372fb69cb822fa5f8a7d2fa1431a8))
* phase 1 polish — QA fixes, Homebrew, Claude Code hook ([#88](https://github.com/Zxela/claude-monitor/issues/88)) ([8a194f8](https://github.com/Zxela/claude-monitor/commit/8a194f8b36297a2fa190c57208cd1002d1f80446))


### Bug Fixes

* onboarding persistence + rewrite OpenAPI spec for v2 ([#85](https://github.com/Zxela/claude-monitor/issues/85)) ([82e1f6e](https://github.com/Zxela/claude-monitor/commit/82e1f6e22ba80e7ef80cf026189bac8a34f6690c))

## [2.0.0](https://github.com/Zxela/claude-monitor/compare/v1.26.0...v2.0.0) (2026-03-30)


### ⚠ BREAKING CHANGES

* major version bump to v2.0.0

### Features

* switch release-please to manifest mode for v2.0.0 ([172f5c1](https://github.com/Zxela/claude-monitor/commit/172f5c10d82442a260d390fd5f2c3e033ddc55be))


### Bug Fixes

* search UX — smart preview, click-to-reveal, no horizontal scroll ([3348cb3](https://github.com/Zxela/claude-monitor/commit/3348cb3b5dc429d157965623cee547a511e89209))
* sidebar subagent UX — inline children, remove replay button, auto-reveal ([38ebbfe](https://github.com/Zxela/claude-monitor/commit/38ebbfe6ab158f910391417c62573b2a22f9fec9))
* split release pipeline — auto-merge in CI, release on PR close ([04334ea](https://github.com/Zxela/claude-monitor/commit/04334eaf8e67606b0355cb3e590277a2161e6841))
* update autorelease label after manual release creation ([1949b4b](https://github.com/Zxela/claude-monitor/commit/1949b4b63979dc091203f44c4e13c7e88027bed4))
* use config-file/manifest-file inputs for release-please manifest mode ([f462eda](https://github.com/Zxela/claude-monitor/commit/f462edae9fd61e86da3ba39f6d387c547a02ea61))

## [1.26.0](https://github.com/Zxela/claude-monitor/compare/v1.25.5...v1.26.0) (2026-03-30)


### Features

* capture all dropped JSONL fields — tool durations, agent stats, system summaries ([1f8161e](https://github.com/Zxela/claude-monitor/commit/1f8161e0877e3ebdeeecbc9815d129c9ac724db9))
* data model v2 — schema, pipeline, and API redesign ([fd242be](https://github.com/Zxela/claude-monitor/commit/fd242be0503229ef1d98c10c728ccdcb2f8c2782))
* data model v2 — schema, pipeline, and API redesign ([#80](https://github.com/Zxela/claude-monitor/issues/80)) ([fd242be](https://github.com/Zxela/claude-monitor/commit/fd242be0503229ef1d98c10c728ccdcb2f8c2782))
* data model v2 foundation (Phase 1+2) ([f44a047](https://github.com/Zxela/claude-monitor/commit/f44a047caee5e4700be14b3206115b1392f2eb9a))
* feed UX improvements — hover grouping, turn summaries, sidebar fixes ([4e1c1e0](https://github.com/Zxela/claude-monitor/commit/4e1c1e0fc190069b012662df06687fd292c5c815))
* frontend types and components update (Tasks [#9](https://github.com/Zxela/claude-monitor/issues/9), [#10](https://github.com/Zxela/claude-monitor/issues/10)) ([e6ed525](https://github.com/Zxela/claude-monitor/commit/e6ed5255d793fc5924c6ec73b86ea553c31e1a50))
* missing API endpoints + automatic retention compaction ([6824ba4](https://github.com/Zxela/claude-monitor/commit/6824ba4ba32c525a6ab8d4c5550c2378daebb108))
* pipeline package — staged event processing (Task [#6](https://github.com/Zxela/claude-monitor/issues/6)) ([223c7a2](https://github.com/Zxela/claude-monitor/commit/223c7a2a7dc977ebad5e8e88972251118016fbb0))
* store layer rewrite for v2 schema (Task [#4](https://github.com/Zxela/claude-monitor/issues/4)) ([f9f7e2c](https://github.com/Zxela/claude-monitor/commit/f9f7e2c5e43e87b68c80bb80c9271b5072a565d1))
* unify Session type across backend and frontend (Option 3) ([91ecaec](https://github.com/Zxela/claude-monitor/commit/91ecaecec82bd2301c65205c7c37714326fcc791))
* wire pipeline into main.go, rewrite all API endpoints (Tasks [#7](https://github.com/Zxela/claude-monitor/issues/7), [#8](https://github.com/Zxela/claude-monitor/issues/8), [#11](https://github.com/Zxela/claude-monitor/issues/11)) ([625a6f3](https://github.com/Zxela/claude-monitor/commit/625a6f383b7fd277124b08d87df0e0b1e226a015))


### Bug Fixes

* 3 code review issues — Sunday grouping, FTS5 injection, dead replay cache ([6c4ec5f](https://github.com/Zxela/claude-monitor/commit/6c4ec5fd1c1ba78c83c4094a0de4433fac5efedf))
* active count consistency, session name truncation, timeline contrast ([faba672](https://github.com/Zxela/claude-monitor/commit/faba672a157423700bafd1c1ac3c67829092663f))
* address 4 code review issues from JSONL capture commit ([50670e6](https://github.com/Zxela/claude-monitor/commit/50670e69d51515572a18d613594241226a6db120))
* dedup index + API response consistency ([18f571b](https://github.com/Zxela/claude-monitor/commit/18f571beb855831b115941f31b952d09436f422d))
* feed overhaul — visual hierarchy, tool/hook grouping, card consistency, 3 bug fixes ([b38b01f](https://github.com/Zxela/claude-monitor/commit/b38b01f96f12ca2f2eab8c3e27da59497c0fe5f3))
* feed quality + DB dedup + design consistency — 7 fixes from live testing ([7cc24de](https://github.com/Zxela/claude-monitor/commit/7cc24de1aa4869d9fe0098c6f070327ac5f4e5af))
* FTS5 corruption on event upsert + review fixes ([5bfe457](https://github.com/Zxela/claude-monitor/commit/5bfe457dc7c374312c65baefb35b00f2e511b03f))
* make release pipeline idempotent to prevent duplicate tag errors ([9fa69fb](https://github.com/Zxela/claude-monitor/commit/9fa69fb31f7643f34b31b0d81e15445398ad3851))
* pinned events — always show errors + agents regardless of window size ([e7fec69](https://github.com/Zxela/claude-monitor/commit/e7fec6909d3942d45323de101c44e9811e618ee5))
* release pipeline duplicate tag + QA test artifacts ([76495a3](https://github.com/Zxela/claude-monitor/commit/76495a3e3f711064077182cda41e9d1c4eb8af0e))
* remove phantom 't' keyboard shortcut from help overlay, add QA docs ([cab7e66](https://github.com/Zxela/claude-monitor/commit/cab7e669349958e5144651e12a42f9c225485f3f))
* review agent findings — last_insert_rowid, dead code, stale comment ([3c5b76e](https://github.com/Zxela/claude-monitor/commit/3c5b76e75c58a9eefd1ab85a38e85b54219a8a4d))
* SQLite max connections + resolver TOCTOU race ([acba9bc](https://github.com/Zxela/claude-monitor/commit/acba9bc7d148e04a2389039b67544903181f2626))
* UX issues from Playwright review (10 findings) ([e8cff0f](https://github.com/Zxela/claude-monitor/commit/e8cff0f43b86ee215bc6c96c0cd9f080b5bd3893))
* UX iteration 1+2 — sidebar groups, display names, boilerplate ([d225abb](https://github.com/Zxela/claude-monitor/commit/d225abbc22f201dddcb319e1eb0ec45a8f269f89))
* UX iteration 3+4 — 8 fixes from 6 Playwright testing loops ([c88a288](https://github.com/Zxela/claude-monitor/commit/c88a2882419d0d68263b6b5e2f940f9d9930d8cb))

## [1.25.5](https://github.com/Zxela/claude-monitor/compare/v1.25.4...v1.25.5) (2026-03-27)


### Bug Fixes

* gate release workflow on CI success ([9dd3657](https://github.com/Zxela/claude-monitor/commit/9dd3657a690983f5069732fd881663c0619da303))
* merge release workflow into CI so releases require passing tests ([f74f89f](https://github.com/Zxela/claude-monitor/commit/f74f89f2db7a870c3eb55c0431792791e34282ab))
* skip manual release creation when release-please already handled it ([41b730e](https://github.com/Zxela/claude-monitor/commit/41b730e5451b02a96dfaa7842be6c8e768cf5953))

## [1.25.4](https://github.com/Zxela/claude-monitor/compare/v1.25.3...v1.25.4) (2026-03-27)


### Bug Fixes

* extract tag name from PR title instead of missing tagName field ([02c8bc5](https://github.com/Zxela/claude-monitor/commit/02c8bc50cec4e9dc3e966ab6de684043a5eadf37))

## [1.25.3](https://github.com/Zxela/claude-monitor/compare/v1.25.2...v1.25.3) (2026-03-27)


### Bug Fixes

* use explicit equality check for release_created output ([8e7a629](https://github.com/Zxela/claude-monitor/commit/8e7a6291b3c5973acfabb4142a2c80e8596b144a))

## [1.25.2](https://github.com/Zxela/claude-monitor/compare/v1.25.1...v1.25.2) (2026-03-27)


### Bug Fixes

* create release in same workflow run after auto-merge ([68f5a90](https://github.com/Zxela/claude-monitor/commit/68f5a902e9e1419397058be9b0331ba03f7e8571))

## [1.25.1](https://github.com/Zxela/claude-monitor/compare/v1.25.0...v1.25.1) (2026-03-27)


### Bug Fixes

* backfill cache_hit_pct for pre-migration history rows ([e80fa37](https://github.com/Zxela/claude-monitor/commit/e80fa37a882038e74ef72742d2e0dbc35c644372))

## [1.25.0](https://github.com/Zxela/claude-monitor/compare/v1.24.3...v1.25.0) (2026-03-27)


### Features

* add /api/stats endpoint with server-side merge of history and live data ([bfd1d4f](https://github.com/Zxela/claude-monitor/commit/bfd1d4fee5fe7e31fc63a23103e4bc2671fabebd))
* add AggregateStats, GetSessionSnapshots, and cache_hit_pct to SaveSession ([bf34c8f](https://github.com/Zxela/claude-monitor/commit/bf34c8f992535f315b37d6a86956c14ff52fbcf9))
* add migration 004 for cache_hit_pct column ([303be83](https://github.com/Zxela/claude-monitor/commit/303be833da42e20e5cec9ebecb3405121f01b02e))
* add Stats type, fetchStats API, and stats/statsWindow state fields ([7ce388f](https://github.com/Zxela/claude-monitor/commit/7ce388fd251e11ad570090a106e88a5d2a3e3f3c))
* rewrite frontend components to use /api/stats and totalCost ([a983e0e](https://github.com/Zxela/claude-monitor/commit/a983e0e0031b3d19f72fd2453ae79d73bcba4846))


### Bug Fixes

* apply costByModel delta for active sessions already in SQLite ([f6adf6b](https://github.com/Zxela/claude-monitor/commit/f6adf6b144b3f5bbd264f75c544e2689ba1f4a79))
* normalize JSON tag totalCostUSD to totalCost in Session struct ([8edb1fa](https://github.com/Zxela/claude-monitor/commit/8edb1fa9240aae2fafe80517bc59634884df6a54))
* return transient session in requireSession to avoid store pollution ([03c53b6](https://github.com/Zxela/claude-monitor/commit/03c53b6cda96399da80050b88b552efcc4ad2d25))

## [1.24.3](https://github.com/Zxela/claude-monitor/compare/v1.24.2...v1.24.3) (2026-03-27)


### Bug Fixes

* topbar stats exclude subagents to avoid double-counting ([4fdeba7](https://github.com/Zxela/claude-monitor/commit/4fdeba77b0d56acc59c2843912b96df01767e80d))

## [1.24.2](https://github.com/Zxela/claude-monitor/compare/v1.24.1...v1.24.2) (2026-03-27)


### Bug Fixes

* show — for cache% on history rows missing cacheCreationTokens ([86c187a](https://github.com/Zxela/claude-monitor/commit/86c187a90560351a09af4bb4b87bed68d68610f9))

## [1.24.1](https://github.com/Zxela/claude-monitor/compare/v1.24.0...v1.24.1) (2026-03-27)


### Bug Fixes

* correct cache hit % in history view ([583ece1](https://github.com/Zxela/claude-monitor/commit/583ece19d328c8bc05f38f37f7079635bf006803))

## [1.24.0](https://github.com/Zxela/claude-monitor/compare/v1.23.0...v1.24.0) (2026-03-27)


### Features

* add cache hit % column to history view ([a3aae7e](https://github.com/Zxela/claude-monitor/commit/a3aae7ec828c40ccdacd2ea2708d1926db425a28))

## [1.23.0](https://github.com/Zxela/claude-monitor/compare/v1.22.0...v1.23.0) (2026-03-27)


### Features

* remove redundant table view, keep history as the single tabular view ([e7615b8](https://github.com/Zxela/claude-monitor/commit/e7615b8bc82e72cda190d133e4d6c1a34fe5d18d))

## [1.22.0](https://github.com/Zxela/claude-monitor/compare/v1.21.2...v1.22.0) (2026-03-27)


### Features

* restore horizontal canvas timeline with improved bar sizing ([71304c6](https://github.com/Zxela/claude-monitor/commit/71304c6a1e16ccf1a11708e8f8ffe2b31a6a476d))

## [1.21.2](https://github.com/Zxela/claude-monitor/compare/v1.21.1...v1.21.2) (2026-03-27)


### Bug Fixes

* security docs, npm vulns, semantic HTML, memory bounds, docker leak ([d6a3445](https://github.com/Zxela/claude-monitor/commit/d6a34454721f0bb5681d1fa79ed1b42afb3c1ad2))

## [1.21.1](https://github.com/Zxela/claude-monitor/compare/v1.21.0...v1.21.1) (2026-03-27)


### Bug Fixes

* WebSocket CORS, search index perf, race conditions, error masking ([9add626](https://github.com/Zxela/claude-monitor/commit/9add626aa681ffc857f3dba52c2971490382769b))

## [1.21.0](https://github.com/Zxela/claude-monitor/compare/v1.20.1...v1.21.0) (2026-03-27)


### Features

* accessibility pass — focus rings, reduced motion, semantic HTML ([9baa262](https://github.com/Zxela/claude-monitor/commit/9baa26270e7c2386fa085fa931768b6a14bbe421))
* collapsible sidebar with toggle button ([5c60a3d](https://github.com/Zxela/claude-monitor/commit/5c60a3da736772f3d70a94b6066b94ab5749e8a8))
* consolidate typography and color system ([3b1ee45](https://github.com/Zxela/claude-monitor/commit/3b1ee4535e9da1fbeb369ad99a34d17120dec7c8))
* differentiate status animations and improve scroll-lock positioning ([1255085](https://github.com/Zxela/claude-monitor/commit/1255085122665e4d9fa1b1f3f17ebc8353e776b1))
* link team agents to team lead session as children ([ba0a65d](https://github.com/Zxela/claude-monitor/commit/ba0a65de03c3f9ac0a46d5b46a56d5d16b02335b))
* production readiness overhaul — security, performance, UX, and architecture ([6887256](https://github.com/Zxela/claude-monitor/commit/688725631501baab656b456e8cc4fd6eb09d1f2c))
* replace force-directed graph with horizontal DAG pipeline view ([fff2377](https://github.com/Zxela/claude-monitor/commit/fff237752351d97a6516e39573339275504d6c62))
* replace horizontal canvas Gantt chart with vertical HTML timeline ([c91c9b7](https://github.com/Zxela/claude-monitor/commit/c91c9b7a271ec26956b8430a0d421f4482bb066c))
* session card progressive disclosure, cost tiers, and breakdown filter ([1e01816](https://github.com/Zxela/claude-monitor/commit/1e01816df9e3190b4f8cc01b2320cf5cd45496fd))


### Bug Fixes

* cost calculation — deduplicate streaming chunks, update pricing, fix replay ([ade45a9](https://github.com/Zxela/claude-monitor/commit/ade45a963edfdffe377dd443ae8cd344a80d0650))

## [1.20.1](https://github.com/Zxela/claude-monitor/compare/v1.20.0...v1.20.1) (2026-03-27)


### Bug Fixes

* expanding one parent doesn't expand all others ([f818289](https://github.com/Zxela/claude-monitor/commit/f818289bb6d52c7e81c725d18d79824801f22ff9))

## [1.20.0](https://github.com/Zxela/claude-monitor/compare/v1.19.0...v1.20.0) (2026-03-26)


### Features

* rename toggle to Minimize all, default subagents collapsed ([90e037f](https://github.com/Zxela/claude-monitor/commit/90e037fea2fce9d8f1fd7b59c58fcaf8ee9f1aa7))

## [1.19.0](https://github.com/Zxela/claude-monitor/compare/v1.18.1...v1.19.0) (2026-03-26)


### Features

* add --broadcast flag as shorthand for --bind 0.0.0.0 ([52b869b](https://github.com/Zxela/claude-monitor/commit/52b869b55bacede756fc0ff9f93f69ecf7f7f90b))

## [1.18.1](https://github.com/Zxela/claude-monitor/compare/v1.18.0...v1.18.1) (2026-03-26)


### Bug Fixes

* XSS in update banner, cycle guard in history view, expand button DOM fix ([b7723e3](https://github.com/Zxela/claude-monitor/commit/b7723e3b8e0f90520f98c0dd2481036513b026b0))

## [1.18.0](https://github.com/Zxela/claude-monitor/compare/v1.17.3...v1.18.0) (2026-03-26)


### Features

* classify Agent tool calls as 'agent' type, add click-to-navigate to subagent ([04af71a](https://github.com/Zxela/claude-monitor/commit/04af71a4e54a6fa39e032f7e04615b9ed53b59ec))

## [1.17.3](https://github.com/Zxela/claude-monitor/compare/v1.17.2...v1.17.3) (2026-03-26)


### Bug Fixes

* remove green border under Active Now section ([a4b583b](https://github.com/Zxela/claude-monitor/commit/a4b583be6aca63118f2341cbc42266fef687cea5))

## [1.17.2](https://github.com/Zxela/claude-monitor/compare/v1.17.1...v1.17.2) (2026-03-26)


### Bug Fixes

* prevent expanded feed entries from overlapping following rows ([e9449c8](https://github.com/Zxela/claude-monitor/commit/e9449c8cbdd9b830a730aae03692021ec3c5b652))

## [1.17.1](https://github.com/Zxela/claude-monitor/compare/v1.17.0...v1.17.1) (2026-03-26)


### Bug Fixes

* recalculate IsActive in Store.All() to prevent stale active sessions ([16523c8](https://github.com/Zxela/claude-monitor/commit/16523c8027df125117d7b34ddebbf3e280e27a24))

## [1.17.0](https://github.com/Zxela/claude-monitor/compare/v1.16.5...v1.17.0) (2026-03-26)


### Features

* add 'migrate' subcommand (status, rollback, up) ([352e820](https://github.com/Zxela/claude-monitor/commit/352e820fc4515c29f7c4d8ee4a9a5d8b7c0a546f))
* add agent sequence view with Graph/Sequence toggle ([5696ba0](https://github.com/Zxela/claude-monitor/commit/5696ba05658075fcd4113f89eb75ee3f2278ff15))
* add internal/update package for GitHub release checking ([90fd598](https://github.com/Zxela/claude-monitor/commit/90fd5981acc6bd5afeb813e506c88da992df34db))
* add Makefile targets for migration management ([c9d4b37](https://github.com/Zxela/claude-monitor/commit/c9d4b3710a6a522fa6721b9804678892f1276c02))
* add migration 002 — parent_id column for subagent grouping ([f411841](https://github.com/Zxela/claude-monitor/commit/f411841e38ad52ba238b05df4b74c4fbe1389370))
* add migration registry with RunUp, RunDown, Status ([60b1d66](https://github.com/Zxela/claude-monitor/commit/60b1d66faa8715ba02c6fc0b5cf8ba729847426d))
* add parentId to HistoryRow and historyShowSubagents state ([30aef8d](https://github.com/Zxela/claude-monitor/commit/30aef8d893d23366544477e5b2356b778f9af0bc))
* check for updates on startup, broadcast via WebSocket ([16d73fa](https://github.com/Zxela/claude-monitor/commit/16d73facce796dfc50470f25f35508cca65e7698))
* group subagent sessions under parents in history view ([836d4c3](https://github.com/Zxela/claude-monitor/commit/836d4c3a8f5e1aa080630410a12f26d7d377e434))
* persist and return parent_id in session history ([7c37074](https://github.com/Zxela/claude-monitor/commit/7c37074ac71e4db2aec5ff18b29f214c09ad6e8c))
* replace CREATE TABLE with migration 1, integrate with store.Open ([b98873b](https://github.com/Zxela/claude-monitor/commit/b98873b76af48a05de3b2c523921ac690ff990f1))
* responsive hamburger menu for topbar on mobile ([8601587](https://github.com/Zxela/claude-monitor/commit/8601587dfc775af310a0d03535c6b1d5e903afcd))
* show dismissable update banner in web UI ([ac48cad](https://github.com/Zxela/claude-monitor/commit/ac48cad15b4dc7e08abfb61a5a6f4f5b99165dc1))
* show token/cache/error stats in compact cards, widen sidebar to 283px ([944040f](https://github.com/Zxela/claude-monitor/commit/944040f9870c89c34b4f646fc6ae7f4d34c0331b))


### Bug Fixes

* add 5s timeout to search handler to prevent DoS ([51c703a](https://github.com/Zxela/claude-monitor/commit/51c703aeb67085d9ef5b834116f9c29e82d4ead6))
* add ARIA labels, roles, and keyboard support for accessibility ([9eb7452](https://github.com/Zxela/claude-monitor/commit/9eb74528c422fed76b4267b649685841e5e597a7))
* add error handling to all API calls in api.ts ([940a784](https://github.com/Zxela/claude-monitor/commit/940a784e1a65394877ecf7f9edd0d070685e3cc6))
* add mutex to prevent race on prevActive/savedToHistory maps ([6ab214e](https://github.com/Zxela/claude-monitor/commit/6ab214ed44b8d814b5bb33e5aae535357e6967ed))
* default bind to 127.0.0.1 with --bind flag ([fb24f45](https://github.com/Zxela/claude-monitor/commit/fb24f458ab29aea40a8634e2309a752d190fe1e7))
* remove WriteTimeout that kills WebSocket and SSE ([249929c](https://github.com/Zxela/claude-monitor/commit/249929ca9d5b358a7b4c8b6ac6f199a53fdb475d))
* show SESSION HISTORY label and REPLAY button for non-active sessions ([7ff4c2e](https://github.com/Zxela/claude-monitor/commit/7ff4c2e8f91231e0c7d6945c2518485509d483c4))
* wrap WebSocket JSON.parse in try/catch ([9cc4b61](https://github.com/Zxela/claude-monitor/commit/9cc4b61b1ec20af09639e5fff17810f793e09764))

## [1.16.5](https://github.com/Zxela/claude-monitor/compare/v1.16.4...v1.16.5) (2026-03-26)


### Bug Fixes

* Haiku model pricing — versioned name wasn't matching pricing table ([ceee253](https://github.com/Zxela/claude-monitor/commit/ceee253f0a13387597721c42bf897dae1b964623))

## [1.16.4](https://github.com/Zxela/claude-monitor/compare/v1.16.3...v1.16.4) (2026-03-26)


### Bug Fixes

* persist history immediately on startup, not after 30s delay ([89db651](https://github.com/Zxela/claude-monitor/commit/89db6510b5c4d69fc82097aa451e598899e2a8aa))

## [1.16.3](https://github.com/Zxela/claude-monitor/compare/v1.16.2...v1.16.3) (2026-03-26)


### Bug Fixes

* history DB now persists all inactive sessions, not just transitions ([553a080](https://github.com/Zxela/claude-monitor/commit/553a080f22a41fc445bcbca4a65e97f4cc2fbc69))

## [1.16.2](https://github.com/Zxela/claude-monitor/compare/v1.16.1...v1.16.2) (2026-03-26)


### Bug Fixes

* expanded feed entries show full content, responsive layout tweaks ([9ac84ea](https://github.com/Zxela/claude-monitor/commit/9ac84ea31b3b90c9394680eab2f4f049fe1e5a5f))

## [1.16.1](https://github.com/Zxela/claude-monitor/compare/v1.16.0...v1.16.1) (2026-03-26)


### Bug Fixes

* remove card slide-in animation — caused flashing on every re-render ([98d2ce8](https://github.com/Zxela/claude-monitor/commit/98d2ce869d2a826ea8a6de357c1b666ec1aba94a))

## [1.16.0](https://github.com/Zxela/claude-monitor/compare/v1.15.0...v1.16.0) (2026-03-26)


### Features

* cost breakdown popover with donut chart, token bars, top sessions ([d831fa1](https://github.com/Zxela/claude-monitor/commit/d831fa1f5cdb0f7fb5be98a6348af4d9d8b1ee59))
* responsive layout for mobile/tablet, first-time onboarding tooltip ([9b55e6e](https://github.com/Zxela/claude-monitor/commit/9b55e6e69a903a86966a52b5d26d3dc3eb179ecf))

## [1.15.0](https://github.com/Zxela/claude-monitor/compare/v1.14.3...v1.15.0) (2026-03-26)


### Features

* CSV export, tool result inheritance, card animations, stat tooltips ([e3a5d79](https://github.com/Zxela/claude-monitor/commit/e3a5d79032dc78a405af2e720d6a278c1ec9df7f))

## [1.14.3](https://github.com/Zxela/claude-monitor/compare/v1.14.2...v1.14.3) (2026-03-26)


### Bug Fixes

* consistent active counts, eliminate render flashing ([83aad96](https://github.com/Zxela/claude-monitor/commit/83aad96f1c4c4cff1d39f45d8e14406b161d6df2))

## [1.14.2](https://github.com/Zxela/claude-monitor/compare/v1.14.1...v1.14.2) (2026-03-26)


### Bug Fixes

* ALL filter toggles off, tool_use/result colors, stop active flashing ([e8bfced](https://github.com/Zxela/claude-monitor/commit/e8bfcedd8ef0b23b721479349118ab4c2cc98a72))

## [1.14.1](https://github.com/Zxela/claude-monitor/compare/v1.14.0...v1.14.1) (2026-03-26)


### Bug Fixes

* sessions leave active tab after 30s, history always re-fetches ([01229ee](https://github.com/Zxela/claude-monitor/commit/01229eeb2c29fb4465632bd1b46dbe4b971405b0))

## [1.14.0](https://github.com/Zxela/claude-monitor/compare/v1.13.2...v1.14.0) (2026-03-26)


### Features

* add toolUseMap in feed-panel and toolUseId fields to ParsedMessage ([5941a82](https://github.com/Zxela/claude-monitor/commit/5941a824d8e7134a29594098c37a536ab86eff96))


### Bug Fixes

* history opens feed not replay, hide idle badges, real-time sidebar ([f093b0f](https://github.com/Zxela/claude-monitor/commit/f093b0f410aea559ea4bc675dbfa9de732d5095d))

## [1.13.2](https://github.com/Zxela/claude-monitor/compare/v1.13.1...v1.13.2) (2026-03-26)


### Bug Fixes

* search API returns [] not null when no results (fixes CI test) ([ef299e5](https://github.com/Zxela/claude-monitor/commit/ef299e5cd10ad6ff9ccad33528ce6a6e44042388))

## [1.13.1](https://github.com/Zxela/claude-monitor/compare/v1.13.0...v1.13.1) (2026-03-26)


### Bug Fixes

* run go mod tidy — fix CI lint failure ([c0b100a](https://github.com/Zxela/claude-monitor/commit/c0b100af972ea4bc66dcdabf5bd1504fd480cbe0))

## [1.13.0](https://github.com/Zxela/claude-monitor/compare/v1.12.2...v1.13.0) (2026-03-26)


### Features

* add Canvas 2D timeline/waterfall view with zoom and pan ([3713608](https://github.com/Zxela/claude-monitor/commit/37136082d3df2c57e99ab96d4de168513c23cb90))
* add keyboard navigation — ↑↓ focus, Enter select, ←→ expand/collapse ([b6a7754](https://github.com/Zxela/claude-monitor/commit/b6a775490be42821de44ecad5228b9480a4247b9))
* add scroll lock button and back-to-feed link ([e2f9169](https://github.com/Zxela/claude-monitor/commit/e2f91691747c08d1a7efab1691f339b4f4740faf))
* browser notifications for budget exceeded and agent errors ([6c6c5aa](https://github.com/Zxela/claude-monitor/commit/6c6c5aa8c8a5e72725776916b7a586ca84dfb234))
* persist session/view in URL hash, restore on load ([72dd24a](https://github.com/Zxela/claude-monitor/commit/72dd24a3c25fc10a11e4aee6774555ff54dce15f))
* replay keyboard controls — Space play/pause, R restart, ←→ step ([ea2a0f5](https://github.com/Zxela/claude-monitor/commit/ea2a0f55f898608b4a6caa3c6e299fdee5d97985))
* show current tool on cards, click error count to filter ([9d10e98](https://github.com/Zxela/claude-monitor/commit/9d10e9806ef71f7379ad6040c5ec88bfcfee5107))
* visual grouping of tool calls with their results ([6adf7c6](https://github.com/Zxela/claude-monitor/commit/6adf7c6b3e6fdab7abd741fb04f307fb91cfe91d))

## [1.13.0](https://github.com/Zxela/claude-monitor/compare/v1.12.1...v1.13.0) (2026-03-26)


### Features

* feed panel shows all sessions by default (multi-session mode) ([62a03de](https://github.com/Zxela/claude-monitor/commit/62a03de175d3bfa0a53ad87a3390d6ca94e3a3f8))


### Bug Fixes

* widen feed timestamp column to fit 12-hour AM/PM format ([d558a3d](https://github.com/Zxela/claude-monitor/commit/d558a3de5e4310ed2d9b6b6658a15b63e9b7e7d5))

## [1.12.1](https://github.com/Zxela/claude-monitor/compare/v1.12.0...v1.12.1) (2026-03-26)


### Bug Fixes

* topbar matches old design — segmented layout, flash animation ([569fa13](https://github.com/Zxela/claude-monitor/commit/569fa137df5fdcec6de959f8716a6894d1dd6e2d))

## [1.12.0](https://github.com/Zxela/claude-monitor/compare/v1.11.0...v1.12.0) (2026-03-26)


### Features

* add OpenAPI spec, comprehensive API tests, --swagger flag ([cd7ef82](https://github.com/Zxela/claude-monitor/commit/cd7ef8247cb911103b249f3e52c1dc9f552a172b))

## [1.11.0](https://github.com/Zxela/claude-monitor/compare/v1.10.7...v1.11.0) (2026-03-26)


### Features

* hide idle subagents from active panel after 5 minutes ([ed2b9af](https://github.com/Zxela/claude-monitor/commit/ed2b9afb11384bea637eabe27d6619b2d3538a0d))
* idle subagent toggle, stop committing build assets ([38a4a38](https://github.com/Zxela/claude-monitor/commit/38a4a38720aadb3f2fb8050a302cfa6ac033ee74))

## [1.10.7](https://github.com/Zxela/claude-monitor/compare/v1.10.6...v1.10.7) (2026-03-26)


### Bug Fixes

* strip [hook:X] and [tool: X] prefixes from content, fix expand ([fc2507b](https://github.com/Zxela/claude-monitor/commit/fc2507b38694c83b313bf46f9ff2bc30293172af))

## [1.10.6](https://github.com/Zxela/claude-monitor/compare/v1.10.5...v1.10.6) (2026-03-26)


### Bug Fixes

* move expand button inline after truncated text ([ee66907](https://github.com/Zxela/claude-monitor/commit/ee66907fe5fbafae87698ab345516242631f0710))

## [1.10.5](https://github.com/Zxela/claude-monitor/compare/v1.10.4...v1.10.5) (2026-03-26)


### Bug Fixes

* feed entry format, scrollbars, expanded code blocks ([31fc169](https://github.com/Zxela/claude-monitor/commit/31fc16975d2c5013950e61692094f6bf265b613e))

## [1.10.4](https://github.com/Zxela/claude-monitor/compare/v1.10.3...v1.10.4) (2026-03-26)


### Bug Fixes

* match old design polish — card accents, feed animations, statusbar ([5a015c5](https://github.com/Zxela/claude-monitor/commit/5a015c559b1f352dfb72be4c6beb98623b3c6a99))

## [1.10.3](https://github.com/Zxela/claude-monitor/compare/v1.10.2...v1.10.3) (2026-03-26)


### Bug Fixes

* sessions panel border-right extends full height when groups collapsed ([f2dd46e](https://github.com/Zxela/claude-monitor/commit/f2dd46e96611af5e2eaa39abb707d6f2fa51cceb))

## [1.10.2](https://github.com/Zxela/claude-monitor/compare/v1.10.1...v1.10.2) (2026-03-26)


### Bug Fixes

* address code review — shared utils, perf, broken chevron ([7a20448](https://github.com/Zxela/claude-monitor/commit/7a20448821fbb8ad24c1edc6f850182175ef3041))

## [1.10.1](https://github.com/Zxela/claude-monitor/compare/v1.10.0...v1.10.1) (2026-03-26)


### Bug Fixes

* restore visual density, Active/Recent/All filter, colored feed pills ([474a3b7](https://github.com/Zxela/claude-monitor/commit/474a3b71ccb04e9cf9745779cd5e3391912e9e37))

## [1.10.0](https://github.com/Zxela/claude-monitor/compare/v1.9.1...v1.10.0) (2026-03-26)


### Features

* start time groups collapsed by default ([88bad34](https://github.com/Zxela/claude-monitor/commit/88bad340e99b27d2163ca2b043375d0e829a33c5))

## [1.9.1](https://github.com/Zxela/claude-monitor/compare/v1.9.0...v1.9.1) (2026-03-26)


### Bug Fixes

* restore old HTML styling, subagent nesting, and collapse state ([4665716](https://github.com/Zxela/claude-monitor/commit/46657164e8ed03b2d6c661440628aeaf957c04ee))

## [1.9.0](https://github.com/Zxela/claude-monitor/compare/v1.8.0...v1.9.0) (2026-03-26)


### Features

* add Makefile for unified build commands ([eb29e80](https://github.com/Zxela/claude-monitor/commit/eb29e809624639e487778c8b8b3639b5da9ab035))

## [1.8.0](https://github.com/Zxela/claude-monitor/compare/v1.7.7...v1.8.0) (2026-03-26)


### Features

* add /api/projects endpoint ([b844d04](https://github.com/Zxela/claude-monitor/commit/b844d0458ee183ea9b2c204143df271ad7e1c2d0))
* add /api/sessions/grouped endpoint with time buckets ([195fdba](https://github.com/Zxela/claude-monitor/commit/195fdbab5e5b4283f761ac29ad7f8eac317ed257))
* add /api/version endpoint ([85fe021](https://github.com/Zxela/claude-monitor/commit/85fe02144ba0dc5601b15a89341f62b8bef6d8dc))
* add budget popover with localStorage persistence ([54b4acb](https://github.com/Zxela/claude-monitor/commit/54b4acb6f73d040b08b1555d9f0ca2a1d6db591e))
* add Canvas 2D force-directed graph view ([787e0ad](https://github.com/Zxela/claude-monitor/commit/787e0ad0bea28c5a952914fad2098a5b41ab2d16))
* add centralized state management module ([4a4a052](https://github.com/Zxela/claude-monitor/commit/4a4a052960869ff6ef5ed16224fcb6b0e6953778))
* add feed entry and replay styles ([654ba68](https://github.com/Zxela/claude-monitor/commit/654ba689b179c0abefbd221b5df2c25b361ab501))
* add feed, replay, and budget state fields ([b1cbd94](https://github.com/Zxela/claude-monitor/commit/b1cbd9414deb735b2257c7e7ffb28621aa4702c6))
* add help overlay with keyboard shortcuts ([143cbc9](https://github.com/Zxela/claude-monitor/commit/143cbc99412b43cadc71c0809cc49ceca3a0e907))
* add history view with sortable columns ([5a7d6a0](https://github.com/Zxela/claude-monitor/commit/5a7d6a00da4cdbc65addc55986a276b95075138d))
* add install script with macOS quarantine fix ([5ac05c0](https://github.com/Zxela/claude-monitor/commit/5ac05c0de3c902acc5994e499f0fc797595ab1f2))
* add live feed panel with type filters ([dea75f4](https://github.com/Zxela/claude-monitor/commit/dea75f43535ebc17d4c259e4bbc6ac71a4883a65))
* add projectName to search results ([fe11ddf](https://github.com/Zxela/claude-monitor/commit/fe11ddf78d34d445448a3ce4e9e5785d400abdeb))
* add replay panel with SSE stream and scrubber ([999b970](https://github.com/Zxela/claude-monitor/commit/999b97053d8e00fcea34098103f398fdf3b62dcd))
* add search component with command-palette dropdown ([8670e54](https://github.com/Zxela/claude-monitor/commit/8670e54d7ff1aa37ad829e1dcaf3811662300cc5))
* add session card component (expanded + compact variants) ([9171808](https://github.com/Zxela/claude-monitor/commit/9171808b9d77504e1ad96db3961f9841517930f5))
* add shared message renderer for feed and replay ([0ea7a11](https://github.com/Zxela/claude-monitor/commit/0ea7a1185e49986512036b12bdc28ec0de86ff7c))
* add sortable table view ([d640f79](https://github.com/Zxela/claude-monitor/commit/d640f798b4ec04564c4afe90b0ba6da5d621ea69))
* add styles for graph, table, history, budget, and help ([4d9eeb7](https://github.com/Zxela/claude-monitor/commit/4d9eeb7db7ce0e6996580c29e86d4c831256a260))
* add time-grouped session list component ([4e04cac](https://github.com/Zxela/claude-monitor/commit/4e04cacb10a2994ad954eca4e8483ee7cc4a19e3))
* add top bar component with stats and search ([37702f8](https://github.com/Zxela/claude-monitor/commit/37702f81ac6bd313c6dcd3dad6e570a8f3f46c34))
* add TypeScript types and API client ([3b76ab4](https://github.com/Zxela/claude-monitor/commit/3b76ab46d2bad6ef53ab3d04a641e56bf74a4e3a))
* add version variable and --version flag ([f334778](https://github.com/Zxela/claude-monitor/commit/f3347785ddab6a3d57c8e93510611f61ee49ec58))
* add WebSocket client with auto-reconnect ([95a5ecd](https://github.com/Zxela/claude-monitor/commit/95a5ecd73f058da6afce3aa7fee0b0f325628bcc))
* initialize Vite + TypeScript frontend scaffold ([02d35ca](https://github.com/Zxela/claude-monitor/commit/02d35cac43997b765465e55cf62274bc3dc2fa2c))
* wire all components into main entry point ([d08f490](https://github.com/Zxela/claude-monitor/commit/d08f490b61dfa644e9b5dde28b3a58a238a59b84))
* wire feed, replay, graph, table, history, budget, help into main ([c4343e4](https://github.com/Zxela/claude-monitor/commit/c4343e4caac97ae2fd196c25c9a8baa9a3915c0e))


### Bug Fixes

* topbar stats not updating on initial load, search dropdown z-index ([12df3fc](https://github.com/Zxela/claude-monitor/commit/12df3fce28797a5769ef1c521133808f39e72314))
* use go-version-file, add CGO_ENABLED=0, compress release assets ([8d7e4f3](https://github.com/Zxela/claude-monitor/commit/8d7e4f3d5361da185216cd5637411f4425af0cda))

## [1.7.7](https://github.com/Zxela/claude-monitor/compare/v1.7.6...v1.7.7) (2026-03-23)


### Bug Fixes

* read subagent names from .meta.json companion files ([ae4fd45](https://github.com/Zxela/claude-monitor/commit/ae4fd453e0bc85caadae02932553cca472a1085a))

## [1.7.6](https://github.com/Zxela/claude-monitor/compare/v1.7.5...v1.7.6) (2026-03-23)


### Bug Fixes

* address code review findings — XSS, race condition, polling, index ([8c26b71](https://github.com/Zxela/claude-monitor/commit/8c26b71894b3604bfbba2dbdcbac5e2300c62ede))

## [1.7.5](https://github.com/Zxela/claude-monitor/compare/v1.7.4...v1.7.5) (2026-03-23)


### Bug Fixes

* use short agent ID for subagent names instead of task prompt ([0ead099](https://github.com/Zxela/claude-monitor/commit/0ead099fc03fa6109b65c636023a2a3899024cf7))

## [1.7.4](https://github.com/Zxela/claude-monitor/compare/v1.7.3...v1.7.4) (2026-03-23)


### Bug Fixes

* separate agent name from task description in feed display ([29dbf43](https://github.com/Zxela/claude-monitor/commit/29dbf43b03f26e8781a4c35bfcfaf7890152066a))

## [1.7.3](https://github.com/Zxela/claude-monitor/compare/v1.7.2...v1.7.3) (2026-03-23)


### Bug Fixes

* derive subagent names from task description instead of "subagents" ([c7e73ca](https://github.com/Zxela/claude-monitor/commit/c7e73ca60f82c055518414a4b51d59365aa78763))

## [1.7.2](https://github.com/Zxela/claude-monitor/compare/v1.7.1...v1.7.2) (2026-03-23)


### Bug Fixes

* remove speculative stuck/outcome detection, add error feed filtering ([55fae30](https://github.com/Zxela/claude-monitor/commit/55fae30b1820e02ec66c29dbf1a1815324d414ae))

## [1.7.1](https://github.com/Zxela/claude-monitor/compare/v1.7.0...v1.7.1) (2026-03-23)


### Bug Fixes

* redesign session cards, highlight errors in feed, improve naming ([7357e8c](https://github.com/Zxela/claude-monitor/commit/7357e8cd65f9272488410b72219908b447a84d78))

## [1.7.0](https://github.com/Zxela/claude-monitor/compare/v1.6.0...v1.7.0) (2026-03-23)


### Features

* batch 6 — history persistence, outcome tracking, notifications, comparison table, task descriptions ([8bd785c](https://github.com/Zxela/claude-monitor/commit/8bd785c5b78bcf64a8b52cc6434b3aea38288a9f))

## [1.6.0](https://github.com/Zxela/claude-monitor/compare/v1.5.0...v1.6.0) (2026-03-23)


### Features

* batch 5 — responsive layout, accessibility, cost velocity metric ([1011580](https://github.com/Zxela/claude-monitor/commit/1011580582a35bbd9fc7dd3f19e0446706b3ad6c))

## [1.5.0](https://github.com/Zxela/claude-monitor/compare/v1.4.0...v1.5.0) (2026-03-23)


### Features

* batch 4 — keyboard navigation, replay controls, search highlighting, filter solo mode ([78c0973](https://github.com/Zxela/claude-monitor/commit/78c09739d5df99bb1942f0e1a587d2eb216b63f0))

## [1.4.0](https://github.com/Zxela/claude-monitor/compare/v1.3.0...v1.4.0) (2026-03-23)


### Features

* batch 3 — stuck agent detection, stop button, health monitoring ([fe1f33b](https://github.com/Zxela/claude-monitor/commit/fe1f33b225142365c0f570d58c2538e08e479582))

## [1.3.0](https://github.com/Zxela/claude-monitor/compare/v1.2.1...v1.3.0) (2026-03-23)


### Features

* batch 1 — visual refresh, URL state, multi-session feed, current tool display ([5bca183](https://github.com/Zxela/claude-monitor/commit/5bca183927decc7e7cbad97148ff4ae54c6842ac))
* batch 2 — error tracking, error badges, feed panel actions, working count ([5f73c2b](https://github.com/Zxela/claude-monitor/commit/5f73c2b8639996d20fa12f72e728b01f7afdc277))

## [1.2.1](https://github.com/Zxela/claude-monitor/compare/v1.2.0...v1.2.1) (2026-03-23)


### Bug Fixes

* add tooltips to top bar stats clarifying what they measure ([3f1a291](https://github.com/Zxela/claude-monitor/commit/3f1a291da2a8749a7ea4feb37a847f272243236a))

## [1.2.0](https://github.com/Zxela/claude-monitor/compare/v1.1.0...v1.2.0) (2026-03-23)


### Features

* --docker auto-discovery of container .claude/projects mounts ([#11](https://github.com/Zxela/claude-monitor/issues/11)) ([535fc8b](https://github.com/Zxela/claude-monitor/commit/535fc8b29f28ce9d5d68d3ddf50e1cb5c44f8534))
* add agent display type, fix tool_use expand, fix tool_result parsing ([e1391a3](https://github.com/Zxela/claude-monitor/commit/e1391a3c0ade0f2b68446a29305f02982a4cea3a))
* add feed grouping for tool calls and parent/child session hierarchy ([3c642a7](https://github.com/Zxela/claude-monitor/commit/3c642a70a6437e639357980e4fa61cb1867b9924))
* add per-model pricing lookup for cost calculation ([0a38777](https://github.com/Zxela/claude-monitor/commit/0a38777d7c18290610a4ca6984015dfee7f9d08a))
* add session status tracking, StopReason extraction, thinking block support, and UI status badges ([164c079](https://github.com/Zxela/claude-monitor/commit/164c079186b34a2db1cd080725fded0583437cce))
* agent dependency graph with force-directed layout ([266be36](https://github.com/Zxela/claude-monitor/commit/266be364f40abd043431b0bda754d3ba6edeaabf))
* auto-enable Docker discovery when socket exists ([5308ba8](https://github.com/Zxela/claude-monitor/commit/5308ba840257931fb4b31939b5c6b0bf24a81781))
* bootstrap session stats from historical JSONL on startup ([5589344](https://github.com/Zxela/claude-monitor/commit/5589344c75c5c83d3fd9f1bdcfdd97f916a36655))
* budget alerts — configurable spend threshold with visual warning ([258c6ca](https://github.com/Zxela/claude-monitor/commit/258c6cab1e8a961f77fd8c04ef4192b1bf81e38d))
* cross-session search — search all session content from the top bar ([d9c5ea3](https://github.com/Zxela/claude-monitor/commit/d9c5ea34bb43677460751c0e38e5353f62d7bcf0))
* expandable feed entries and improved session selection ([adbced2](https://github.com/Zxela/claude-monitor/commit/adbced28e46eea50e7689ec86b52dc1a3b2e25ba))
* extract tool result content instead of showing [tool_result] ([26c15f6](https://github.com/Zxela/claude-monitor/commit/26c15f69a33271d8105f3e0c3f602ed91e2c6b39))
* feed type filters — toggle visibility of user/assistant/tools/results/hooks ([c29c054](https://github.com/Zxela/claude-monitor/commit/c29c054a4bdd1d54e570c0f1e8a950649a600e2c))
* hook events, agent/skill detail, and improved feed ([10d99c8](https://github.com/Zxela/claude-monitor/commit/10d99c8a0e392f4a4b3e80d9381e3dd66fdbe4e4))
* improved top bar stats — active count, total spend, active cost, smarter cost formatting ([5189e33](https://github.com/Zxela/claude-monitor/commit/5189e33d4ffaacc3cce6f73b1e0d02f65dfae882))
* inline pixel sprites in session cards + cost rate per session ([ff0aa6a](https://github.com/Zxela/claude-monitor/commit/ff0aa6a8664c9f79e33673819c17dfc737edee38))
* keyboard shortcuts and help overlay ([d78ca8b](https://github.com/Zxela/claude-monitor/commit/d78ca8b9c77f3187d9ea8ff2d53ae64bddfddbd7))
* load recent messages when selecting a session ([2c1c331](https://github.com/Zxela/claude-monitor/commit/2c1c331a30b4e210c0586648f66fe03c9b4c09fd))
* session filtering (active/recent/all), collapsible subagents, pixel view filter ([848d65f](https://github.com/Zxela/claude-monitor/commit/848d65f197ff21ce29ceb02cbffcecb5d9564266))
* session names, fix subagent linking, reduce WebSocket noise ([d2b66b4](https://github.com/Zxela/claude-monitor/commit/d2b66b4ce05a0f6afbec4275f4f012aed9a1df4e))
* session replay — scrub, play/pause, speed control ([#3](https://github.com/Zxela/claude-monitor/issues/3)) ([e1af1c2](https://github.com/Zxela/claude-monitor/commit/e1af1c20b41034e78891cf5efd9b4af8ff421261))
* session timeline waterfall view ([d947ce4](https://github.com/Zxela/claude-monitor/commit/d947ce4eb606ab8bb42c75407f343b658d332292))
* show tool call details in feed — file paths, commands, patterns ([1e4e60b](https://github.com/Zxela/claude-monitor/commit/1e4e60b3339fceb174283d45605032699a1a5655))


### Bug Fixes

* add padding around inline sprites in session cards ([2c9bf36](https://github.com/Zxela/claude-monitor/commit/2c9bf36f67eccdef2faca0acb33fa900623bded8))
* address code review issues [#6](https://github.com/Zxela/claude-monitor/issues/6)-9 ([#10](https://github.com/Zxela/claude-monitor/issues/10)) ([f7f1216](https://github.com/Zxela/claude-monitor/commit/f7f1216e83d5640db324f96712b0182468d03599))
* click parent session card to expand/collapse subagents ([55f9610](https://github.com/Zxela/claude-monitor/commit/55f9610111fe90864db952f161115d035e17d9ee))
* consolidate release pipeline into single workflow ([2f4b3a0](https://github.com/Zxela/claude-monitor/commit/2f4b3a01abadfd8ec512e09b6fe8731815d5abbf))
* correct cache hit % — separate read and creation tokens ([0550b14](https://github.com/Zxela/claude-monitor/commit/0550b1427c26110f216284ad0c7a4537dff71182))
* correct frontend field mismatches for cache tokens, message content, tool types, and cache hit % ([2017414](https://github.com/Zxela/claude-monitor/commit/2017414c15d510db3c7725e4c48541f0736c132c))
* Docker discovery matches .claude mounts (not just .claude/projects) ([ec24605](https://github.com/Zxela/claude-monitor/commit/ec2460565556d15bdedc09aaaff3eafefc1e2209))
* escape backticks and template literals in feed content ([4070175](https://github.com/Zxela/claude-monitor/commit/40701753f739b32e00a6f93f040623982213fcc5))
* even spacing around inline sprites — centered alignment, uniform padding ([0bf0292](https://github.com/Zxela/claude-monitor/commit/0bf0292420528d2f08445a3943b00d55da6f28a9))
* expandable content visibility and periodic session refresh ([4a9f6fd](https://github.com/Zxela/claude-monitor/commit/4a9f6fd709ada0184cceaa02c71e31eba6026cdb))
* graph view shows only active + recently active agents (2 min window) ([0c6334c](https://github.com/Zxela/claude-monitor/commit/0c6334c82aadad5d65452fb3a41942c750d07659))
* hook display shows event type and tool name ([6b31186](https://github.com/Zxela/claude-monitor/commit/6b31186ccb9134b6c99379d383be202f52b20e5f))
* hook events showing empty content ([51360e7](https://github.com/Zxela/claude-monitor/commit/51360e796996983aa615f2a632bd8ebcb18732c8))
* improve session filtering UX ([76b023d](https://github.com/Zxela/claude-monitor/commit/76b023de3513b3cd9f2864a9ec2bca19bcce8c56))
* include cache creation tokens in cache hit % denominator ([c139fc0](https://github.com/Zxela/claude-monitor/commit/c139fc0f4836ef94473af258c4e89b576cea17c3))
* log skipped lines with byte offset, remove wildcard CORS from SSE ([b51a564](https://github.com/Zxela/claude-monitor/commit/b51a564670b682370a22c36382c49b35c4515b02))
* log skipped lines with byte offset, remove wildcard CORS from SSE ([bd2b234](https://github.com/Zxela/claude-monitor/commit/bd2b234af8caf25965ccca0df698af827cbefd54))
* parse usage from message.usage, compute cost from tokens, fix cache field name ([9a3461b](https://github.com/Zxela/claude-monitor/commit/9a3461b7cf230bf1b8a67d98d716a4a111ef4fc4))
* prevent MessageCount inflation from non-conversation types and streaming chunks ([74ea5f3](https://github.com/Zxela/claude-monitor/commit/74ea5f3c6ab8c37ebd38d29d61f8d4cead0d550c))
* remove duplicate bootstrap check in broadcast loop ([f0ba5a9](https://github.com/Zxela/claude-monitor/commit/f0ba5a9069b1751216c14666aacca971f81f67a5))
* simplify and improve codebase after review ([9a10f99](https://github.com/Zxela/claude-monitor/commit/9a10f99ccb11e1572468bc4d20cc3856a68c0d15))
* store sprite interval ID, pause animation when tab hidden (closes [#9](https://github.com/Zxela/claude-monitor/issues/9)) ([f7f1216](https://github.com/Zxela/claude-monitor/commit/f7f1216e83d5640db324f96712b0182468d03599))
* timeline only shows conversation events, clamps durations ([11a8db1](https://github.com/Zxela/claude-monitor/commit/11a8db15fd916d833e2b0591f3992b9b3fead94d))
* use actual JSONL timestamps for startedAt and lastActive ([279c670](https://github.com/Zxela/claude-monitor/commit/279c6709ddb0992d6464bc307f839033ef3ec97b))
* use merge commit for release PRs (not squash) for Release Please compatibility ([17003f8](https://github.com/Zxela/claude-monitor/commit/17003f8fe633768308fdf65eaa4796768457edce))


### Performance Improvements

* debounce UI renders with requestAnimationFrame ([f5fa41b](https://github.com/Zxela/claude-monitor/commit/f5fa41bed0c15d94906e4ea6da6b3540bca53215))
* debounce UI renders with requestAnimationFrame ([e049e8d](https://github.com/Zxela/claude-monitor/commit/e049e8d6823f84e338fd90cc3ce2a5d102a2f76a))

## [1.1.0](https://github.com/Zxela/claude-monitor/compare/v1.0.3...v1.1.0) (2026-03-22)


### Features

* add agent display type, fix tool_use expand, fix tool_result parsing ([e1391a3](https://github.com/Zxela/claude-monitor/commit/e1391a3c0ade0f2b68446a29305f02982a4cea3a))


### Bug Fixes

* escape backticks and template literals in feed content ([4070175](https://github.com/Zxela/claude-monitor/commit/40701753f739b32e00a6f93f040623982213fcc5))


### Performance Improvements

* debounce UI renders with requestAnimationFrame ([f5fa41b](https://github.com/Zxela/claude-monitor/commit/f5fa41bed0c15d94906e4ea6da6b3540bca53215))

## [1.0.3](https://github.com/Zxela/claude-monitor/compare/v1.0.2...v1.0.3) (2026-03-22)


### Bug Fixes

* consolidate release pipeline into single workflow ([2f4b3a0](https://github.com/Zxela/claude-monitor/commit/2f4b3a01abadfd8ec512e09b6fe8731815d5abbf))

## [1.0.2](https://github.com/Zxela/claude-monitor/compare/v1.0.1...v1.0.2) (2026-03-22)


### Bug Fixes

* use merge commit for release PRs (not squash) for Release Please compatibility ([17003f8](https://github.com/Zxela/claude-monitor/commit/17003f8fe633768308fdf65eaa4796768457edce))

## [1.0.1](https://github.com/Zxela/claude-monitor/compare/v1.0.0...v1.0.1) (2026-03-22)


### Bug Fixes

* correct cache hit % — separate read and creation tokens ([0550b14](https://github.com/Zxela/claude-monitor/commit/0550b1427c26110f216284ad0c7a4537dff71182))

## [1.0.1](https://github.com/Zxela/claude-monitor/compare/v1.0.0...v1.0.1) (2026-03-22)


### Bug Fixes

* correct cache hit % — separate read and creation tokens ([0550b14](https://github.com/Zxela/claude-monitor/commit/0550b1427c26110f216284ad0c7a4537dff71182))
