# Contributing to witr

First off, thank you for considering contributing to **witr**! It's people like you that make the open-source community such an amazing place to learn, inspire, and create.

All types of contributions are encouraged and valued. See the [Table of Contents](#table-of-contents) for different ways to help and details about how this project handles them. Please make sure to read the relevant section before making your contribution. It will make it a lot easier for us maintainers and smooth out the experience for all involved. The community looks forward to your contributions. 🎉

> If you like the project, but just don't have time to contribute, that's fine. There are other easy ways to support the project and show your appreciation, which we would also be very happy about:
> - Star the project
> - Tweet about it
> - Refer this project in your project's readme
> - Mention the project at local meetups and tell your friends/colleagues

## Table of Contents

- [Building from source](#building-from-source)
- [Code of Conduct](#code-of-conduct)
- [I Have a Question](#i-have-a-question)
- [I Want To Contribute](#i-want-to-contribute)
  - [Suggesting Enhancements](#suggesting-enhancements)
  - [Your First Code Contribution](#your-first-code-contribution)
  - [Improving Documentation](#improving-documentation)
- [Styleguides](#styleguides)
  - [Commit Messages](#commit-messages)
- [License](#license)

## Building from source

You need Go 1.26 or later:

```bash
git clone https://github.com/pranshuparmar/witr.git
cd witr
go build -o witr ./cmd/witr
./witr --help  # quick smoke test
```

- `witr --version` reports the version in `internal/version/VERSION`, with the commit you built and its time, which Go takes from the git checkout. Release builds set them through `-ldflags`.
- The resulting `witr` binary lands in the repo root.

## Code of Conduct

This project and everyone participating in it is governed by the [witr Code of Conduct](CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code. Please report unacceptable behavior as described in the Code of Conduct.

## I Have a Question

> If you want to ask a question, we assume that you have read the available [documentation](README.md) and its details ([installing](docs/install.md), [everything else](docs/reference.md)).

Before you ask a question, it is best to search for existing [Issues](https://github.com/pranshuparmar/witr/issues) that might help you. In case you have found a suitable issue and still need clarification, you can write your question in this issue. It is also advisable to search the internet for answers first.

If you then still feel the need to ask a question and need clarification, we recommend the following:

- Start a [Discussion](https://github.com/pranshuparmar/witr/discussions).
- Provide as much context as you can about what you're running into.
- Provide project and platform versions (witr version, OS, Shell, target service (if possible) etc.), depending on what seems relevant.

We will then answer as soon as possible.

## I Want To Contribute

> ### Legal Notice
> When contributing to this project, you must agree that you have authored 100% of the content, that you have the necessary rights to the content and that the content you contribute may be provided under the project license.

### Suggesting Enhancements

This section guides you through submitting an enhancement suggestion for **witr**, including completely new features and minor improvements to existing functionality. Following these steps helps maintainers and the community understand your suggestion and find related suggestions.

#### Before Submitting an Enhancement

- Make sure that you are using the latest version.
- Read the [documentation](README.md) carefully and find out if the functionality is already covered, maybe by an individual configuration.
- Search [Issues](https://github.com/pranshuparmar/witr/issues) to see if the enhancement has already been suggested. If it has, add a comment to the existing issue instead of opening a new one.
- Find out whether your idea fits with the scope and aims of the project. It's up to you to make a strong case to convince the project's developers of the merits of this feature. Keep in mind that we want features that will be useful to the majority of our users and not just a small subset. If you're just targeting an edge case, might be better to create a separate extension/library.

#### How Do I Submit a Good Enhancement Suggestion?

Enhancement suggestions are tracked as [GitHub issues](https://github.com/pranshuparmar/witr/issues).

- Open an [Issue](https://github.com/pranshuparmar/witr/issues/new).
- Use a **clear and descriptive title** for the issue to identify the suggestion.
- Provide a **step-by-step description of the suggested enhancement** in as many details as possible.
- **Describe the current behavior** and explain which behavior you expected to see instead and why. At this point you can also tell which alternatives do not work for you.
- **Explain why this enhancement would be useful** to most **witr** users. You may also want to point out the other projects that solved it better and which could serve as inspiration.

### Your First Code Contribution

#### Setup

1. Fork the repository.
2. Clone your fork: `git clone https://github.com/YOUR_USERNAME/witr.git`
3. Create a feature branch from `staging`, which pull requests go to. A fork usually has only `main`, so take it from this repository:

   ```bash
   cd witr
   git remote add upstream https://github.com/pranshuparmar/witr.git
   git fetch upstream
   git checkout -b feature/your-feature-name upstream/staging
   ```

Dependencies are vendored in `vendor/`, so there is nothing to download.

#### Development

- Follow the existing code style.
- Use `gofmt` to format your code.
- Write unit tests for new functionality.
- Ensure all tests pass: `go test ./...`
- Changing how witr finds what started a process? `WITR_TEST_MANAGERS=1 go test ./internal/managertest -v` checks it against real services, containers and scheduled jobs. It starts them on your machine and removes them again, skipping what you can't run; CI runs all of them.
- Fixing or adding something in a platform file (`_linux.go`)? Check its `_darwin.go`, `_freebsd.go` and `_windows.go` counterparts for the same gap. Each platform reads processes differently, but features should match.
- Many features exist twice: once for the CLI (`internal/target`, `internal/output`) and once for the TUI (`internal/tui`, `internal/proc`). Update both.
- Don't add symlinks: Git for Windows checks them out as plain text files, and CI rejects them.
- Changing flags, JSON fields or exit codes? Update the README, its details in `docs/reference.md` and the agent skill (`plugins/witr/skills/witr/SKILL.md`, copied to `internal/skill/SKILL.md`, which `witr skill` prints; a test fails until they match) too, and regenerate the man pages and CLI reference in `docs/cli` with `make docs`. The exit-code tables in those pages are kept by hand in `internal/tools/docgen/main.go`: update them with the README's. On every push to main, CI regenerates `docs/cli` and copies `llms.txt` to `docs/llms.txt`.
- A version bump edits `internal/version/VERSION`, the root `VERSION`, the plugin's `version` in `plugins/witr/.claude-plugin/plugin.json`, the version that the agent skill says it describes, in both copies (tests fail until these match). No test checks the other two: the playground's `WITR_VERSION_FALLBACK` in `docs/js/shell.js` and, for a new minor version, the supported versions in `SECURITY.md`.
- Changing what witr prints (`internal/output`)? Mirror it in the playground engine (`docs/js/engine.js`), regenerate its fixtures with `go run -tags fixtures ./docs/fixtures/gen` and check them with `node docs/scripts/check-fixtures.mjs`; CI does the same.
- Changing how the report or the dashboard looks? The README's pictures are witr's real output: draw them again with `node docs/scripts/readme-images/draw.mjs`. CI doesn't check them.
- Adding a `--json` field? Give it a comment that says what it means to someone reading the output, run `make schema` and commit what it changes: the comment becomes the field's description in the published schemas (`docs/schema`), and a test's list of all fields is updated. Renaming, removing or retyping a field, or renaming a `Type` value, breaks the JSON contract: `make schema` refuses it, and CI compares the schemas with the last release's.
- A new filter of `witr all`, or a new kind of target? Offer it in `witr mcp` too (`internal/app/mcp.go`). Its tools' names, arguments and outcomes are a contract, like the JSON.
- Changing dependencies? Run `go mod tidy && go mod vendor`; CI checks that `vendor/` is in sync.

#### Pull Request Process

1. **Rebase on `staging`**: Ensure your branch is up to date with this repository's `staging` branch (`git fetch upstream && git rebase upstream/staging`).
2. **Open a PR**: Open a PR against the `staging` branch, not `main`. Its title must follow [Conventional Commits](#commit-messages) (CI checks it), since it becomes the commit message.
3. **Use the Template**: Fill out the PR template completely.
4. **Review**: Wait for a maintainer to review your PR. Address any feedback promptly.
5. **Merge**: Once approved, a maintainer will merge your PR. We **strictly use Squash and Merge**, so your branch's commits don't need squashing first.

#### Validating the PR Check Locally

You can validate the PR check workflow before pushing, either by running the commands manually or by using [`act`](https://github.com/nektos/act) to simulate GitHub Actions.

**Option 1: Manual validation (fastest)**

```bash
# Formatting (vendor/ excluded, as in CI) and go vet
make lint

# Tests
make test

# golangci-lint, once per platform as CI does (CI uses v2.15.0)
for t in linux/amd64 linux/loong64 linux/386 linux/arm darwin/amd64 windows/amd64 freebsd/amd64; do
  GOOS=${t%/*} GOARCH=${t#*/} golangci-lint run ./...
done

# Known vulnerabilities
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...

# Every release target still builds
for t in linux/amd64 linux/arm64 linux/loong64 linux/386 linux/arm darwin/amd64 darwin/arm64 freebsd/amd64 freebsd/arm64 windows/amd64 windows/arm64; do
  CGO_ENABLED=0 GOOS=${t%/*} GOARCH=${t#*/} GO386=softfloat GOARM=6 go build -o /dev/null ./cmd/witr
done

# Tests of the 32-bit x86 build, on any x86 Linux machine
GOARCH=386 GO386=softfloat go test ./...
```

**Option 2: Using `act` (Docker required)**

```bash
# Run the specific job
act -j lint
act -j test

# Or run the whole workflow for a pull_request event
act pull_request
```

### Improving Documentation

Documentation improvements are always welcome! If you find a typo or want to clarify a section, feel free to open a PR.

Edit the English `README.md` only. Its translations in `i18n/` are brought up to date together, once the English text has settled; a mistake in a translation itself is worth a PR of its own.

## Styleguides

### Commit Messages

We follow the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) specification.

Format: `<type>(<scope>): <description>`

Types:
- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation only changes
- `style`: Changes that do not affect the meaning of the code (white-space, formatting, etc)
- `refactor`: A code change that neither fixes a bug nor adds a feature
- `perf`: A code change that improves performance
- `test`: Adding missing tests or correcting existing tests
- `build`: Changes that affect the build system or external dependencies
- `ci`: Changes to our CI configuration files and scripts
- `chore`: Other changes that don't modify src or test files

## License

By contributing, you agree that your contributions will be licensed under the Apache License 2.0.
