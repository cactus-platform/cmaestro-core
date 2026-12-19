# Cactus Core

Shared Go library for the [Cactus platform](https://github.com/cactus-platform/cactus):
domain models, repositories, services and storage clients used by the API and the scheduler.

```
github.com/cactus-platform/cmaestro-core
```

## Packages

| Package | Contents |
| --- | --- |
| `models` | Domain types: artifacts, bindings, catalog, changes, ingest, repositories, tokens |
| `repositories` | Persistence for those models (artifacts, bindings, catalog, changes, function builds, projects, repositories, tokens) |
| `services` | Business logic on top of the repositories (artifacts, ingest, repositories) |
| `storage/sql` | PostgreSQL connection |
| `storage/keyval` | Redis client |
| `storage/bucket` | SeaweedFS / S3-compatible object storage, including prefix deletion |
| `storage/dbutil` | Database helpers (hashing) |

## Usage

The repository is private, so Go needs to be allowed to fetch it:

```sh
export GOPRIVATE=github.com/cactus-platform/*
go get github.com/cactus-platform/cmaestro-core@latest
```

In CI, authenticate with a token that can read the repository (for example `GH_TOKEN`).

## Role in the platform

| Repository | Role |
| --- | --- |
| [cactus](https://github.com/cactus-platform/cactus) | API, CLI, build pipeline, deployment |
| **core** | This repository |
| [scheduler](https://github.com/cactus-platform/scheduler) | Runs functions as pods |
| [cactuskit](https://github.com/qerdinger/cactuskit) | Python SDK for declaring functions |
| [website](https://github.com/cactus-platform/website) | Marketing site |

## Development

Requires Go 1.26.3 or later. Some tests need backing services; see the test files under
`storage/` for what they expect.

```sh
go vet ./...
go test -race ./...
```

CI (`.github/workflows/test.yaml`) runs the same vet and test commands on every push to `main`
and on pull requests.

## Releases

Releases are automated with [semantic-release](https://semantic-release.gitbook.io) from
conventional commits on `main` (see `.releaserc.json`). Use prefixes such as `feat:` and `fix:`.
Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## License

[MIT](LICENSE)
