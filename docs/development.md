# Development

Tools and tasks are managed by [mise](https://mise.jdx.dev).

| Command | What it does |
|---|---|
| `mise install` | installs Go and the linters |
| `mise run hooks` | installs the git hooks; run it once per clone |
| `mise run fmt` | formats the code |
| `mise run test` | race tests of the packages changed since `origin/main` |
| `mise run coverage` | race tests of every package, with `coverage.html`; fails below 80% |
| `mise run lint` | `go vet`, `go mod tidy -diff`, `vxc`, `actionlint` and `shellcheck` |
| `mise run fmt-check` | checks formatting |
| `mise run hygiene` | the file and security checks of `hk.pkl`, on every file |
| `mise run vuln` | known vulnerabilities, with `govulncheck` |
| `mise run ci` | `fmt-check`, `lint`, `coverage`, `hygiene` and `vuln`, as CI does |

## Git hooks

[hk](https://hk.jdx.dev) runs the hooks configured in `hk.pkl`. Install them with `mise run hooks`.

| Hook | Checks |
|---|---|
| `pre-commit` | secrets, private keys and `.env` files; files over 500 KB; trailing spaces, final newline, line endings and BOM; merge markers, symlinks, file names and script permissions; typos; `shellcheck` and `actionlint`; Go format, vet, `mod tidy`, lint and tests |
| `commit-msg` | Conventional Commits and branch name, with [commitlint](https://commitlint.js.org) |
| `pre-push` | coverage and known vulnerabilities (`govulncheck`) |

Spaces, newlines and Go format are fixed and staged automatically. Unstaged changes are set
aside while the hook runs. `HK=0 git commit` skips the hk hooks.

The rules match the `pr-checks` CI action, and `scripts/test-git-rules.sh` checks them.

- **Branch** (a local rule in `commitlint.config.mjs`): `<type>/<kebab-case>`, such as `feat/add-login`.
  `main` and `dependabot/*` are allowed.
- **Commit:** a subject of at most 100 characters, such as
  `fix(envx): handle empty values`, and a blank line before the body.

## Adding a package

1. Create a directory named after the subject.
2. Document the package and every exported identifier, in English.
3. Return errors with `errorsx`, and declare sentinels with `errors.New`.
4. Add tests and `Example` functions.
5. Add it to the table in the root `README.md` and write a guide in `docs/`.

## Coverage

`scripts/coverage.sh` measures all packages together. Set `COVERAGE_MIN` to try another
minimum. The badge in the root `README.md` is updated only by a release.

## Releases

Commits follow [Conventional Commits](https://www.conventionalcommits.org).
After CI passes on `main`, semantic-release chooses the next version, updates `CHANGELOG.md`,
`gocore/version.go` and the coverage badge, and publishes the GitHub release.

- Merges that publish no version get a GitHub pre-release.
- Dependabot updates of Go modules use `fix(deps)`, so they publish a patch version.
- Version `2.0.0` or later requires adding `/v2` to the module path in `go.mod`.
