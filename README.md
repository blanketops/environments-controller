# BlanketOps Environments Controller

Kubernetes controller for BlanketOps Environments.

- This project wires Kubernetes CRDs to the `blanketops/environments` engine.
- The controller is intentionally thin — all business logic lives in the engine module.


- Domain logic
- Resolution layer
- Mediators
- Infra adapters
- Secrets management
- Contracts

🎛 Controller

- Kubernetes reconcilers
- Watches CRDs
- Calls engine mediators
- Updates status

The controller orchestrates reconciliation; business rules live in the engine module.

## Supported Resources

The controller reconciles:

- Build.
- Deployment.
- Environment.
- Package.
- ServiceUnit.
- GitRepository.
- GitHubEvent.
- Route.
- Domain.

## Design Principles

- Thin controller.
- Engine-driven architecture.
- Explicit domain contracts.
- Resolution-based orchestration.

Infrastructure adapters isolated from Kubernetes layer.

## Contributing and security

This repository is developed in the open, but is not accepting external
contributions yet — pull requests will be closed without review for now.
Bug reports opened as issues are welcome: see
[CONTRIBUTING.md](CONTRIBUTING.md). Vulnerabilities are handled privately:
see [SECURITY.md](SECURITY.md).

## License

Apache License 2.0 — see [LICENSE](LICENSE) for details.
