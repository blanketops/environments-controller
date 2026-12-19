# Contributing to BlanketOps Environments Controller

> **The project is not accepting contributions yet.**
>
> BlanketOps Environments is in early development and is not yet set up to
> receive external contributions, including pull requests. Pull requests
> from outside the maintainer team will be closed without review for now.
>
> Bug reports and feedback opened as issues are still welcome, and this
> document stays in place as the reference for how contributions will work
> once the project opens up.

## Where things live

BlanketOps Environments spans several repositories. This one holds the
**controller** — a thin Kubernetes operator that watches Custom Resources
and calls into the engine module
([`blanketops/environments`](https://github.com/blanketops/environments))
for all domain logic. CRD types come from
[`blanketops/environments-api`](https://github.com/blanketops/environments-api).
Open issues and pull requests in the repository whose code you want to
change; if you are not sure which one, open an issue here.

## Reporting a bug or asking for a feature

Open an issue using one of the templates. For a bug, include the exact
error output, what you expected, and the smallest set of commands or
Custom Resources that reproduces it.

Do **not** report security vulnerabilities in a public issue. Follow
[SECURITY.md](SECURITY.md) instead.

## Development setup

You need:

- Go — the version in [`go.mod`](go.mod)
- [mage](https://magefile.org) — the build tool for this repository
  (there is no Makefile)

```bash
git clone https://github.com/blanketops/environments-controller.git
cd environments-controller
mage build   # build bin/manager
mage test    # unit tests (envtest: real Kubernetes API + etcd)
```

[AGENTS.md](AGENTS.md) documents the architecture rules for this
repository: business logic belongs in the engine module, CRD types come
from environments-api, and `config/rbac/role.yaml` is generated with
`mage manifests` — never edited by hand.

## Making a change

1. Create a branch from **`develop`**. `main` only receives releases.
2. Make your change, with tests.
3. Run the checks:

   ```bash
   mage lintfix
   mage test
   ```

   After editing RBAC markers in `internal/controller/*/*.go`, also run
   `mage manifests` and commit the regenerated `config/rbac/role.yaml`.
4. Commit using [Conventional Commits](https://www.conventionalcommits.org/)
   (`feat:`, `fix:`, `docs:`, `chore:` …, with a scope where it helps, e.g.
   `fix(deployment): …`). The changelog is generated from these messages.
5. Open a pull request against `develop` and fill in the template.

## Repository rules

- Branch rulesets require **verified commit signatures** on every branch
  and tag, and pull requests on `main` and `develop`.
- Never edit the auto-generated files (`config/rbac/role.yaml`,
  `PROJECT`) — see [AGENTS.md](AGENTS.md).
- Do not add business logic to this repository; it belongs in the engine
  module.
- Do not add CRD type definitions here; they live in
  [environments-api](https://github.com/blanketops/environments-api).

## License

By contributing, you agree that your contributions are licensed under the
[Apache License 2.0](LICENSE).
