# Changelog

## [2.0.0](https://github.com/canonical/hook-service/compare/v1.4.1...v2.0.0) (2027-01-02)


### ⚠ BREAKING CHANGES

* support standalone gRPC permission publishing ([#441](https://github.com/canonical/hook-service/issues/441))
* PERMISSIONS_PUBLISHING_MODE must now be explicitly set to platform for Kafka publishing (default is noop), and GET /api/v0/status reports mode as noop when publishing is disabled.

### Features

* add standalone gRPC permission publishing with Hydra OAuth2 ([00e18d0](https://github.com/canonical/hook-service/commit/00e18d0279e91535bfbe7757f4a9ed19a254a131)), refs [#405](https://github.com/canonical/hook-service/issues/405)
* authz svc onboarding ([04650a3](https://github.com/canonical/hook-service/commit/04650a3d8d743413317db31f8518798fbf3ee64b))
* kafka client authentication ([4200730](https://github.com/canonical/hook-service/commit/420073086b7d9f06a9fe1456df4a0d4676aec524))
* platform mode ([f0fe08b](https://github.com/canonical/hook-service/commit/f0fe08bd6d43518d75deead9c580a37b0973d021))
* support standalone gRPC permission publishing ([#441](https://github.com/canonical/hook-service/issues/441)) ([5f393fe](https://github.com/canonical/hook-service/commit/5f393fec04bf7b75fa687ebd30cc1e04f500c8b5))


### Bug Fixes

* **deps:** update github.com/canonical/authorization-service digest to 7b49951 ([b93979d](https://github.com/canonical/hook-service/commit/b93979def39b201582716cd4fa5bb55d719e3bf8))
* **deps:** update github.com/canonical/authorization-service digest to 7b49951 ([#467](https://github.com/canonical/hook-service/issues/467)) ([84fde66](https://github.com/canonical/hook-service/commit/84fde6654f502f3012ed09d676514ae2c2e73817))
* **deps:** update go deps ([5c1bdc3](https://github.com/canonical/hook-service/commit/5c1bdc329785ccb5fbac25f86309a05e273433be))
* **deps:** update go deps ([8b666ea](https://github.com/canonical/hook-service/commit/8b666eab72c2e73fe22e96a519cfa8d626c2926a))
* **deps:** update go deps ([213eb06](https://github.com/canonical/hook-service/commit/213eb064c4163e9ed0ba469ca51ce87ecc22cea1))
* **deps:** update go deps ([739c6f7](https://github.com/canonical/hook-service/commit/739c6f7aca9737af2cd84986b0f21b984053e76a))
* **deps:** update go deps ([d73d683](https://github.com/canonical/hook-service/commit/d73d6839eca1d75a5f9b567e85afe19877c8f1e2))
* **deps:** update go deps ([ff1af10](https://github.com/canonical/hook-service/commit/ff1af10e4be4365de1473be04b3eaa2f449963f8))
* **deps:** update go deps ([2fd6e16](https://github.com/canonical/hook-service/commit/2fd6e169990bc8a48088d54f7e1ace182fcc4e01))
* **deps:** update go deps ([209226d](https://github.com/canonical/hook-service/commit/209226d0404cd4d4c44fd63418e301ec047fc144))
* **deps:** update go deps ([4a4a87a](https://github.com/canonical/hook-service/commit/4a4a87a96b739876b719003d512fbd9a664e6bda))
* **deps:** update go deps ([5811f10](https://github.com/canonical/hook-service/commit/5811f105379c875c5cd81ac3d78b49fa7cd43937))
* **deps:** update go deps ([9088d14](https://github.com/canonical/hook-service/commit/9088d14d9716af65712242e8ce5e7ba7a67ed207))
* **deps:** update go deps ([751e01c](https://github.com/canonical/hook-service/commit/751e01c13aac13616fe77d465661e93419e7522e))
* **deps:** update go deps ([b89a9ad](https://github.com/canonical/hook-service/commit/b89a9ada90e1da3d0ac41102f0661b83fec531b7))
* **deps:** update go deps ([#364](https://github.com/canonical/hook-service/issues/364)) ([a33aa86](https://github.com/canonical/hook-service/commit/a33aa864f9ad3b129cbaf814e3ded09366077b1b))
* **deps:** update go deps ([#426](https://github.com/canonical/hook-service/issues/426)) ([9e55386](https://github.com/canonical/hook-service/commit/9e5538606edbb2049da9e774f78cb28c5c5624b9))
* **deps:** update go deps ([#452](https://github.com/canonical/hook-service/issues/452)) ([027f1d3](https://github.com/canonical/hook-service/commit/027f1d33fe7da469ea6de47d2a18a493778265cb))
* **deps:** update go deps ([#459](https://github.com/canonical/hook-service/issues/459)) ([e6914f8](https://github.com/canonical/hook-service/commit/e6914f8a8ef84fc3d0fa3556cd7fc9856d9b0b40))
* **deps:** update go deps ([#466](https://github.com/canonical/hook-service/issues/466)) ([28540c4](https://github.com/canonical/hook-service/commit/28540c4e4d213efa2fa49f0c34bb15e0f57c6267))
* **deps:** update go deps ([#470](https://github.com/canonical/hook-service/issues/470)) ([cdbf0ba](https://github.com/canonical/hook-service/commit/cdbf0ba87f4ccd0a6fe464118e84bb1ff7a7f95d))
* **deps:** update go deps (minor) ([#391](https://github.com/canonical/hook-service/issues/391)) ([f7bac6c](https://github.com/canonical/hook-service/commit/f7bac6cd0acfb9b8181a53c84c63075bc620702a))
* **deps:** update go deps (minor) ([#396](https://github.com/canonical/hook-service/issues/396)) ([1710ca3](https://github.com/canonical/hook-service/commit/1710ca35027cf5fa4ad337557619b85b95eba926))
* **deps:** update go deps (minor) ([#414](https://github.com/canonical/hook-service/issues/414)) ([d002ed0](https://github.com/canonical/hook-service/commit/d002ed0702e6c45abec4c17cfb4ac989aaf07135))
* **deps:** update go deps (minor) ([#434](https://github.com/canonical/hook-service/issues/434)) ([e3337fb](https://github.com/canonical/hook-service/commit/e3337fb990410072ecdd983ac6f10ff09a12aa51))
* **deps:** update go deps (minor) ([#449](https://github.com/canonical/hook-service/issues/449)) ([880507f](https://github.com/canonical/hook-service/commit/880507f5915df7168d119ac173803218eb078161))
* **deps:** update go deps (minor) ([#450](https://github.com/canonical/hook-service/issues/450)) ([afe8012](https://github.com/canonical/hook-service/commit/afe8012884cacd6049039e2cbff3f287feb0707b))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 22e8acf ([8de0ece](https://github.com/canonical/hook-service/commit/8de0ece9db78dcc57263fe5c87692e96a9bf4380))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 22e8acf ([#446](https://github.com/canonical/hook-service/issues/446)) ([395c277](https://github.com/canonical/hook-service/commit/395c2772c87bdb5b7e50e28f1c1f8ae4977f900a))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 28d205f ([93dd789](https://github.com/canonical/hook-service/commit/93dd789f8692b8b08a6ae0411d7520ec12c564b0))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 28d205f ([#443](https://github.com/canonical/hook-service/issues/443)) ([7ed2d7e](https://github.com/canonical/hook-service/commit/7ed2d7e3dfc7fc74db9f26ff13c6b47f7f4847cd))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 6871568 ([8ccf578](https://github.com/canonical/hook-service/commit/8ccf57881e6bf109bbb73add1328c1d38e42a27b))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 6871568 ([#468](https://github.com/canonical/hook-service/issues/468)) ([95df71d](https://github.com/canonical/hook-service/commit/95df71da02b955c1ed01725d8f16382f4a6dd6ec))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 828f6ef ([97c51c9](https://github.com/canonical/hook-service/commit/97c51c9540ea4f710f68dfeceeca852eb4266cae))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 828f6ef ([#440](https://github.com/canonical/hook-service/issues/440)) ([8f7f6d9](https://github.com/canonical/hook-service/commit/8f7f6d90471b19db97bef467ec7e9a9090c615fd))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to fd2c768 ([2142ce0](https://github.com/canonical/hook-service/commit/2142ce03a92554dfc6dbd3985e82f93534cae96c))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to fd2c768 ([#421](https://github.com/canonical/hook-service/issues/421)) ([379186c](https://github.com/canonical/hook-service/commit/379186c0c551fb1290939e601dc253bfeb078e6f))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.6 ([1b67a1f](https://github.com/canonical/hook-service/commit/1b67a1f1828ce63a3001c5aa6bf6f5b0696ab5c3))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.6 ([#402](https://github.com/canonical/hook-service/issues/402)) ([329090f](https://github.com/canonical/hook-service/commit/329090f941a4885345f08cfd940918cc666595c7))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.34.0 ([39ba7c9](https://github.com/canonical/hook-service/commit/39ba7c90de7d89884731002ebf5e32103a1aba05))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.34.0 ([#424](https://github.com/canonical/hook-service/issues/424)) ([ac03ae7](https://github.com/canonical/hook-service/commit/ac03ae789162498844d1625ca70607102dc983ad))
* **deps:** update module github.com/jackc/pgx/v5 to v5.12.0 ([529c395](https://github.com/canonical/hook-service/commit/529c395d1f6f0e06919042db44c1f1cda02b2617))
* **deps:** update module github.com/jackc/pgx/v5 to v5.12.0 ([#401](https://github.com/canonical/hook-service/issues/401)) ([a83fb17](https://github.com/canonical/hook-service/commit/a83fb1751a09c5efd10d54b22c2de658aea81eea))
* **deps:** update module github.com/jackc/pgx/v5 to v5.13.0 ([f4c6dd7](https://github.com/canonical/hook-service/commit/f4c6dd7e01b04bd1ab0bccc3796dbeaf5a07f373))
* **deps:** update module github.com/jackc/pgx/v5 to v5.13.0 ([#416](https://github.com/canonical/hook-service/issues/416)) ([34ee7a4](https://github.com/canonical/hook-service/commit/34ee7a4d0dd15935fe59b01f8d41e2667d9a8071))
* **deps:** update module github.com/jackc/pgx/v5 to v5.14.1 ([0f4cfb7](https://github.com/canonical/hook-service/commit/0f4cfb76775b09699c360bc0363deaf54cbae8ce))
* **deps:** update module github.com/jackc/pgx/v5 to v5.14.1 ([#471](https://github.com/canonical/hook-service/issues/471)) ([2cfdcd9](https://github.com/canonical/hook-service/commit/2cfdcd9a404c625aec995bf54db58d5dbc59e47c))
* **deps:** update module github.com/k-capehart/go-salesforce/v2 to v3 ([f8baebf](https://github.com/canonical/hook-service/commit/f8baebf4fe77389cd0ebc5f18bd73dc904a8fcd1))
* **deps:** update module github.com/pressly/goose/v3 to v3.30.1 ([ccb9645](https://github.com/canonical/hook-service/commit/ccb9645f7db0b7ce1702b49c89cafc531e6f396f))
* **deps:** update module github.com/pressly/goose/v3 to v3.30.1 ([#419](https://github.com/canonical/hook-service/issues/419)) ([d4a5964](https://github.com/canonical/hook-service/commit/d4a5964bfba8c08a23c7f649d107b0175edbd71f))
* **deps:** update module github.com/pressly/goose/v3 to v3.30.2 ([808ad9a](https://github.com/canonical/hook-service/commit/808ad9ac92e07196d73cebef57ff77272cd371be))
* **deps:** update module github.com/pressly/goose/v3 to v3.30.2 ([#436](https://github.com/canonical/hook-service/issues/436)) ([c9c59e5](https://github.com/canonical/hook-service/commit/c9c59e5d7e90baaab92540b4c583335d0dcdf29a))
* **deps:** update module github.com/segmentio/kafka-go to v0.4.51 ([b13ad72](https://github.com/canonical/hook-service/commit/b13ad725d554c87f24cbbda129ad227be1842cad))
* **deps:** update module github.com/segmentio/kafka-go to v0.4.51 ([#384](https://github.com/canonical/hook-service/issues/384)) ([ea6791b](https://github.com/canonical/hook-service/commit/ea6791b21f5074bf38fc80a01dd78bd9c07f6f91))
* fix the local devevelopment setup ([b870553](https://github.com/canonical/hook-service/commit/b870553195a6fec5931787f56ee6b243b427dc36))
* **hooks:** clear stale groups claim when token refresh finds no groups ([62fc8ed](https://github.com/canonical/hook-service/commit/62fc8ed9dfbf4ac46c54b5818612f8a3a4d06ad9))

## [1.4.1](https://github.com/canonical/hook-service/compare/v1.4.0...v1.4.1) (2026-10-07)


### Bug Fixes

* **deps:** update go deps ([f1cb382](https://github.com/canonical/hook-service/commit/f1cb382b393abc2c6b84017c8b2e2a68754d61d8))
* **deps:** update go deps (minor) ([#353](https://github.com/canonical/hook-service/issues/353)) ([6fec907](https://github.com/canonical/hook-service/commit/6fec907a9a6b1a68d9e786bcf6c84f30a0b13346))
* **deps:** update module github.com/exaring/otelpgx to v0.12.1 ([5f5de0c](https://github.com/canonical/hook-service/commit/5f5de0c58c407696527df7f2b2c5508adc8b81ac))
* **deps:** update module github.com/exaring/otelpgx to v0.12.1 ([#378](https://github.com/canonical/hook-service/issues/378)) ([b841924](https://github.com/canonical/hook-service/commit/b8419245d44b7f3bd6ac8a45495723a7ca57483b))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.5 ([4a48440](https://github.com/canonical/hook-service/commit/4a48440670b7e922413db2323a7eeec29a1cda92))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.5 ([#367](https://github.com/canonical/hook-service/issues/367)) ([1206388](https://github.com/canonical/hook-service/commit/1206388501b75c69934859e72c38f58e17dd5495))
* **deps:** update module github.com/openfga/language/pkg/go to v0.3.2 ([3c0f38e](https://github.com/canonical/hook-service/commit/3c0f38e88cfd0f90b6fb7080d60e817c6f076559))
* **deps:** update module github.com/openfga/language/pkg/go to v0.3.2 ([#372](https://github.com/canonical/hook-service/issues/372)) ([1f3ef60](https://github.com/canonical/hook-service/commit/1f3ef600baacdd55f3453216daf5038db309ac73))
* **security:** resolve CVEs by upgrading moby/go-archive and decoupling hydra DTOs ([a9e7189](https://github.com/canonical/hook-service/commit/a9e718929f70a7e1b94b86c90cb1aae1bb6dded6))

## [1.4.0](https://github.com/canonical/hook-service/compare/v1.3.1...v1.4.0) (2026-09-11)


### Features

* **auth:** add gRPC stream JWT interceptor ([791529c](https://github.com/canonical/hook-service/commit/791529cd29327cd872edd487baea40580537cc33))
* **cmd:** wire dual-server lifecycle with graceful shutdown ([b7c8f8c](https://github.com/canonical/hook-service/commit/b7c8f8cb7a708100f84baa6a71f084fbfb0f5091))
* **config:** add replica database environment variables to EnvSpec ([12234e2](https://github.com/canonical/hook-service/commit/12234e2c1159e4450f9c5180815f6e28d5f3323b))
* **db:** add read-only replica pool with context-based routing and lag awareness ([0960972](https://github.com/canonical/hook-service/commit/0960972a8a39ea3acff5f8babe3adcaf5f8a4a01))
* **groups:** add gRPC mapping handlers with error mapping ([98730f7](https://github.com/canonical/hook-service/commit/98730f7e440deb33770054fc79b48566f7dbb17b))
* **groups:** add streaming interfaces and domain errors ([b5a7847](https://github.com/canonical/hook-service/commit/b5a78472dbebe5c9a54ee21a6e96a7ef8bdc5264))
* **grpc:** add database replica routing interceptors and configurable concurrent streams ([6b6ac9c](https://github.com/canonical/hook-service/commit/6b6ac9c747c22c61ac4245eea1233d1560bfcc90))
* **proto:** stage GroupsMappingService streaming RPC definition ([f7cc04c](https://github.com/canonical/hook-service/commit/f7cc04c9fe73e0b8bc1fe393287fd02b419176d6))
* **storage:** add callback-based streaming with tenant filtering ([5f4ffbe](https://github.com/canonical/hook-service/commit/5f4ffbefe079b2247a14b9e752d9abaf48bd0bc9))


### Bug Fixes

* add grpc timeout and keepalive ([f9a9710](https://github.com/canonical/hook-service/commit/f9a9710e949cc5c76c9dc849d1414cd250d03b4f))
* ci artifact name ([2718efe](https://github.com/canonical/hook-service/commit/2718efe46e92637873816363b6d21d81d32e3e4d))
* ci artifact name ([#309](https://github.com/canonical/hook-service/issues/309)) ([57d2e79](https://github.com/canonical/hook-service/commit/57d2e7918444336a1aef1b7dc337d56addcc5257))
* **cmd:** bound gRPC graceful shutdown with 15s deadline ([2d1b6b1](https://github.com/canonical/hook-service/commit/2d1b6b1f90d5badae855ea546efd1ac230ec573a))
* **db:** default ReplicaMaxConns to MaxConns if unspecified ([1c9740d](https://github.com/canonical/hook-service/commit/1c9740d7168b419a123afd59cd839fc091277b06))
* **db:** resolve replication lag monitor silent bypass and add fail-safe ([a2213e8](https://github.com/canonical/hook-service/commit/a2213e8dab739624b7e04c2f898dcdeec2cc8652))
* **deps:** update go deps ([e929e0d](https://github.com/canonical/hook-service/commit/e929e0dbc6b09c075ac9df87f39073030c80e89b))
* **deps:** update go deps ([783dca6](https://github.com/canonical/hook-service/commit/783dca6b068230280ed652e24594b33098cfad29))
* **deps:** update go deps ([339176e](https://github.com/canonical/hook-service/commit/339176ee03edde99cf4c593b7d7498a24c6250a9))
* **deps:** update go deps ([ad87110](https://github.com/canonical/hook-service/commit/ad871101ba1035264e28b9a039f61e96cf834ed3))
* **deps:** update go deps ([ae85780](https://github.com/canonical/hook-service/commit/ae85780d1646726d704eab242d3060987ceb4b46))
* **deps:** update go deps ([6877a00](https://github.com/canonical/hook-service/commit/6877a008f23f31fae8d5db6f82602cb288178bc1))
* **deps:** update go deps ([#269](https://github.com/canonical/hook-service/issues/269)) ([0a74960](https://github.com/canonical/hook-service/commit/0a74960e009c24dd84b0e327076d11f1b6960742))
* **deps:** update go deps ([#323](https://github.com/canonical/hook-service/issues/323)) ([295273b](https://github.com/canonical/hook-service/commit/295273b98a58d083ba92ac2814e32598373b91d1))
* **deps:** update go deps (minor) ([#306](https://github.com/canonical/hook-service/issues/306)) ([75ae19f](https://github.com/canonical/hook-service/commit/75ae19ff1cbca8c18bb7071b85b41c544f0616c7))
* **deps:** update go deps (minor) ([#316](https://github.com/canonical/hook-service/issues/316)) ([c92705b](https://github.com/canonical/hook-service/commit/c92705b1c7c3e9a843ae4951841047312460615a))
* **deps:** update go deps (minor) ([#328](https://github.com/canonical/hook-service/issues/328)) ([8b68290](https://github.com/canonical/hook-service/commit/8b6829032b18d31d4f22059c4c86e5be7b713f91))
* **deps:** update go deps (patch) ([#312](https://github.com/canonical/hook-service/issues/312)) ([58b97be](https://github.com/canonical/hook-service/commit/58b97be8a7a2ccf04480c528e61d3c40f7f776ed))
* **deps:** update module github.com/go-chi/chi/v5 to v5.3.1 ([f1da71d](https://github.com/canonical/hook-service/commit/f1da71db84df8fba66eab03a13ece97ee2689677))
* **deps:** update module github.com/go-chi/chi/v5 to v5.3.1 ([#297](https://github.com/canonical/hook-service/issues/297)) ([db437e8](https://github.com/canonical/hook-service/commit/db437e80ee30f5f2c70bad622a18fb228416c796))
* **deps:** update module golang.org/x/net to v0.59.0 ([8995159](https://github.com/canonical/hook-service/commit/8995159282a05b96547b73d2af44e524c81edf9a))
* **deps:** update module golang.org/x/net to v0.59.0 ([#347](https://github.com/canonical/hook-service/issues/347)) ([d8a20ba](https://github.com/canonical/hook-service/commit/d8a20ba41000e98caa637e11e24c1200f0ca955c))
* **deps:** update module google.golang.org/grpc to v1.82.1 [security] ([0177585](https://github.com/canonical/hook-service/commit/017758563ded1f93355c471b7e11cf89bbc03fc7))
* **deps:** update module google.golang.org/grpc to v1.82.1 [security] ([#321](https://github.com/canonical/hook-service/issues/321)) ([c6c2881](https://github.com/canonical/hook-service/commit/c6c28819db4835c3288a1c9529a1d6b378a8531e))
* dynamic tenant filtering in groups streaming ([bdc7f2d](https://github.com/canonical/hook-service/commit/bdc7f2dfa7b17f069aeb62b58610bb02ef8705cc))
* **groups:** wrap stream send errors with ErrStreamInterrupted ([6a8d8bd](https://github.com/canonical/hook-service/commit/6a8d8bda4d2790026cd478723b55708ec0c382d6))
* **test:** configure ReplicaMaxConns and perform safe nil checks in lag fallback test ([ecbb235](https://github.com/canonical/hook-service/commit/ecbb2352349077b8026e0bb5bf6acfe197f60959))
* use grpc to call tenant service ([640f198](https://github.com/canonical/hook-service/commit/640f198133c8f099bf36077f4fd19318674f8ad3))

## [1.3.1](https://github.com/canonical/hook-service/compare/v1.3.0...v1.3.1) (2026-06-08)


### Bug Fixes

* add group, user subcommands and --sync ([04c0ec1](https://github.com/canonical/hook-service/commit/04c0ec1bd7afe0304831f45319ee61b910ffa20c))
* **deps:** update go deps ([06a12e6](https://github.com/canonical/hook-service/commit/06a12e633a8ae2f66c7ef6100f6459bbfe55cdc0))
* **deps:** update go deps ([2579943](https://github.com/canonical/hook-service/commit/25799433e3a14f82426beef79bf9e56e568d1f74))
* **deps:** update go deps (minor) ([#264](https://github.com/canonical/hook-service/issues/264)) ([cc2da6f](https://github.com/canonical/hook-service/commit/cc2da6ff38b3e5f9204ee9cdca6054b2945d8c21))
* **deps:** update go deps to v1.44.0 ([51716c4](https://github.com/canonical/hook-service/commit/51716c4978dfdf2e15a10213135b30ea556dba38))
* **deps:** update go deps to v1.44.0 ([#262](https://github.com/canonical/hook-service/issues/262)) ([19a7bc4](https://github.com/canonical/hook-service/commit/19a7bc41cbd6e8ae21562c59b01ab9ed44403220))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 0a33c5d ([e8b1d12](https://github.com/canonical/hook-service/commit/e8b1d1229f7e68d76b1a534f0197ea148afbe487))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 0a33c5d ([#256](https://github.com/canonical/hook-service/issues/256)) ([f1b21c0](https://github.com/canonical/hook-service/commit/f1b21c082b1c206e55c7de6d26f6b14b6be200e5))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 3dc84a4 ([122d431](https://github.com/canonical/hook-service/commit/122d43145153ab2a89e07774bc423af3e5f6454c))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 3dc84a4 ([#260](https://github.com/canonical/hook-service/issues/260)) ([d21bcc7](https://github.com/canonical/hook-service/commit/d21bcc7a45f320dc0d8662aeda9240e3745ac97e))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 60b97b3 ([a696f6d](https://github.com/canonical/hook-service/commit/a696f6d0f8368191e9ab46107915cb73555dd8d2))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 60b97b3 ([#243](https://github.com/canonical/hook-service/issues/243)) ([0cd4714](https://github.com/canonical/hook-service/commit/0cd471493b51ff1b93daec48b8833f5d01dfdb2e))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.3 ([9eb17c9](https://github.com/canonical/hook-service/commit/9eb17c912db67f3f5a832a66c31260ef770a0f3d))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.3 ([#265](https://github.com/canonical/hook-service/issues/265)) ([388cf1a](https://github.com/canonical/hook-service/commit/388cf1aa2a0aa9571dc227c864fcc364e2145bf1))
* **deps:** update module golang.org/x/net to v0.54.0 ([e94e9f6](https://github.com/canonical/hook-service/commit/e94e9f6016867e0b1ebfdb015dcedeabf905bf8a))
* **deps:** update module golang.org/x/net to v0.54.0 ([#248](https://github.com/canonical/hook-service/issues/248)) ([73c9cab](https://github.com/canonical/hook-service/commit/73c9cab71d9989dc4b07cad0fa28869253c104a8))
* **deps:** update module google.golang.org/grpc to v1.81.0 ([9662b75](https://github.com/canonical/hook-service/commit/9662b754c24a61fc27ce701c82633ca0334b7055))
* **deps:** update module google.golang.org/grpc to v1.81.0 ([#239](https://github.com/canonical/hook-service/issues/239)) ([8b82fa6](https://github.com/canonical/hook-service/commit/8b82fa6e25ce8c98bda3f5af0c085eab7d68ff51))
* **deps:** update module google.golang.org/grpc to v1.81.1 ([ed7d62c](https://github.com/canonical/hook-service/commit/ed7d62c4e165ba61cc4115c6f7b7b57f4b9b16fa))
* **deps:** update module google.golang.org/grpc to v1.81.1 ([#252](https://github.com/canonical/hook-service/issues/252)) ([4595238](https://github.com/canonical/hook-service/commit/459523862f48e402b16a9d5e798aae550a5839aa))
* preserve hydra session ([feface8](https://github.com/canonical/hook-service/commit/feface89491190ea5325dd2c453b5b4b1636a23f))

## [1.3.0](https://github.com/canonical/hook-service/compare/v1.2.0...v1.3.0) (2026-05-01)


### Features

* parallelize groups and tenant lookups ([722e363](https://github.com/canonical/hook-service/commit/722e363bb74732e635da64878af4587579eb6f47))


### Bug Fixes

* add integration with tenant service ([ef3c047](https://github.com/canonical/hook-service/commit/ef3c0475fcecc5c91a5cbe42e0eefdd03e38565b))
* add semaphore and request timeouts ([9a6ede2](https://github.com/canonical/hook-service/commit/9a6ede236eabbae07008530edbd88f2e4f50e7a6))
* catch marshalling err, use default client ([84cbb03](https://github.com/canonical/hook-service/commit/84cbb0399c6ad866b40820704f57a8913ec25227))
* **deps:** update go deps ([81f0536](https://github.com/canonical/hook-service/commit/81f05366051440c0c5bcd7855d669365c8d6aa80))
* **deps:** update go deps ([6a605f7](https://github.com/canonical/hook-service/commit/6a605f7a5df2298bad468b183d9c54d5873e68ac))
* **deps:** update go deps ([7e4cd29](https://github.com/canonical/hook-service/commit/7e4cd29088dbcbf2daa442b57b0e3624a7adcf0d))
* **deps:** update go deps (minor) ([#200](https://github.com/canonical/hook-service/issues/200)) ([237c5ad](https://github.com/canonical/hook-service/commit/237c5ad6a0778e7a58a6bbf63417240837d584b6))
* **deps:** update go deps (minor) ([#220](https://github.com/canonical/hook-service/issues/220)) ([017c42f](https://github.com/canonical/hook-service/commit/017c42fd458ac881e6cce046d148d8c1b85c5ae2))
* **deps:** update go deps (patch) ([#221](https://github.com/canonical/hook-service/issues/221)) ([fdd4957](https://github.com/canonical/hook-service/commit/fdd4957450282357c11728aa6195ff2883aed935))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 0b37fe3 ([8e972b0](https://github.com/canonical/hook-service/commit/8e972b0db51d6090e7cf74c521f2a3e8b8df13e3))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 0b37fe3 ([#206](https://github.com/canonical/hook-service/issues/206)) ([7489eb6](https://github.com/canonical/hook-service/commit/7489eb6ccbd9b3922a702002aa2d22378b631b02))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 84a4fc4 ([3c281c6](https://github.com/canonical/hook-service/commit/3c281c6e3907f510bdd133b714bead467fb558b9))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 84a4fc4 ([#202](https://github.com/canonical/hook-service/issues/202)) ([b0495f4](https://github.com/canonical/hook-service/commit/b0495f4f2a13c1b1eb7f922f44101568fa490313))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to d00831a ([2ce284b](https://github.com/canonical/hook-service/commit/2ce284bf2eb871b7b1cb44ab15893ead2aa98775))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to d00831a ([#211](https://github.com/canonical/hook-service/issues/211)) ([fb7269e](https://github.com/canonical/hook-service/commit/fb7269e17ed0d05b11b46a74e05f72f956983e33))
* **deps:** update module github.com/jackc/pgx/v5 to v5.9.0 ([73cbc18](https://github.com/canonical/hook-service/commit/73cbc187c96a33ae6eab9e225b65d6f739c911f6))
* **deps:** update module github.com/jackc/pgx/v5 to v5.9.0 ([#213](https://github.com/canonical/hook-service/issues/213)) ([2c4e0e4](https://github.com/canonical/hook-service/commit/2c4e0e4a3d2d1be425a92a85d043007b0f9a6f99))
* **deps:** update module github.com/jackc/pgx/v5 to v5.9.1 ([a62883a](https://github.com/canonical/hook-service/commit/a62883a4b83a80be1415d9c8257810a9e6c9090a))
* **deps:** update module github.com/jackc/pgx/v5 to v5.9.1 ([#214](https://github.com/canonical/hook-service/issues/214)) ([217ee75](https://github.com/canonical/hook-service/commit/217ee75797642bd9a80ce5b82372a0fc22a7ecab))
* **deps:** update module github.com/jackc/pgx/v5 to v5.9.2 [security] ([50d5657](https://github.com/canonical/hook-service/commit/50d56578ba0b3e083e3105c7f35f055e6f91e2ec))
* **deps:** update module github.com/jackc/pgx/v5 to v5.9.2 [security] ([#226](https://github.com/canonical/hook-service/issues/226)) ([730f4c9](https://github.com/canonical/hook-service/commit/730f4c9ce4cab2ad3abeb3024b09258c6752ea10))
* **deps:** update module github.com/openfga/language/pkg/go to v0.2.1 ([29a0892](https://github.com/canonical/hook-service/commit/29a0892755403cafd239e2d97986f03ac464bd17))
* **deps:** update module github.com/openfga/language/pkg/go to v0.2.1 ([#215](https://github.com/canonical/hook-service/issues/215)) ([afcb565](https://github.com/canonical/hook-service/commit/afcb565da845fa6f8727feb94258cddcbec7c30c))
* **deps:** update module go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp to v1.43.0 [security] ([43159b1](https://github.com/canonical/hook-service/commit/43159b1ba2060913ceeadb561a72b246a2fd132b))
* **deps:** update module go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp to v1.43.0 [security] ([#223](https://github.com/canonical/hook-service/issues/223)) ([ad27acf](https://github.com/canonical/hook-service/commit/ad27acf1f8e1739539e47847ff56e169ecb2e64f))
* **deps:** update module go.opentelemetry.io/otel/sdk to v1.43.0 [security] ([66208a9](https://github.com/canonical/hook-service/commit/66208a9d3614f6ae8bd4e79282c7fc831c9c9063))
* **deps:** update module go.opentelemetry.io/otel/sdk to v1.43.0 [security] ([#224](https://github.com/canonical/hook-service/issues/224)) ([b17c7c9](https://github.com/canonical/hook-service/commit/b17c7c97c2d2aa8c70be9d0178f612e54f73869a))
* **deps:** update module golang.org/x/net to v0.52.0 ([375ab53](https://github.com/canonical/hook-service/commit/375ab53c85667b0b691d36cc201fa82cb3c84417))
* **deps:** update module golang.org/x/net to v0.52.0 ([#204](https://github.com/canonical/hook-service/issues/204)) ([2e9a376](https://github.com/canonical/hook-service/commit/2e9a376c60c117b1eb4b03dd34e9e156e0b21b2d))
* **deps:** update module google.golang.org/grpc to v1.79.2 ([ae3651c](https://github.com/canonical/hook-service/commit/ae3651cced32a7e06966c71d07842fd4dc8c6a2b))
* **deps:** update module google.golang.org/grpc to v1.79.2 ([#199](https://github.com/canonical/hook-service/issues/199)) ([13588a1](https://github.com/canonical/hook-service/commit/13588a14ae46a6c938a9502e99e94a4b1ad71da1))
* **deps:** update module google.golang.org/grpc to v1.79.3 ([a8783bf](https://github.com/canonical/hook-service/commit/a8783bf48bb8e3a44298576964ec404b7e351e12))
* **deps:** update module google.golang.org/grpc to v1.79.3 ([#208](https://github.com/canonical/hook-service/issues/208)) ([0cd86b5](https://github.com/canonical/hook-service/commit/0cd86b5d266b614ff9690bfc6e64c417746fa0ae))
* introduce routine pool to run conc tasks ([4460884](https://github.com/canonical/hook-service/commit/446088424f666f1a6a2630975e39ab24df66b1f6))
* use context to timeout ([a41bacc](https://github.com/canonical/hook-service/commit/a41bacc2c4a68fefea51b7f93fe137b9af0ffdda))

## [1.2.0](https://github.com/canonical/hook-service/compare/v1.1.3...v1.2.0) (2026-03-04)


### Features

* add importer cmd for sourcing data from salesforce (or other drivers) ([587775e](https://github.com/canonical/hook-service/commit/587775ea63887336a5c33dc9ed58c7af9e12fcfa))
* drop salesforce dependency, rely only on 'local|db' groups ([41977ee](https://github.com/canonical/hook-service/commit/41977ee28594a72ac26a00f85f6c67a3d0407e83))


### Bug Fixes

* **deps:** update go deps ([9199477](https://github.com/canonical/hook-service/commit/9199477ed6788f97bed0216cdf5a0d26f08395d8))
* **deps:** update go deps ([2f8bc0c](https://github.com/canonical/hook-service/commit/2f8bc0cd462a5e4d7fae2f836442c00cecdef0f3))
* **deps:** update go deps (minor) ([#185](https://github.com/canonical/hook-service/issues/185)) ([a8604ad](https://github.com/canonical/hook-service/commit/a8604ad020b82a387847be72beb4533ba2c497ba))
* **deps:** update go deps (minor) ([#191](https://github.com/canonical/hook-service/issues/191)) ([10006c1](https://github.com/canonical/hook-service/commit/10006c1609fe48151a450609ae6080982730d191))
* drop memory.go files ([bb53669](https://github.com/canonical/hook-service/commit/bb53669e1d7481a8711d52b3ce80a2ef517319fc))
* move constant for default tenant to storage package ([4e83689](https://github.com/canonical/hook-service/commit/4e8368903b6f1e9fe82756b1b104c6d77d08619f))

## [1.1.3](https://github.com/canonical/hook-service/compare/v1.1.2...v1.1.3) (2026-02-23)


### Bug Fixes

* **deps:** update go deps ([875cdc5](https://github.com/canonical/hook-service/commit/875cdc5d889e34ea472c7ca2958c84f7c8ccc32a))
* **deps:** update go deps (minor) ([#176](https://github.com/canonical/hook-service/issues/176)) ([32a1b52](https://github.com/canonical/hook-service/commit/32a1b525e8bd6a3e4b11a9f3bfab185971f92f14))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 2f722ef ([6da6a35](https://github.com/canonical/hook-service/commit/6da6a35053141417a4c21e64c80e1d5b8664c1a7))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 2f722ef ([#182](https://github.com/canonical/hook-service/issues/182)) ([2ff0043](https://github.com/canonical/hook-service/commit/2ff0043ff9dd0a8f6a40d693554e457a5da9c5c0))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.5 ([90fd56b](https://github.com/canonical/hook-service/commit/90fd56bbab62f3c519959f2beaf4c731f8aed6af))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.5 ([#174](https://github.com/canonical/hook-service/issues/174)) ([6ce37c7](https://github.com/canonical/hook-service/commit/6ce37c7e7adc0e243ff97cc7184e0d700017a7bc))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.8 ([ad18f7a](https://github.com/canonical/hook-service/commit/ad18f7a856115fd2a5f5c33fc6d51a4aa90202a7))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.8 ([#177](https://github.com/canonical/hook-service/issues/177)) ([22280ca](https://github.com/canonical/hook-service/commit/22280ca34cbbdf4833d8432ec11e36b7bed6afdd))
* **deps:** update module github.com/pressly/goose/v3 to v3.27.0 ([ee21a3b](https://github.com/canonical/hook-service/commit/ee21a3b554c2db34341519196041679f46f4a8e3))
* **deps:** update module github.com/pressly/goose/v3 to v3.27.0 ([#181](https://github.com/canonical/hook-service/issues/181)) ([17747df](https://github.com/canonical/hook-service/commit/17747df5042bbf009000174a66ce4014de667b45))

## [1.1.2](https://github.com/canonical/hook-service/compare/v1.1.1...v1.1.2) (2026-02-05)


### Bug Fixes

* allow user to disable authn ([706d114](https://github.com/canonical/hook-service/commit/706d1144e79a5dda49d8256c3da5cbaae47720ae))

## [1.1.1](https://github.com/canonical/hook-service/compare/v1.1.0...v1.1.1) (2026-02-04)


### Bug Fixes

* change permissions of certs folder ([da95f03](https://github.com/canonical/hook-service/commit/da95f0373fcbdbd3f228af1a4f63e8a6a4f81977))
* **deps:** update go deps ([b23eda4](https://github.com/canonical/hook-service/commit/b23eda4fb53d00c258afeb4f9ac3fc4775f59350))
* **deps:** update go deps (minor) ([#167](https://github.com/canonical/hook-service/issues/167)) ([9a6b958](https://github.com/canonical/hook-service/commit/9a6b95884553d5daa9792d3d9cebd809f00856ef))

## [1.1.0](https://github.com/canonical/hook-service/compare/v1.0.4...v1.1.0) (2026-02-03)


### Features

* add tracing span attributes in webhook handler ([a429847](https://github.com/canonical/hook-service/commit/a429847754115e66f30b5816f237658057aa4a44))
* configure Hydra to use top-level claims for groups ([a38de50](https://github.com/canonical/hook-service/commit/a38de50a8d1c1035ad675343f7d721a05dec6fa9))
* define authentication interfaces ([f22de85](https://github.com/canonical/hook-service/commit/f22de852e9cc05df0e302a374e293281f922305a))


### Bug Fixes

* **deps:** update go deps ([87ea177](https://github.com/canonical/hook-service/commit/87ea17795559326248e34230e3b798b68e74657e))
* **deps:** update go deps (minor) ([#137](https://github.com/canonical/hook-service/issues/137)) ([8258530](https://github.com/canonical/hook-service/commit/825853096386bc5b4bd93c606dd8088d62cae286))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 3f89685 ([811bc9a](https://github.com/canonical/hook-service/commit/811bc9ac63d3e76ef680b5950287cef2009429ef))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 3f89685 ([#141](https://github.com/canonical/hook-service/issues/141)) ([14b7d6e](https://github.com/canonical/hook-service/commit/14b7d6ed0bb59357e47155053e7297a4d56c034a))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 8636f87 ([8092e07](https://github.com/canonical/hook-service/commit/8092e07b949946ab5b314097a5930085c8eb7c43))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 8636f87 ([#158](https://github.com/canonical/hook-service/issues/158)) ([824d5d5](https://github.com/canonical/hook-service/commit/824d5d567e730308c1bb92b4268bb50244901625))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 8e98ce8 ([dff72fb](https://github.com/canonical/hook-service/commit/dff72fbdd6a7281b1a46835c8da7527bad221412))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 8e98ce8 ([#155](https://github.com/canonical/hook-service/issues/155)) ([d7b4407](https://github.com/canonical/hook-service/commit/d7b4407139c7c5e4899a48f9f1d6b97e5351c53e))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 99fd39f ([925c102](https://github.com/canonical/hook-service/commit/925c102b9e3e631b7bca47adf5e8e12225fa254b))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 99fd39f ([#139](https://github.com/canonical/hook-service/issues/139)) ([5bd9754](https://github.com/canonical/hook-service/commit/5bd9754795ff90e43ef00b35e5fe2c7a612cf3cb))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to b8f7ae3 ([9461e2b](https://github.com/canonical/hook-service/commit/9461e2b1cf76292944365216b38fe9c47f43019f))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to b8f7ae3 ([#152](https://github.com/canonical/hook-service/issues/152)) ([d342d3f](https://github.com/canonical/hook-service/commit/d342d3f45fd854d5d9a9f7be4d9ad52d4aeac5ac))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.4 ([c26ac48](https://github.com/canonical/hook-service/commit/c26ac480e75c8573db730a8891b8538b0d51905c))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.4 ([#142](https://github.com/canonical/hook-service/issues/142)) ([699ed92](https://github.com/canonical/hook-service/commit/699ed923213ead63494757a5b2dcc6318f7b28f9))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.5 ([bec6fe9](https://github.com/canonical/hook-service/commit/bec6fe9bd118195d485f5083f9465f5cf90f69ae))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.5 ([#153](https://github.com/canonical/hook-service/issues/153)) ([70cf019](https://github.com/canonical/hook-service/commit/70cf0199385e0025ec61a8009d3a8f0bc223197a))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.6 ([2403102](https://github.com/canonical/hook-service/commit/24031020c8046b06bf451d7ededea06bffd92bb1))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.6 ([#160](https://github.com/canonical/hook-service/issues/160)) ([0a380b3](https://github.com/canonical/hook-service/commit/0a380b3e129646e4bea7b883a617ae0f115f5698))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.7 ([8d2cf74](https://github.com/canonical/hook-service/commit/8d2cf74ec484f043a00e81ace28b7409ea302edf))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.7 ([#162](https://github.com/canonical/hook-service/issues/162)) ([e2cba69](https://github.com/canonical/hook-service/commit/e2cba6907d7c88be4add03f0a80fb6938a37899c))
* **openfga:** Configure OpenFGA client telemetry using SDK's Telemetry field ([ef6a83c](https://github.com/canonical/hook-service/commit/ef6a83c52601a3dc41da1fa90990768e709deda6))
* skip authz for service accounts with empty audience ([af777bc](https://github.com/canonical/hook-service/commit/af777bcbb7c79777e67b70b753ac56135e26ecf2))

## [1.0.4](https://github.com/canonical/hook-service/compare/v1.0.3...v1.0.4) (2025-12-27)


### Bug Fixes

* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 0a764e5 ([8f76d02](https://github.com/canonical/hook-service/commit/8f76d02c62675de72b2b4eab42ed4b25475f2f1d))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 0a764e5 ([#129](https://github.com/canonical/hook-service/issues/129)) ([44ab5f4](https://github.com/canonical/hook-service/commit/44ab5f48377860d27e08e26a78478f5d292176b1))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.0 ([e13b66b](https://github.com/canonical/hook-service/commit/e13b66b2fa2ed3a2360690e26ee153b5b2bb55a4))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.0 ([#128](https://github.com/canonical/hook-service/issues/128)) ([9fa9740](https://github.com/canonical/hook-service/commit/9fa9740e725576faaefb87daef94706c3599a535))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.1 ([678d4be](https://github.com/canonical/hook-service/commit/678d4be2f30dcef18e230e7c6fd63c1675ff705b))
* **deps:** update module github.com/go-playground/validator/v10 to v10.30.1 ([#131](https://github.com/canonical/hook-service/issues/131)) ([d980131](https://github.com/canonical/hook-service/commit/d980131920ac212dadecd51eed0c3aab81f02649))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.4 ([c015195](https://github.com/canonical/hook-service/commit/c0151951c3a144651833fa8ca258fcc3c9b1bc38))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.4 ([#132](https://github.com/canonical/hook-service/issues/132)) ([042c432](https://github.com/canonical/hook-service/commit/042c432e789e5a4009571bd59f2fe7aa9c75af98))
* **deps:** update module github.com/jackc/pgx/v5 to v5.8.0 ([4fd49ae](https://github.com/canonical/hook-service/commit/4fd49ae910dbe3e5b01ff55b1a5924ebfe9ea261))
* **deps:** update module github.com/jackc/pgx/v5 to v5.8.0 ([#133](https://github.com/canonical/hook-service/issues/133)) ([4831030](https://github.com/canonical/hook-service/commit/4831030f4d3be5b9dfc7d8dd9ae50ce69b12c2e2))
* **deps:** update module google.golang.org/grpc to v1.78.0 ([a354b54](https://github.com/canonical/hook-service/commit/a354b541693bc6219fd7758c8f9fca8666d37ff3))
* **deps:** update module google.golang.org/grpc to v1.78.0 ([#130](https://github.com/canonical/hook-service/issues/130)) ([c3ab0c6](https://github.com/canonical/hook-service/commit/c3ab0c65b02b2022f780e28c345baefd73bc89c6))
* properly instantiate ofga client ([935dc2a](https://github.com/canonical/hook-service/commit/935dc2a15b110efdcc0aacf87118aa8826d24ca3))

## [1.0.3](https://github.com/canonical/hook-service/compare/v1.0.2...v1.0.3) (2025-12-16)


### Bug Fixes

* add create-fga-model command ([4af91ba](https://github.com/canonical/hook-service/commit/4af91ba2996c093acda55bdabc96639b9dbf62a8)), closes [#118](https://github.com/canonical/hook-service/issues/118)
* **deps:** update go deps ([d2a2432](https://github.com/canonical/hook-service/commit/d2a243257b901f29d9c61ec4d2fe3cb2f99d77b9))
* **deps:** update go deps ([6d540be](https://github.com/canonical/hook-service/commit/6d540beccccd7c0067e3d8c6ed8813a0159a7245))
* **deps:** update go deps (minor) ([#109](https://github.com/canonical/hook-service/issues/109)) ([c95a96c](https://github.com/canonical/hook-service/commit/c95a96c384cd778498ee78567298baef82470b1d))
* **deps:** update go deps (minor) ([#114](https://github.com/canonical/hook-service/issues/114)) ([7186c79](https://github.com/canonical/hook-service/commit/7186c79f566c5e294efe91317a2b8747149d4589))
* **deps:** update go deps to v1.39.0 ([f1c208c](https://github.com/canonical/hook-service/commit/f1c208cd80d7be11a075541797df7cca701c975c))
* **deps:** update module github.com/exaring/otelpgx to v0.9.4 ([9f8574d](https://github.com/canonical/hook-service/commit/9f8574d1f7f90d8d672d4eeb5b56eef7562ec1c8))
* **deps:** update module github.com/exaring/otelpgx to v0.9.4 ([#110](https://github.com/canonical/hook-service/issues/110)) ([a620881](https://github.com/canonical/hook-service/commit/a62088192e743d2d4796b319a856111e03e91eaf))
* **deps:** update module google.golang.org/protobuf to v1.36.11 ([02fe87d](https://github.com/canonical/hook-service/commit/02fe87d3308915126aabd04ddaf4e4b12cb04e3e))
* **deps:** update module google.golang.org/protobuf to v1.36.11 ([#113](https://github.com/canonical/hook-service/issues/113)) ([651e798](https://github.com/canonical/hook-service/commit/651e7987823226efcf4a1ca4308bfb395b056868))

## [1.0.2](https://github.com/canonical/hook-service/compare/v1.0.1...v1.0.2) (2025-12-08)


### Bug Fixes

* add authorization API ([58dfdea](https://github.com/canonical/hook-service/commit/58dfdeabab30f7150e3b9aa5f6a375152cef7415))
* add authorization API ([344ee39](https://github.com/canonical/hook-service/commit/344ee39f78d054289079529aeb613f9fd847f182))
* add database client ([bc65ac1](https://github.com/canonical/hook-service/commit/bc65ac17387364c0c4b5955552900b2480ed6789))
* add db transaction middleware ([bc2e1f4](https://github.com/canonical/hook-service/commit/bc2e1f40b60056abdbc44978f23d45b869a40e40))
* add groups API ([112e87f](https://github.com/canonical/hook-service/commit/112e87f79b4cf2c9419ede4b381d7e572220b76e))
* add migration actions ([98d73a1](https://github.com/canonical/hook-service/commit/98d73a1b6925245b0e4097a49427a34dd6fa068b))
* add more logs ([dc69bda](https://github.com/canonical/hook-service/commit/dc69bda26b82d2065075573e97feb3144166e6aa))
* add openfga integration ([ee29bae](https://github.com/canonical/hook-service/commit/ee29bae1686b4aa498597a0e698179553a7f1d83))
* add storage implementation ([b51eb1a](https://github.com/canonical/hook-service/commit/b51eb1a4429af30085737dd4fc2f5ad597cde3f2))
* add timeout to transaction context ([2367847](https://github.com/canonical/hook-service/commit/2367847c4defe7f8f9f3385edef78f76036b7023))
* bump go version ([e22ddd4](https://github.com/canonical/hook-service/commit/e22ddd4c90513915c0bb87ce6a8bac440037c0f9))
* **deps:** update go deps ([462232d](https://github.com/canonical/hook-service/commit/462232d71e25c2454444cd253fbc59a0e01b0dcb))
* **deps:** update go deps ([a7a1224](https://github.com/canonical/hook-service/commit/a7a12245000f78321c9562e205152331dc80a7e3))
* **deps:** update go deps ([c7d1433](https://github.com/canonical/hook-service/commit/c7d143358ea908b2bbb1386e057bc4b81bff10f2))
* **deps:** update go deps (minor) ([#72](https://github.com/canonical/hook-service/issues/72)) ([e330545](https://github.com/canonical/hook-service/commit/e330545630e8427cad660d5611127fb7811bea74))
* **deps:** update go deps (patch) ([f8d4e83](https://github.com/canonical/hook-service/commit/f8d4e837b6f18a9de9e6156b5d5a167e5a9d7cd6))
* **deps:** update module github.com/spf13/cobra to v1.10.2 ([bf259df](https://github.com/canonical/hook-service/commit/bf259df998f915947cd32ba148c1551c4f41efd0))
* **deps:** update module github.com/spf13/cobra to v1.10.2 ([#101](https://github.com/canonical/hook-service/issues/101)) ([9aeceac](https://github.com/canonical/hook-service/commit/9aeceacb0eb86abc2e63efc08b9902ff8dfd3973))
* **deps:** update module go.uber.org/zap to v1.27.1 ([d12b53a](https://github.com/canonical/hook-service/commit/d12b53a0104bfa741f20466c6631aa9e7306f145))
* **deps:** update module go.uber.org/zap to v1.27.1 ([#90](https://github.com/canonical/hook-service/issues/90)) ([18957a7](https://github.com/canonical/hook-service/commit/18957a746b5c048ac596f151e92f3cb9ef2e1be6))
* disable path length fallback ([3264c9f](https://github.com/canonical/hook-service/commit/3264c9f8849434d0c4288e313e1476911b865064))
* introduce hook authorizer ([589c240](https://github.com/canonical/hook-service/commit/589c24044d55ef2aa321ba9e04cf4774cdeb0bf0))
* make db connection configurable ([3c4752d](https://github.com/canonical/hook-service/commit/3c4752da477f97364eeffe40a845ba2d5c042db1))
* refactor UpdateGroupsForUser ([ca1f942](https://github.com/canonical/hook-service/commit/ca1f9421827e907fde73f758499270dff53f862e))
* remove pool, add batch check ([76eb9f2](https://github.com/canonical/hook-service/commit/76eb9f20ad0a7c81bc232860d6b85142c9e50548))
* remove statement cache ([9b648b0](https://github.com/canonical/hook-service/commit/9b648b0e7a834aaad422a323170b6becba7a26f2))
* remove unused methods ([70fefcc](https://github.com/canonical/hook-service/commit/70fefccb1a372d88245f29f14beaa3ffcbe4a6e3))
* rename organization to tenant ([c589162](https://github.com/canonical/hook-service/commit/c5891621c898bfed3f7268e6b5b32348686bee3b))
* use grpc server ([4018d24](https://github.com/canonical/hook-service/commit/4018d244f8c220d68472ab2bbc091f3c6cbd72e9))
* use grpc server instead of client ([54de6d0](https://github.com/canonical/hook-service/commit/54de6d09ff5742ceed72ac9cb162f86084afc968))
* use smallint to store role and type in db ([711d12d](https://github.com/canonical/hook-service/commit/711d12d11e153ebe24d8c2dfe6e4739072361589))
* use uuid for group PK ([6e0f4cc](https://github.com/canonical/hook-service/commit/6e0f4cc267ece5995d16e867858ed9b840831b68))
* wire local groups authorization check ([8f51fcf](https://github.com/canonical/hook-service/commit/8f51fcfc021eb19fba05539cc0eace7b79d415ea))
* wire up database and refactor services ([ef2085b](https://github.com/canonical/hook-service/commit/ef2085b3778b07eb78500b13cf406ffb2e20bb08))

## [1.0.1](https://github.com/canonical/hook-service/compare/v1.0.0...v1.0.1) (2025-10-15)


### Bug Fixes

* add security logger ([66b7ae1](https://github.com/canonical/hook-service/commit/66b7ae1fa82a3af16910af09cfcad6c5dc0020eb))
* **deps:** update go deps ([2932c00](https://github.com/canonical/hook-service/commit/2932c0031803ea21d4068d29d159db2a8b0e1251))
* **deps:** update go deps ([b065fb8](https://github.com/canonical/hook-service/commit/b065fb83fafe9d9dda61ac560df0fe2723cdd287))
* **deps:** update go deps (minor) ([fd8b1ef](https://github.com/canonical/hook-service/commit/fd8b1ef315b97f1d0cc81c57d4c92246be44fc25))
* **deps:** update go deps (patch) ([b92ad71](https://github.com/canonical/hook-service/commit/b92ad7115ae8774c55669ac2b0fe5cfb5687d7d6))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.3 ([7d3ffd1](https://github.com/canonical/hook-service/commit/7d3ffd10bfba632e30b85aadb3f96865b8a310d3))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.3 ([e16b28e](https://github.com/canonical/hook-service/commit/e16b28eb5a381290b27c49aec0ab0b7ef3e6c22c))
* **deps:** update module github.com/prometheus/client_golang to v1.23.0 ([3f850a9](https://github.com/canonical/hook-service/commit/3f850a9ce4fcb24e434cb3be4e3e9b146d195366))
* **deps:** update module github.com/prometheus/client_golang to v1.23.0 ([9a088a3](https://github.com/canonical/hook-service/commit/9a088a321228e60817fa3e67c53dd5fc419cf30b))
* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([fe26c60](https://github.com/canonical/hook-service/commit/fe26c60faa37593173eee1881c051b52385d6d47))
* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([e8764fb](https://github.com/canonical/hook-service/commit/e8764fba0c7fe808c8176dd2a7cb19bd51799499))
* **deps:** update module github.com/spf13/cobra to v1.10.1 ([a308396](https://github.com/canonical/hook-service/commit/a308396fba72bc9213e200dfb6ae917f9fd2086b))
* **deps:** update module github.com/spf13/cobra to v1.10.1 ([5a4eff2](https://github.com/canonical/hook-service/commit/5a4eff2283af9144f3283af36407457f8887f030))
* **deps:** update module go.uber.org/mock to v0.6.0 ([53ffd5f](https://github.com/canonical/hook-service/commit/53ffd5f40549baf43178e9cf37db8f18021bf8a6))
* **deps:** update module go.uber.org/mock to v0.6.0 ([9143e65](https://github.com/canonical/hook-service/commit/9143e65518eb388aabf57375a2bab028f25b75f8))
* improve startup logic ([2057c74](https://github.com/canonical/hook-service/commit/2057c74fab7811b7ed017380acd46f2c5d11a8f8))
* inject groups in ID token ([999cac1](https://github.com/canonical/hook-service/commit/999cac174215a750973efac550ceb2907d922baf))

## 1.0.0 (2025-06-30)


### Bug Fixes

* add go project initial files ([0371318](https://github.com/canonical/hook-service/commit/0371318a07d044a181bbed9f24ccf33165ffebcb))
* add hydra hook handler ([84e15d9](https://github.com/canonical/hook-service/commit/84e15d90096a26e6b38a22aa76b3440f1e421bce))
* add salesforce integration ([92e5b59](https://github.com/canonical/hook-service/commit/92e5b5982177ce402dac21fdf00daef40b84f1c9))
* **deps:** update go deps ([51be3f0](https://github.com/canonical/hook-service/commit/51be3f06b313ef75099db342710e9e37d67ec152))
* **deps:** update go deps (minor) ([1ea0cf5](https://github.com/canonical/hook-service/commit/1ea0cf5ba27c15d02cbb2f705e754712616e2ada))
* **deps:** update go deps to v1.37.0 ([36f9947](https://github.com/canonical/hook-service/commit/36f99479990ebe6ef0593bf0b012d6a966c24365))
* **deps:** update go deps to v1.37.0 (minor) ([5d468e0](https://github.com/canonical/hook-service/commit/5d468e07514c9c6093965b6c0ec2158da2f1183b))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.2 [security] ([8be64cf](https://github.com/canonical/hook-service/commit/8be64cf30ae6755046faca9919d33f9b6d174919))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.2 [security] ([50dba81](https://github.com/canonical/hook-service/commit/50dba815e13638ecfa994cd79bd43f06f94947d2))
