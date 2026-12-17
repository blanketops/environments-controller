## [0.7.5] - 2026-12-17

### 🚀 Features

- Align gitrepository domain/observer to build pattern (#342)
- *(events,environment)* Attach legacy recorder for timestamps; rich environment status contract (#353)

### 🐛 Bug Fixes

- *(build)* Emit BuildStarted event on successful dispatch (#346)
- Align domain and controller wiring after #711 merge (#348)
- *(controller)* Align condition names after pkg/apis hardening (#355)
- *(lint)* Gofmt formatting in build.go and package_test.go
- *(lint)* Suppress SA1019 on GetEventRecorderFor in WithLegacy callsites
- *(lint)* Suppress SA1019 on remaining GetEventRecorderFor callsites
- *(test)* Update TestCheckCondition wantMsg for condPackageSucceeded rename

### 📚 Documentation

- Auto-generate code documentation [skip ci] (#351)

### 🚜 Refactor

- *(gitrepository)* Domain owns status write; StatusWriter moves from service to domain (#347)

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.4
- Resolve merge conflicts from origin/main into release/v0.7.5

### 💼 Other

- Merge release/v0.7.5 into main
## [0.7.4] - 2026-12-10

### 🚀 Features

- *(githubevent)* Use local environments module with ingress support

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.3
- *(mage)* Update golangci-lint to v2.15.0 for Go 1.27.4 compatibility
- *(release)* Update changelog for v0.7.4 (#335)

### 💼 Other

- Feat/github-event-ingress into develop
- Merge release/v0.7.4 into main
## [0.7.3] - 2026-12-08

### 🧪 Testing

- *(domain)* Update domain tests to conform to updated conditions and events

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.1
- Switch to ubuntu-latest runners for reliable test execution
- *(release)* Update changelog for v0.7.3 (#330)

### 💼 Other

- *(mod)* Update, and ci self-hosted to
- Merge release/v0.7.3 into main
## [0.7.1] - 2026-12-08

### 📚 Documentation

- Auto-generate code documentation [skip ci] (#325)

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.7.1 (#326)

### 💼 Other

- Merge release/v0.7.1 into main
## [0.7.2] - 2026-12-07

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.0
## [0.7.0] - 2026-12-01

### 🚀 Features

- *(deployment)* Migrate manifests-repo bootstrap to in-process go-git

### 🐛 Bug Fixes

- *(lint)* Fix lint issues, drop generated roles, lint ci update

### 📚 Documentation

- Auto-generate code documentation [skip ci] (#307)

### 🧪 Testing

- Fix CI failures by updating test environments to use 'local' secretStore provider

### ⚙️ Miscellaneous Tasks

- Switch self-hosted runners to GitHub-hosted ubuntu-latest
- Switch ci.yaml (.yaml) self-hosted runner to ubuntu-latest
- Install cosign/ko/crane/syft/buf on hosted runners
- *(debt)* Remove generated, update mod
- *(debt)* Remove generated, update mod
- *(debt)* Mage lint, fmt, ci fail
- *(release)* Update changelog for v0.7.0 (#312)

### ◀️ Revert

- Restore self-hosted runners (billing blocks hosted runners)

### 💼 Other

- Upgrade environments module to HEAD (4401331) for local secretStore provider support
- Merge release/v0.7.0 into main
## [0.6.9] - 2026-11-25

### 🚀 Features

- Implement Environment CmdDelete teardown for secret store resources

### 🐛 Bug Fixes

- *(gitrepository)* Requeue after adding finalizer
- *(gitrepository)* Tear down provider resources on delete
- *(teardown)* Environment top-down cascade + wire GitHubEvent/GitRepository teardowns
- *(deployment)* Bootstrap manifests repo on dev branch, never main

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.8
- *(release)* Update changelog for v0.6.9 (#304)
- Sync develop with main after release/v0.6.9

### 💼 Other

- Merge release/v0.6.9 into main
## [0.6.8] - 2026-11-17

### 🚀 Features

- *(serviceunit)* Run the image a Build pushes, from push to rollout
- *(serviceunit)* Run the image a Build pushes, from push to rollout
- *(serviceunit)* Run the image a Build pushes, from push to rollout
- *(rbac)* Generate one ClusterRole per controller

### 🐛 Bug Fixes

- *(packages)* Wait for the kapp App before removing a Package's prerequisites
- *(packages)* Wait for the kapp App before removing a Package's prerequisites
- *(deps)* Adapt to environments v0.9.1
- *(ci)* Scope finalize's App token to environments-controller

### 📚 Documentation

- Align githubevent-observer with build-observer's documentation standard
- Standardize open-pr.yml header comments
- Standardize open-pr.yml header comments
- Update create-github-app-token to use client-id
- Auto-generate code documentation [skip ci] (#235)

### 🧪 Testing

- *(deployment)* Share the unit type key across the package's tests
- *(deployment)* Fix service-unit image field key in fixture
- *(deployment)* Fix service-unit image field key in fixture

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.7
- *(ci)* Bump actions/checkout from 4 to 7
- *(ci)* Bump actions/setup-go from 5 to 7
- *(ci)* Bump actions/attest-build-provenance from 2 to 4
- *(ci)* Bump github/codeql-action from 3 to 4
- Run bots from the baked toolchain, not internet downloads
- *(release)* Fix token inputs and run releaser from the baked binary
- Open a tracking issue per test file and post results (test-helper)
- Sync the manager RBAC role into environments-install through the admin bot
- *(ko)* Drop stray emoji from OCI revision annotation; remove unused app-token step
- *(ko)* Drop CRD/ORAS publish, bump attest-build-provenance v2->v4
- *(release)* Update changelog for v0.6.8 (#294)

### 💼 Other

- *(deps)* Bump environments-bots releaser to v0.0.7
- *(deps)* Bump environments-bots releaser to v0.0.7
- *(deps)* Bump environments-bots releaser to v0.0.7
- *(deps)* Bump developer binary to v0.1.0
- Merge release/v0.6.8 into main
## [0.6.7] - 2026-11-08

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.6
- *(release)* Update changelog for v0.6.7 (#226)

### 💼 Other

- Merge release/v0.6.7 into main
## [0.6.6] - 2026-11-08

### 📚 Documentation

- Standardize workflow header comments
- Auto-generate code documentation [skip ci] (#222)

### 🧪 Testing

- Dogfood the developer bot's open and resolve

### ⚙️ Miscellaneous Tasks

- *(finalize)* Continue when the release pull request is already merged
- Run the releaser in the release workflows
- *(ci)* Bump blanketops/environments-bots from 0.0.2 to 0.0.3
- *(ci)* Update actions
- *(ci)* Update actions
- Sync develop with main after release/v0.6.5
- Sync develop with main
- *(developer)* Run the developer bot at v0.0.8
- *(developer)* Sanitize resolve-issue input
- *(ci)* Update actions
- *(release)* Update changelog for v0.6.6 (#223)

### 💼 Other

- Update go.sum dependencies
- Merge release/v0.6.6 into main
## [0.6.5] - 2026-10-21

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.4
- *(release)* Update changelog for v0.6.5 (#194)

### 💼 Other

- Merge release/v0.6.5 into main
## [0.6.4] - 2026-10-21

### 🐛 Bug Fixes

- Use the verbatim Apache-2.0 license text

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.3
- *(ci)* Bump ko-build/setup-ko from 0.7 to 0.10
- Do not fail a job when the artifact upload is refused
- Drop the private-module setup
- *(security)* Keep Trivy's vulnerability DB on the runners' cache volume
- Lint with the runner image's golangci-lint and the volume cache
- Use the runner image's baked tools instead of per-job installs
- Sync develop with main
- *(lint)* Keep explicit embedded-struct literals on Go 1.27
- *(dependabot)* Open dependency PRs against main
- Sync develop with main
- Land bot writes to main through pull requests
- Sync develop with main
- *(release)* Update changelog for v0.6.4 (#190)

### 💼 Other

- Merge release/v0.6.4 into main
## [0.6.3] - 2026-10-20

### 🚀 Features

- *(serviceunit)* Run the image a Build pushes, from push to rollout

### 🐛 Bug Fixes

- Make ServiceUnit and Deployment reconcile at all
- *(deployment)* Keep the outcome the deployment service wrote, and say when it failed
- *(deployment)* Tear the workload down when a Deployment is deleted
- *(build)* Remove the Shipwright Build and BuildRuns when a Build is deleted
- *(environment)* Write an Environment's status when it has a ServiceUnit
- *(build)* Finish mediating a Build's secrets before it is dispatched
- *(packages)* Wait for the kapp App before removing a Package's prerequisites

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.6.2
- Sync develop with main after release/v0.6.2
- *(ko)* Sign the image index, not one platform's manifest
- Stop setup-go uploading the Go cache after every job
- *(release)* Make the workflows' commits verified
- *(release)* Update changelog for v0.6.3

### 💼 Other

- Merge release/v0.6.3 into main
## [0.6.2] - 2026-10-09

### 🚀 Features

- *(buildrun)* Record the pushed image and its digest on the Build
- *(packages)* Gate Package deletion on a finalizer and tear it down
- *(packages)* Observe the kapp App and report its outcome on the Package
- *(packages)* Provision the package repository credentials as an SSH secret
- *(packages)* Provision the service account the kapp App deploys as
- *(packages)* Bind the Package service account to the deployer ClusterRole

### 🐛 Bug Fixes

- *(githubevent)* Grant the RBAC the GitHubEvent provider needs
- *(githubevent)* Find the Environment across namespaces
- *(build)* Stop the Build reconciler overwriting status it did not write
- *(build)* Do not crash the build-observer on a Build without a policy
- *(buildrun)* Keep only the latest run's outcome on the Build
- *(packages)* Requeue after adding the finalizer without the deprecated field

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### 🧪 Testing

- *(build)* Cover a new push payload re-triggering the Build
- *(build)* Build trigger policies through one helper
- *(packages)* Use new(true) for the owner reference flag

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.1
- *(ci)* Bump imjasonh/setup-crane from 0.4 to 0.7
- *(ci)* Bump actions/setup-go from 5 to 7
- *(ci)* Bump golangci/golangci-lint-action from 7 to 9
- *(ci)* Bump docker/login-action from 3 to 4
- *(ci)* Bump oras-project/setup-oras from 1 to 2
- Run workflows on zenith self-hosted runners

### 💼 Other

- Merge release/v0.6.2 into main
## [0.6.1] - 2026-08-22

### 🐛 Bug Fixes

- Close the release.yml changelog race too

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.0
- *(release)* Update changelog for v0.6.0
- Sync develop with main after release/v0.6.0

### 💼 Other

- Merge release/v0.6.1 into main
## [0.6.0] - 2026-08-22

### 🚀 Features

- Wire Domain CR through the CQRS engine

### 🐛 Bug Fixes

- Regenerate docs synchronously in Finalize Release

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.0
- *(release)* Update changelog for v0.5.0
- Sync develop with main after v0.5.0 changelog update
- Bump environments to v0.8.1

### 💼 Other

- Merge release/v0.6.0 into main
## [0.5.0] - 2026-08-22

### 🚀 Features

- Wire Route CR through the CQRS engine

### 🐛 Bug Fixes

- Call DeploymentService.Teardown on Deployment CmdDelete
- Goconst lint failure -- extract su-sample to a constant

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Fill in missing GoDoc comments, regenerate docs/code
- Fix code-docs gaps and strip banner-style comment dividers

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.3
- Sync develop with main after release/v0.4.3
- Bump environments to v0.7.9
- Bump environments to v0.8.0

### 💼 Other

- Merge release/v0.5.0 into main
## [0.4.3] - 2026-08-20

### 🐛 Bug Fixes

- *(lint)* Replace deprecated Result.Requeue with RequeueAfter
- *(templates)* Move issue templates to the path GitHub actually reads
- *(templates)* Remove Contract Change issue type -- doesn't belong here
- *(lint)* Replace deprecated Result.Requeue with RequeueAfter (deployment.go)

### 📚 Documentation

- Refresh generated code docs via gomarkdoc

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.2
- Drop unnecessary App-token auth from read-only build/scan jobs
- *(ci)* Bump actions/upload-artifact from 4 to 7
- *(ci)* Bump softprops/action-gh-release from 2 to 3
- *(ci)* Bump actions/create-github-app-token from 2 to 3
- *(ci)* Bump actions/checkout from 4 to 7
- *(ci)* Bump sigstore/cosign-installer from 3.7.0 to 4.1.2
- Bring lint fix + template fixes into main
- Bring deployment.go lint fix into main

### 💼 Other

- Merge release/v0.4.3 into main
## [0.4.2] - 2026-08-20

### 🚀 Features

- *(networks)* Register Route and Domain reconcilers

### 🐛 Bug Fixes

- Gofmt import ordering, rewrite README negatives as positives

### 📚 Documentation

- Fix stale "migrating to" phrasing in README
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.1
- Sync develop with main after release/v0.4.1
- Add dependabot.yml (gomod, github-actions)
- Bring dependabot.yml into main (Dependabot reads config from default branch)
- Bring gofmt fix + README rewrite into main
## [0.4.1] - 2026-08-19

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.4.0
- *(release)* Update changelog for v0.4.0
- Add code docs generation and richer coverage reporting
- Sync develop with main (code docs + coverage workflows)
- Sync develop with main (dependency bump)

### 💼 Other

- Merge release/v0.4.1 into main
## [0.4.0] - 2026-07-19

### 🐛 Bug Fixes

- Update imports for environments v0.7.5's package reorg

### 🧪 Testing

- Add domain layer coverage, fix .gitignore and two nil-pointer bugs found along the way
- Add mediator and cache layer coverage

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.3.9
- Migrate all workflows off the retired GH_PAT secret, consolidate security scans
- *(release)* Update changelog for v0.3.9
- Migrate all workflows off the retired GH_PAT secret, consolidate security scans
- Sync develop with main before cutting release v0.4.0

### 💼 Other

- Fix golangci-lint findings surfaced now that CI auth actually works
- Fix golangci-lint findings surfaced now that CI auth actually works
- Merge release/v0.4.0 into main
## [0.3.9] - 2026-07-16

### 🐛 Bug Fixes

- Register readyz health check

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.3.8
- Sync develop with main after release/v0.3.8
## [0.3.8] - 2026-07-15

### ⚙️ Miscellaneous Tasks

- Reconcile develop with squashed main history
