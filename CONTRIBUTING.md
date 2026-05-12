# Contributing to `terraform-provider-redisdb`

Thanks for your interest in contributing. This provider is maintained on
a best-effort basis with AI assistance (see the status callout in the
[README](README.md)). Pull requests and issues are welcome, but reviews
may take time.

## Toolchain

This project pins the Go toolchain in `.tool-versions` so local
development and CI resolve the same binaries from a single source.

```
golang 1.26.3
```

[`asdf`](https://asdf-vm.com/) reads `.tool-versions` directly; CI's
`actions/setup-go@v6` reads `go-version-file: .tool-versions`, so the
local and CI toolchains cannot drift. Install `asdf` and the Go plugin,
then:

```sh
asdf install
go mod download
```

You'll also need:

- [Task](https://taskfile.dev) — orchestrates the developer workflows
  (`Taskfile.yaml`).
- [Docker](https://www.docker.com/) — `task testacc` spins up a
  throwaway `redis:alpine` container.
- [Terraform](https://www.terraform.io/) — only needed to regenerate
  docs locally (`task generate`); CI's `setup-terraform` action covers
  this in the workflows.

## Running tests

The repo uses [Task](https://taskfile.dev) (`Taskfile.yaml`):

- `task vet` — `go vet ./...`
- `task test` — unit tests, fast (no external dependencies)
- `task testacc` — acceptance tests against a Dockerized Redis
  (orchestrates `redis:start`, runs the suite, then `redis:stop`)
- `task generate` — regenerates `docs/` via `tfplugindocs`; CI fails if
  the diff is non-empty

Run a single acceptance test:

```sh
task testacc -- -run TestAccResourceHash_basic
```

Tests prefixed `TestAcc_` require the live Redis instance. The CI
matrix in `.github/workflows/ci.yml` exercises the two most recent
Terraform minor lines.

## Failing-test-first for bug fixes and features

**Bug fixes and feature PRs should lead with a failing test.** Structure
your commits so the PR history reads:

1. **First commit** — adds an acceptance test (or unit test) that
   reproduces the bug or asserts the new feature's behavior. CI should
   fail on this commit alone.
2. **Subsequent commits** — the fix or implementation, with the test
   flipping from red to green.

For **issue reports**: include a minimal Terraform config that
reproduces the problem and the exact `terraform apply` output. Issues
with reproducible repro steps are triaged first.

### Exemptions

The failing-test-first requirement does **not** apply to:

- **Documentation-only changes** (`README.md`, `docs/**`,
  `CONTRIBUTING.md`).
- **CI / workflow changes** (`.github/**`).
- **Dependency updates** (Dependabot PRs, manual `go get` bumps).

## Commit messages

Releases are managed by
[release-please](https://github.com/googleapis/release-please), which
parses [Conventional Commit](https://www.conventionalcommits.org/)
messages to compute version bumps and assemble the changelog.

Common prefixes:

- `feat:` — new resource, new attribute, or other user-visible feature
- `fix:` — bug fix
- `chore:` / `ci:` / `docs:` — no user-visible change
- `feat!:` / `fix!:` or a `BREAKING CHANGE:` footer — major-version bump

## Adding a new resource or data source

Each Terraform type lives in `internal/provider/` and follows the
[terraform-plugin-framework](https://developer.hashicorp.com/terraform/plugin/framework)
conventions:

- `resource_<name>.go` — `resource.Resource` implementation
  (`Metadata`, `Schema`, `Configure`, `Create`, `Read`, `Update`,
  `Delete`, `ImportState`).
- `data_source_<name>.go` — `datasource.DataSource` implementation
  (`Metadata`, `Schema`, `Configure`, `Read`).
- `resource_<name>_test.go` / `data_source_<name>_test.go` —
  acceptance tests using `terraform-plugin-testing` with
  `ProtoV6ProviderFactories`.

A new resource requires:

1. Resource + (optional) data source files alongside their tests.
2. Registration in `provider.go` `Resources()` / `DataSources()`.
3. An `examples/resources/<name>/` directory with `resource.tf` (and
   `import.sh` if the resource supports import).
4. `task generate` to produce the matching `docs/` page.

## License

By contributing, you agree that your contributions will be licensed
under this repo's [LICENSE](LICENSE).
