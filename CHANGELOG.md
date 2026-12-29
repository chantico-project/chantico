## 0.32.0 (2026-12-18)

#### Feature

* DataCenterResource Overhead Calculation (#285) (f3ba3f45)

#### Chores

* **deps:** bump the codeql-action group across 1 directory with 2 updates (#347) (a676c9ad)
* **deps:** bump github.com/gohugoio/hugo in /tools (#343) (468c01a4)
* **deps:** bump sigs.k8s.io/controller-runtime/tools/setup-envtest (#353) (ec2bd02f)
* **deps:** bump github.com/golangci/golangci-lint/v2 in /tools (#354) (05b3eb12)
* **docs:** Track Relearn and kroki as git submodules, fix deprecations (#352) (c3421ca6)
* **deps:** bump go.abhg.dev/doc2go from 0.11.0 to 0.12.2 in /tools (#344) (156f280a)
* **deps:** bump sigs.k8s.io/kind from 0.31.0 to 0.33.0 in /tools (#350) (402eb884)
* **deps:** bump sigs.k8s.io/controller-tools in /tools (#349) (b8acc305)
* **deps:** bump the k8s group across 1 directory with 3 updates (#348) (5cc200b3)
* **deps:** bump https://github.com/golangci/golangci-lint (#342) (42685e36)
* **ci:** Run docker image build, skip docs, group dependabot PRs (#346) (d863bbd1)

## 0.31.0 (2026-12-15)

#### Feature

* Add Prometheus health monitoring via Alertmanager webhooks (#301) (c6833c31)

#### Chores

* Add DCO sign-off as a repo-wide pre-commit hook (#334) (682bc990)
* **deps:** bump go.opentelemetry.io/otel/sdk in /tools (#335) (6fc068c0)
* align PR image and chart versions (#322) (cec5dec9)
* **deps:** bump github.com/gosnmp/gosnmp from 1.43.2 to 1.47.0 (#326) (a012285f)
* **deps:** bump k8s.io/client-go from 0.37.2 to 0.37.3 (#327) (46bb6090)
* **deps:** bump sigs.k8s.io/kustomize/kustomize/v5 in /tools (#329) (5f6acecb)
* **deps:** bump golang from 1.27.3 to 1.27.4 (#328) (abe8b28b)
* **deps:** bump github.com/prometheus/common from 0.72.0 to 0.74.0 (#325) (db0db51c)
* **deps:** bump github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring (#324) (36e77fa6)
* **deps:** bump actions/setup-go from 6.5.0 to 7.1.0 (#331) (f4135591)
* **deps:** bump actions/checkout from 6.1.0 to 7.0.1 (#330) (4169ee9b)
* **ci:** Add custom CodeQL workflow to cover all coverable Go modules (#317) (2252f54f)

## 0.30.0 (2026-12-09)

#### Feature

* Helm refactor, move of pv to dev, Gateway/ingress routes and Prometheus PVC (#303) (f6cf9b80)

#### Chores

* **deps:** bump docker/bake-action from 6.10.0 to 7.5.0 (#309) (df838eb9)
* **deps:** bump golang from 1.26.4 to 1.27.3 (#308) (b711ed7b)
* **deps:** bump github.com/prometheus/client_golang (#314) (4a1b96b1)
* **deps:** bump k8s.io/api from 0.37.0 to 0.37.3 (#316) (96647214)
* **deps:** bump actions/setup-go from 6.5.0 to 7.1.0 (#315) (b7937c81)
* **deps:** bump https://github.com/golangci/golangci-lint (#313) (e467d34b)
* **deps:** bump sigs.k8s.io/controller-runtime from 0.25.0 to 0.25.3 (#310) (bc4a25e4)
* **deps:** bump go.uber.org/zap from 1.27.1 to 1.28.0 (#312) (ca845b66)
* **deps:** bump actions/checkout from 6.1.0 to 7.0.1 (#311) (f9d9aa89)
* **deps:** bump go.yaml.in/yaml/v2 from 2.4.4 to 2.4.5 (#307) (7e78dd1d)
* **deps:** bump goreleaser/goreleaser-action from 7.2.1 to 7.3.0 (#306) (caf4eb2d)

## 0.29.1 (2026-12-03)

#### Bug Fixes

* Hardening of GitHub CI actions, code owners, dependency pinning (#298) (70ee7a37)

#### Documentation

* Update Alumet Install Docs (#304) (30c8eadd)

#### Chores

* Fix hanging webapp test for port already in use (#305) (905e029e)

## 0.29.0 (2026-12-02)

#### Feature

* Add Metrics path to PhysicalMeasurementSpec and apply some Sigrid recommendations (#292) (87ce11d3)

#### Chores

* **docs:** Reorganise the how-to documentation with weights (#299) (ec8d8168)

## 0.28.0 (2026-11-20)

#### Feature

* Add more data center resource types (#293) (f8fb1d8d)

#### Chores

* **docs:** Add documentation of Alumet Deployment (#286) (f98a89c6)
* **docs:** Merge duplicate v0.27.0 changelog entry and add feature (925b0275)

## 0.27.0 (2026-11-20)

#### Feature

* Improve webapp visualizer to show more nodes and update automatically (#278) 
* Pod affinity, seperate VictoriaMetrics pvc, MIB to SNMP config in ConfigMaps (#283) (195c2964)

## 0.26.0 (2026-11-17)

#### Feature

* Use Prometheus Operator (#279) (0f0a954d)

## 0.25.0 (2026-11-13)

#### Feature

* Drop unused PhysicalMeasurements field from DataCenterResource (#284) (ec96b625)

#### Chores

* **docs:** Support generation of diagrams in documentation (#269) (0173d76a)

## 0.24.0 (2026-11-05)

#### Feature

* Create a stress test to find the limit of custom resources deployed (#268) (6b64b838)

## 0.23.1 (2026-11-04)

#### Bug Fixes

* **deploy:** Merge resource rules (#277) (ba6fe416)
* **deploy:** Watch release namespace as default and add missing permission (#277) (1a7010ec)

## 0.23.0 (2026-11-03)

#### Feature

* Replace resourceIds with additionalLabels on PhysicalMeasurement (#272) (51deb68b)

## 0.22.0 (2026-11-02)

#### Feature

* Delete measurementdevice from different namespace, configure watch namespace (#232) (36d2adb7)

#### Chores

* **ci:** Upload coverage report to GitHub code coverage action bot (#204) (5dee2a8e)

## 0.21.0 (2026-10-30)

#### Feature

* Drop serviceId from data center resource, favor additionalLabel instead (#265) (202c3631)

## 0.20.0 (2026-10-27)

#### Feature

* Refactor template params use secret config map selector (#258) (4a2d04dc)

## 0.19.0 (2026-10-26)

#### Feature

* Physical measurement type prometheus exporter (#240) (68e08403)

## 0.18.2 (2026-10-16)

#### Bug Fixes

* Deployment for dcr graph visualisation webapp (#254) (385a2354)

## 0.18.1 (2026-10-15)

#### Bug Fixes

* Remove patch helper, use external patch package for referenced DCR (#262) (fd56a8cb)

## 0.18.0 (2026-10-09)

#### Feature

* Move SNMP auth from measurementdevices into secrets and configmaps (#256) (0b91b13d)

## 0.17.2 (2026-10-05)

#### Bug Fixes

* nil pointer panic in ConfigMap watch (75fff728)

## 0.17.1 (2026-10-05)

#### Bug Fixes

* Updated CI to tag PR images and charts with commit SHA (#249) (17f8a6be)

## 0.17.0 (2026-10-05)

#### Feature

* New logo of Chantico and its favicon. (#247) (5ac6ed58)

#### Chores

* **ci:** Cache Hugo modules and download before serving documentation, token permission (#239) (389ff68a)
* Add datacenter resource field validate (#207) (c436d933)

## 0.16.1 (2026-10-02)

#### Bug Fixes

* Redesign of physical measurement controller (#221) (3132deb5)

#### Chores

* **dev-tooling:** Add bounded simulations to the development mocks (#235) (38facedb)
* **deps:** bump go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc (#236) (3b543dc3)

## 0.16.0 (2026-09-25)

#### Feature

* PromQL Templates for datacenterresource coefficient and energyMetric (#219) (037a0701)

## 0.15.1 (2026-09-25)

#### Bug Fixes

* remove windows support (#229) (4c58499d)

## 0.15.0 (2026-09-24)

#### Feature

* align datacenterresource metric names with prometheus convention (#220) (4cc7beeb)

#### Chores

* **deps:** bump google.golang.org/grpc from 1.82.1 to 1.83.2 (#225) (8432d131)
* Address Sigrid finding about host request and do not block pipeline (#222) (1d30c09f)

## 0.14.0 (2026-09-22)

#### Feature

* Add filestore interface and filesystem implementation (#193) (2c0f359d)

## 0.13.0 (2026-09-16)

#### Feature

* refactor state machine of data center resource (#206) (2d6294da)

#### Chores

* **docs:** Keep image/API build out of time limit of serving in CI (#216) (20942d76)
* **ci:** Split sigrid into open-source health (allowed to fail) and others (not allowed) (#214) (a93b3712)
* Update sigrid configuration for components, security scan and open source health (#199) (661d3072)
* **docs:** Technical documentation on measurement device and physical measurement (#197) (677a9a70)
* Update sigrid configuration to track components from internal directory again (#194) (d6fe9f3a)

## 0.12.0 (2026-07-31)

#### Feature

* Allow deployment in different namespace (#192) (ba7f9963)

#### Documentation

* Add explanation about DCO. (#180) (94199026)

#### Chores

* **docs:** Update documentation for milestone 2 (#184) (24e62522)
* **deps:** bump github.com/google/cel-go from 0.28.0 to 0.29.0 (#186) (340dc96c)
* **deps:** bump google.golang.org/grpc from 1.80.0 to 1.82.1 (#185) (0b0fe64f)
* **docs:** select which mib to provide to snmp generator (#170) (aa9619bb)

## 0.11.0 (2026-07-23)

#### Feature

* Track prometheus scraping interval and add panel on timeliness (#177) (42a40548)

## 0.10.0 (2026-07-20)

#### Feature

* Add sigrid.yaml config file. (#179) (ab0e340d)

## 0.9.0 (2026-07-14)

#### Feature

* Front-end with metrics (#161) (96c5da72)

## 0.8.0 (2026-07-14)

#### Feature

* Sigrid publish and pull-request CI (#174) (a389845b)

## 0.7.0 (2026-07-14)

#### Feature

* Perform relabeling to track which service a resource belongs to (#166) (237a6d29)

#### Chores

* **deps:** bump golang.org/x/net from 0.53.0 to 0.55.0 (#172) (01ad34c9)
* Disable docker build for dependabot due to missing tokens (50759d71)

## 0.6.5 (2026-07-07)

#### Bug Fixes

* Correct clean ref variable for docs release (#171) (f036a471)

## 0.6.4 (2026-07-07)

#### Bug Fixes

* Upgrade minimum go version to 1.25.11 and default to 1.26 (#169) (895fa43c)
* update docs pipeline (#164) (e49f1098)

#### Chores

* **ci:** Include sanitized ref name in docs workflow artifacts (c6a33a50)

## 0.6.3 (2026-06-26)

#### Bug Fixes

* **ci:** Update documentation website upon release via reusable workflow (#152) (940f1d67)

## 0.6.2 (2026-06-19)

#### Bug Fixes

* Release new Chart (#159) (9e467c33)

## 0.6.1 (2026-06-18)

#### Bug Fixes

* Development lifecycle: improve stability (#147) (d0b2509f)

## 0.6.0 (2026-06-18)

#### Feature

* Time series aggregation with VictoriaMetrics (#106) (271040cc)

## 0.5.21 (2026-06-16)

#### Bug Fixes

* Prometheus reloading fails after configuring a DataCenterResource (#149) (fea1417d)

#### Chores

* New dev targets in Makefile (#137) (1a274f49)

## 0.5.20 (2026-06-05)

#### Bug Fixes

* Rewrite of MeasurementDevice state machine to idempotent step-wise functionality (#107) (45a5f90b)

#### Chores

* **ci:** Trigger main branch (latest tag) build with empty PR number (0eeac2de)

## 0.5.19 (2026-05-29)

#### Bug Fixes

* Extract reusable Docker workflow to run on release tag (#133) (d02bd1ed)

## 0.5.18 (2026-05-29)

#### Bug Fixes

* Resolve "Early validation of environment variables" (#108) (45963125)

## 0.5.17 (2026-05-22)

#### Bug Fixes

* **ci:** Correct reusable workflow inputs (8878d5a7)

## 0.5.16 (2026-05-22)

#### Bug Fixes

* **ci:** Add step ID to actually pass through version output (9e3a7eb7)

## 0.5.15 (2026-05-22)

#### Bug Fixes

* **ci:** Specify output of release job (ac674bd6)

## 0.5.14 (2026-05-22)

#### Bug Fixes

* **ci:** Use workflow call instead of tag push for consistent release (24bc7242)

## 0.5.13 (2026-05-22)

#### Bug Fixes

* **ci:** Ensure atomicity and make new release with workflow token (74a9cf35)

## 0.5.12 (2026-05-22)

#### Bug Fixes

* Rename domains in CRDs, API versions/groups, and finalizers (#129) (af454f7b)

## 0.5.11 (2026-05-22)

#### Bug Fixes

* Create release for latest commit and only run on source repository (#131) (692c7612)

#### Chores

* Add cleanup policy and push PR images to separate registry name (#119) (2176c2dc)
* **ci:** Only run docker CI step from PR inside Chantico repo. (#128) (5213a2c7)
* **docs:** Changed license for documentation to CC-BY 4.0. (#127) (e0e4314c)

## 0.5.10 (2026-05-18)

#### Bug Fixes

* Ensure CRDs and full image registries are included in Helm package (#123) (7f64dc29)


## 0.5.9 (2026-05-12)

#### Bug Fixes

* change GitLab image references to GitHub counterparts. (#117) (0de94c5f)

#### Chores

* Introduce Github templates (#112) (8c239660)


## 0.5.8 (2026-05-08)

#### Bug Fixes

* **ci:** Replace GitHub token for release and push with service account (ed9e22d1)


## 0.5.6 (2026-04-17)

#### Bug Fixes

* Rename finalizer of datacenter resource (3336af53)

#### Chores

* Rename GitHub organization to chantico-project (fabcd75d)
* **docs:** Update installation links and more future milestone content (dc8de4c9)


## 0.5.5 (2026-04-14)

#### Bug Fixes

* Publish release changelog to GitHub via semantic-release (1afed199)
* Make crds before packaging helm. (a2ce90c2)


## 0.5.4 (2026-04-14)

#### Bug Fixes

* move organisation labels from builder image to final image (b64e6823)


## 0.5.3 (2026-04-14)

#### Bug Fixes

* Dockerfile organisation labels and removal of image pull regcred (8ac1dacb)


## 0.5.2 (2026-04-13)

#### Bug Fixes

* Explicit helm versioning and correct registry paths. (764faabe)


## 0.5.1 (2026-04-13)

#### Bug Fixes

* Typo's and documentation updates (1d352f83)

#### Chores

* Write roadmap in documentation with use-cases and limitations (0eaefd17)


## 0.5.0 (2026-03-31)

#### Feature

* Build chantico recording rules logic into datacenterresource (45eb6acb)

#### Bug Fixes

* Context needed in action function of datacenterresource (9a4bcc3e)


## 0.4.5 (2026-03-31)

#### Bug Fixes

* unchange snmp root access. (5025721b)
* update rbac. (261709d0)
* add warning in docs. (7cc4898b)

#### Documentation

* add additional text in installment guide. (84cd8908)
* add getting started section install page. (41f142ed)

#### Chores

* remove dev pvc. (2d8ff776)
* packages upgrade. (e4619073)
* change filebrowser database path. (215263d3)
* remove hardcoded namespace naming. (c2b4832b)
* remove (part of) unused kustomize code. (ec73189e)
* add permissions for chantico in cluster. (56677396)

#### CI

* Goreleaser build separation, fix Chart.yaml path, inject Docker Hub token (44b6f7ed)


## 0.4.4 (2026-03-30)

#### Bug Fixes

* adds Chantico gopher back to README.md (ec5b8a34)

#### Documentation

* Correct relative content directory (d732d12b)

#### Chores

* **cleanup:** Initial restructure of hugo and docs (9eac3f58)
* update packages. (8951ff83)


## 0.4.3 (2026-03-20)

#### Bug Fixes

* **ci:** Avoid redundant changelog entry and publish changelog to GitHub (0e6c069c)

#### Chores

* **release:** bump version to v0.4.2 [skip ci] (d4c50a47)


## 0.4.2 (2026-03-20)

#### Bug Fixes

* **release:** Correct GitLab URLs (aa17dcb7)

## 0.4.1 (2026-03-20)

#### Bug Fixes

* **ci:** Correct syntax for file existence check in release job (4f2d2345)
* **ci:** Use goreleaser image for release job (f53e34ed)
* **ci:** Improvements for release, with changelog and version bumps (ad49cf6b)

#### Documentation

* Update links, menus, and add more sections and add link checker to CI (ca0829e0)
* Link architecture figure from use cases (9a0b86b1)

#### Chores

* update docs (3b12f9b8)


## 0.4.0 (2026-03-13)

#### Feature

* replace Prometheus config merging with service discovery (67ce0300)

#### Chores

* Clean up old Postgres-specific code for storing measurements (76264d03)


## 0.3.0 (2026-03-05)

#### Feature

* seperate method and write unit test. (7c067f56)
* implement polling of Prometheus to regulary check endpoints. (8a914bdd)


## 0.2.3 (2026-03-05)

#### Bug Fixes

* Correct links in API reference (a2272083)

#### Documentation

* Improve license/URLs (67b54845)

#### Chores

* Upgrade minimum Go version to 1.24.13 and default to 1.25.8 (a8c23b5a)
* Fix formatting of webapp files (6e3dae28)

#### CI

* Fix link style variable (c2a4ffca)
* Run test on tag job (5d6b5a2e)


## 0.2.2 (2026-02-26)

#### Bug Fixes

* Resolve merge conflicts. (9acfa575)
* show error instead of status message for Prometheus reloading. (523ae569)
* resolve giving r/w permissions per folder. (63d40288)


## 0.2.1 (2026-02-26)

#### Bug Fixes

* Do not validate convergent parents in data center resource graph (fecfb9a9)

#### Documentation

* Add namespace to kubectl command (3bcb8717)

#### Tests

* Add unit test for self-reference in data center resource (4b655290)

#### Chores

* Update variable name of data center resource (bcf3c2d9)

#### CI

* Token from variables instead (9994f589)
* Commit change to helm chart before goreleaser (3a12aa88)


## 0.2.0 (2026-02-26)

#### Feature

* improve k8s installation docs (fb4f7afe)
* wait in migration job and update goose image for better encryption (7dcabb02)
* Correct postgres service selector and goose migration path within pod (d9aa9a30)
* Add image pull secret and docs on setting up token in GitLab (331b2378)
* correct job namespace (4b975958)
* correct syntax and add hook annotation (8d0f04b8)
* job to perform goose migration and wait for postgres to be up in initcontainer (bebf961c)
* cache layers during build, build some images only on main branch (1d018fac)

#### Bug Fixes

* **docs:** Correct indentation of the code blocks in local setup doc (2a92fea8)
* re-introduce SetupWithManager (ef7da1f2)

#### Documentation

* Update README.md chantico description (9edfe8f4)
* Update README.md with contributing/code/docs, add LICENSE file (8c8abf9b)
* Add autogeneration of how-to list (113b82c3)

#### Chores

* Remove old persistent claim volume on teardown (bc5259db)

#### CI

* Handle semantic-release exit code gracefully (861cfa75)
* No CI for manual release test job (8cf3ad0c)
* Provide branch name for manual release test job (d1283bc1)
* Allow running manual test without deps (8eca9b55)
* Make manual job for build release test more like release (69cf1e54)
* Make separate line for GitLab and improve config (1cad91e8)
* Change image for build test (df0f6ac5)
* Test build on non-main branches (7cb172fd)
* Initial configuration of release pipeline (f74fc2ef)
* Remove missing dependency (135e6d4d)
* Set up release pipeline (a1057ca8)
* Provide scanner job ID for artifact URL in deploy (955c0d24)
* Deploy scan even if job fails (1c2e8cda)
* Adjust stage dependencies, allow scan failure for deployment (9a737224)
* Make lint steps a warning and indicate all outputs/files involved (b90223c0)
* Move fmt/vet recipes to run only in dedicated stage (3eb8a9a1)
* Add preview build of documentation for merge request (5d4389b8)
* build chantico aggregator as well (1ccbd7ac)
* add build/publish stage for main chantico image (b98de476)
* update command information (59fc9624)
* add chantico-goose build (3033941d)

#### design

* change os.Setenv to t.Setenv (6c866854)
* remove outdated test folder based on the operator-sdk (85f03fa0)
* document the testing approach (8ac7db10)
* run all tests in CI and track total coverage (0a8e9088)
* add create SNMP generator (546cae37)
* fix yaml indentation (18d6725e)
* rewrite TestGetState (a90c9a65)
* remove end-to-end testing (34d4488c)
* start testing the interaction with the snmp exporter (8a7e9f5a)
* delegate volume creation to its own package (62de24fc)
* add used docker images to its own package (77fc2341)
* implement requeue with delay (55869db3)
* improve test (13409d55)
* add test report and adjust coverage pattern (b5805b0d)
* Add CI test stage for measurementdevice tests (4e764d50)
* remove duplicate test (fb8f74a0)
* Format tests with subtests and failure messages (b0c171ab)
* add nil case for measurementDevice (cbd35af7)
* clean up old structure (9a4afe89)
* add test to check the ActionMap (18b32d2b)
* regroup actions and state of measurementdevice (c74e915f)
* move actions to a separate module (fa96f284)
* initial concept of action tests (a4a2480b)

#### readme

* Mention local registry (8a3cde65)

#### docker

* Increase Go version to 1.23 for `go mod download` (45b6f7ea)

#### bug

* fix race condition on redeployment (and more) (fa4e6b59)


## 0.1.0 (2025-07-11)

### Bug Fixes

* change master to main (bd28ff0)
* json format in .releaserc.json (1c54aed)

### Features

* add ci (0146922)
