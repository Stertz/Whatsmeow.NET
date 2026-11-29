# Repository Guidelines

## Scope and Layout

Whatsmeow.NET is an independent, open-source .NET 11 library that exposes Whatsmeow operations to other .NET applications and APIs. Keep the client usable from a plain .NET application. Keep optional hosting integration separate. Track implemented methods and known differences against a pinned upstream version in `docs/`. Preserve public API compatibility and document intentional breaking changes.

Use `src/` for library projects, `tests/` for unit and integration tests, `samples/` for runnable consumers, and `scripts/` for shared verification commands. Keep the root `Whatsmeow.NET.slnx` solution and pin the SDK in `global.json` and NuGet versions in `Directory.Packages.props`.

## Build and Coding Style

Once the solution is scaffolded, run these commands from the repository root.

```sh
dotnet restore Whatsmeow.NET.slnx
dotnet build Whatsmeow.NET.slnx -c Release --no-restore --warnaserror
dotnet test --solution Whatsmeow.NET.slnx -c Release --no-build
dotnet format Whatsmeow.NET.slnx --no-restore --verify-no-changes
```

Follow `.editorconfig`. Use file-scoped namespaces, explicit accessibility, PascalCase for public members, and camelCase for locals and parameters. Use the `Async` suffix and pass cancellation tokens last. Write code, diagnostics, documentation, and contributions in English.

## Testing and Coverage

Use xUnit v3 with Microsoft.Testing.Platform. Name tests by behavior, for example `SendMessage_Disconnected_ReturnsError`. Add a regression test for bug fixes. Use deterministic fixtures and exercise public entry points in integration tests. Keep live WhatsApp tests opt-in and use synthetic data in public fixtures and logs.

Use one coverage command locally and in CI. Measure shipped, hand-written library code and fail CI below **90% line coverage** or **80% branch coverage**, or if coverage data is missing. Publish Cobertura reports as workflow artifacts.

For each shared client and Go bridge behavior, add matching contract tests in both suites. Run the Go tests with `go -C sidecar test -mod=readonly ./...`. The Go suite is required in CI.

## GitHub and Releases

Use GitHub Actions to verify pull requests and default-branch pushes with restore, Release build, formatting, tests, coverage gates, and NuGet package smoke tests. Require verification before merging. Use a separate release workflow to publish verified SemVer tags to GitHub Releases and NuGet.org. Configure weekly Dependabot updates for NuGet and GitHub Actions.

Use Conventional Commits, such as `feat(client): add message sending`. Describe behavior, link relevant issues, and list checks in pull requests. Document user-visible changes in the changelog. Include a repository license and review upstream licensing and attribution before distributing dependencies.
