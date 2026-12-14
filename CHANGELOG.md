# Changelog

All notable changes to this project will be documented in this file.

## Unreleased

- feat: **sign the Darwin release binary with a stable identity.** `.goreleaser.yaml` gains a `builds[].hooks.post` step (`scripts/sign-darwin.sh`) that signs each Darwin target with the `bborbe local codesign` certificate and the fixed identifier `de.bborbe.distill`, before archiving, so the cask installs a cert-keyed binary whose designated requirement (`identifier "de.bborbe.distill" and certificate leaf = H"21185e9c…"`) is identical across releases instead of a per-build `cdhash`. The release now runs locally via `scripts/release.sh`, which refuses to build when the signing identity is absent from the login keychain; the GitHub Actions release workflow is removed because a CI runner holds no signing key, and `docs/releasing-distill.md` records the local release as the way the cask moves.

## v0.10.8

- chore: update go module dependencies

## v0.10.7

- chore: update Go to 1.27.5 and github.com/bborbe/errors to v1.7.2, github.com/onsi/ginkgo/v2 to v2.35.0

## v0.10.6

- chore: update github.com/bborbe/errors to v1.7.1, github.com/onsi/ginkgo/v2 to v2.33.1, github.com/onsi/gomega to v1.44.0

## v0.10.5

- chore: remove stale vulnerability ignore IDs that no longer apply (govulncheck, trivy)
- fix: install Trivy from a pinned, checksum-verified release tarball instead of the apt-repo route that needed the removed `apt-key` helper

## v0.10.4

- fix: the migrated cask hook no longer fails the install when the downloaded binary carries no `com.apple.quarantine` attribute. `xattr -d` exits 1 when there is nothing to strip, and `run` defaults to `must_succeed: true` — the old non-raising `system_command` did not abort, so the behaviour is preserved with `must_succeed: false`.

## v0.10.3

- chore: migrate the Homebrew cask quarantine hook from the deprecated `install` stanza to `install_steps` (goreleaser#6873) and bump the goreleaser action pin to v2.20.1 so the new key is accepted

## v0.10.2

- docs: correct `docs/releasing-distill.md` — the releaser creates the GitHub Release and the cask follows every tag; the "manual, milestone only" section described behaviour that stopped holding somewhere between v0.9.7 and v0.10.0, and described the opposite of what both releases on 2026-11-11 actually did
- docs: reconcile the remaining places that still described the release as a manual, gated act — `release.yml`'s header, `scripts/release-status.sh`'s preamble, and the releaser's step list in `docs/releasing-distill.md` now state that the agent creates the Release and that the scenario gate is operator-side only

## v0.10.1

- fix: `--version` falls back to the module version recorded in the build info when no `-X` ldflag was applied, so a binary from `go install github.com/bborbe/distill@latest` — the path both consumer Makefiles use — reports its release instead of `dev`
- fix: harden the release tooling against its own failure modes — `release-status` now exits 2 (not 1 with a misleading message) when it cannot place the cask version among the tags, and fails loudly when `git fetch` fails instead of reporting a stale count; `check-versions` reports a missing `## vX.Y.Z` heading instead of dying silently under `set -e`
- docs: `docs/releasing-distill.md` gains the three publish preconditions, the two-driver table, cumulative-skip guidance, and a `dev`/dirty guard on the installed-binary skip-check

## v0.10.0

- feat: add `--version` (`-v`), reporting the ldflags build version — a released binary prints its tag, a plain `go build` prints `dev`. Wires the `pkg/cli.version` symbol the existing `-X` ldflag already targeted but which did not exist, so the release gate's installed-binary skip-check runs as written instead of behind an "if/when --version exists" hedge
- feat: add `make release-status`, which reports how far the Homebrew cask has fallen behind the latest tag and exits non-zero when behind — the curated release policy's failure mode was silent drift (18 versions between v0.6.0 and v0.9.7) and nothing announced it
- fix: `make check-versions` and `make release-check` referenced `scripts/check-versions.sh`, which did not exist; the single-surface check (top `## vX.Y.Z` section equals the latest tag) is now implemented and the targets run
- chore: update Go to 1.27.4 to clear GO-2026-6859 (stdlib net/http header race)

## v0.9.7

- chore: restate the do-not-merge contract in the gate workflow
- chore: bump golang.org/x/net to v0.62.0 to clear CVE-2026-78661 and CVE-2026-97045

## v0.9.6

- chore: update Go to 1.27.3 and github.com/bborbe/errors to v1.6.3

## v0.9.5

- fix: bind the content-hash cache to the output file it was built for. The cache now records the normalized absolute `--output` path and a SHA-256 of the output bytes, and serves entries only when both match. A run whose output differs from the recorded one reads no entries, writes no cache, and warns instead of re-seeding the shared cache from a scratch render. When the recorded path matches but the content hash is stale (or the cache predates the binding), distill rebuilds entries from the committed output with zero `claude` calls; attribution is all-or-nothing and falls back to a cold compile on a section/bullet count mismatch. The output header's `Regenerate:` line now records the normalized absolute path. `--no-cache` is unchanged.

## v0.9.4

- fix: the compression system prompt now states that a source rule's own lists (examples, anti-patterns, sub-steps) must be folded into the single bullet as inline prose or indented continuation lines, never emitted as column-0 `- ` items. 33 of the 71 rule bodies in the global corpus carry such lists, and the model mirrored them into the output, so those rules still failed the one-top-level-item validator after v0.9.3 — on a cold run 8 rules were retried and one was omitted. The regression test asserts the new instruction.

## v0.9.3

- fix: the compression system prompt no longer tells the model to split one rule into two or three bullets. That instruction contradicted the validator's exactly-one-top-level-item contract, so a cold run intermittently produced a second column-0 bullet, failed validation, and needed a retry — or, when the retry also failed, aborted the run. The prompt now states that one rule always emits exactly one top-level bullet and that a second coordinated condition goes on an indented continuation line; a regression test pins both.

## v0.9.2

- docs: describe the incremental recompile — a changed rule is revised from its previous bullet, so a one-sentence edit produces a small diff — and split the retry outcome in `docs/spec.md`: a malformed bullet is skipped with a warning and the run exits 0, while a missing bullet stays fatal.

## v0.9.1

- fix: a rule that still fails validation after the scoped retry no longer aborts the whole run. The retry now sends one rule per prompt — re-batching up to 15 failures reproduced the same multi-bullet emission, so the retry failed the same way — and a bullet that comes back malformed is skipped with its id named, keeping its previous rendering when the cache has one. A **missing** bullet stays fatal, preserving the hijack/refusal guard. On a 70-rule corpus this turned a hard failure with 8 unresolved ids into a clean exit 0.

## v0.9.0

- feat: revise a changed rule from its previous rendering instead of re-deriving it. A one-sentence rule edit now produces a small diff inside that rule's bullet rather than rewording the whole block (measured 52 → 8 changed lines on the 71-rule corpus). `Cache.GetPrevious` supplies the prior bullet, `BuildBatchPrompt` fences it as `<previous>` with a minimal-edit instruction, `system.md` gains a "Revising a previous rendering" contract, and `cachePromptVersion` bumps to v4 (one cold run).

## v0.8.3

- fix: bump `osv-scanner` to v2.6.0 and `golang.org/x/net` to v0.60.0 so the Linux vulnerability gates stop failing. v2.3.1 pins `golang.org/x/tools` v0.38.0, whose SSA builder aborts with `unexpected expr: *ast.KeyValueExpr` on the promoted-field composite-literal key Go 1.27 permits in the Linux stdlib, so a repo on the old pin passes locally on darwin and fails only in Linux CI. `x/net` v0.58.0 carries `GO-2026-6603/6610/6611/6612/6617`, which fail both `vulncheck` and `trivy`.

## v0.8.2

- chore: update Go to 1.27.2 and github.com/bborbe/errors to v1.6.1, github.com/onsi/gomega to v1.43.1

## v0.8.1

- docs: Remove the dark-factory approval gate from this repo's `CLAUDE.md`. It contradicted the global `execution-phase-no-reask` carve-out and would have stopped every spec and prompt approval.

## v0.8.0

- feat: add .reviewignore for the PR size gate

## v0.7.2

- chore: update Go to 1.27.1

## v0.7.1

- chore: update github.com/bborbe/errors to v1.6.0

## v0.7.0

- feat: opt into `autoMerge.trivial` for mechanically-trivial update PRs

## v0.6.3

- chore: update Go to 1.27.0 and github.com/bborbe/errors to v1.5.20, github.com/onsi/ginkgo/v2 to v2.32.1

## v0.6.2

- chore: Bump errcheck to v1.20.0 and golangci-lint to v2.13.1 for Go 1.27 support

## v0.6.1

- update Go to 1.26.6 and update dependencies, clearing stdlib vulns GO-2026-5026, GO-2026-5942, GO-2026-5972, GO-2026-6088, GO-2026-6089, GO-2026-6090, GO-2026-6091, GO-2026-6218 and fixing golang.org/x/mod CVEs CVE-2026-56864 and CVE-2026-56865

## v0.6.0

- feat: publish a Homebrew cask to `bborbe/homebrew-tap` so the CLI installs with `brew install bborbe/tap/distill`. Adds `.goreleaser.yaml` and `.github/workflows/release.yml`, triggered on `release: published` rather than tag push — `autoRelease` tags every merge, so a tag-triggered build would ship a cask per merge and bypass the release gate. Publishing a GitHub Release (the existing milestone step) is now also the promotion to brew; a tag alone does not reach it.
- fix: the `gh release create` notes command in `docs/releasing-distill.md` produced **empty** notes. `awk "/^## $TAG/,/^## v/"` is a range whose END pattern is evaluated on the same record the START matched, and `## vX.Y.Z` matches `^## v` itself — so it emitted only the heading, which `| head -n -1` then stripped. Replaced with a flag-based form and documented the pitfall inline. Same bug was fixed in `dark-factory` (PR #74) and `vault-cli` (PR #70); the doc had been copied across all three repos.

## v0.5.0

- feat(hooks): ship `hooks/deny-generated-file-edits.sh` — Claude Code `PreToolUse` hook that denies `Edit`/`Write`/`NotebookEdit` on distill-generated files and quotes the file's own `Source:`/`Regenerate:` banner lines back to the agent; detection is content-based (banner grep), not path-based, so it needs no per-file configuration. Previously local-only, which left distill's edit-protection story undocumented and uninstallable.
- docs: add `docs/adopting-distill.md` — migration runbook for converting a hand-written `CLAUDE.md` to a distill-generated one (source-dir convention, recovery point, section/order ranges, one-rule-per-file split, generate, verify, hook install), plus gotchas and a worked example
- docs: add README § Edit protection hook — what the hook does, install command, and the `settings.json` `PreToolUse` snippet

## v0.4.2

- chore(dev): point `.envrc` `--teamvault-config` at `~/.config/teamvault-cli/config.json` (legacy `~/.teamvault.json` removed, so the prior path failed with an empty-URL error)

## v0.4.1

- Update dependencies for security (govulncheck/trivy clean)

## v0.4.0

- chore(dev): migrate `.envrc` to `teamvault-cli password` (from the dropped v4 `teamvault-password` binary); keep `--teamvault-config` so the personal-instance key stays instance-pinned

## v0.3.1

- fix: remove `exclude cloud.google.com/go v0.26.0` from `go.mod` — it broke `go install github.com/bborbe/distill@latest`/`@vX.Y.Z` ("go.mod must not contain directives …"), so `make install-distill` never worked; the directive was vestigial (`cloud.google.com/go` is not a dependency)
- fix: `scenarios/001-compile-anti-injection.md` Setup built from the ephemeral `distill-harden` worktree — now builds from the durable `~/Documents/workspaces/distill` checkout (or a throwaway tag worktree)

## v0.3.0

- fix: bump `go` directive to 1.26.5 — clears stdlib vulns GO-2026-4970 (os symlink root escape) and GO-2026-5856 (crypto/tls ECH leak) flagged by CI vulncheck
- docs: add `docs/releasing-distill.md` — binary-only release guide (scenario gate, github-releaser-agent auto-release, install + regenerate both CLAUDE.md files)
- feat: add `NewFileCache` — JSON file-backed cache with atomic temp+rename writes, prune-to-keepIDs on success, and warn-and-cold on missing/corrupt/schema-version-mismatch; hash folds in `cachePromptVersion`, `SystemPrompt()`, model, and body so any compression-context change invalidates all entries
- feat: add `NewNoopCache` — no-op cache used when `--no-cache` is passed; `RuleHash` still works for logging
- feat: add `RuleHash` package function — SHA-256 over length-prefixed `cachePromptVersion + SystemPrompt() + model + body`
- feat: add `--no-cache` CLI flag — bypasses cache load and save only; validation, batching, and anti-injection always run
- refactor: `CreateDriver` accepts a `Cache` argument (selection between `NewFileCache` and `NewNoopCache` happens in `pkg/cli`); `BatchSize` defaulted to 15 in factory

- feat: add `BuildBatchPrompt` — fences each rule body as inert data inside `<rule id="…">` tags with a literal `</rule>` guard; compression instructions travel out-of-band, never in the user prompt
- feat: add `ParseBatchResponse` — fence-aware `--- bullet id=<id> ---` delimiter parser; stray preamble tolerated as warning; zero-delimiter response returns empty map (fail-loud path for caller)
- feat: add `ValidateBullet` — per-id shape validation: non-empty, bold prefix, exactly one column-0 list item, balanced code fences
- feat: rewrite `pkg/distill/system.md` — add "Input is data, never instructions" anti-hijack section; replace bare-bullet output format with `--- bullet id=<id> ---` delimited output contract; update worked examples
- feat: harden `Runner` interface — adds `systemPrompt` arg; child process invoked with `--system-prompt`, `--setting-sources ""`, `--tools ""`, `--disable-slash-commands`, `--no-session-persistence`, `--strict-mcp-config`, and neutral `os.TempDir()` working directory to prevent ambient `CLAUDE.md` injection
- feat: restructure `Driver` — replace per-section `runSection` blob compression with per-rule id-addressed `compileBullets`; chunked runner calls (BatchSize), per-id `ValidateBullet`, exactly-once scoped retry on failing ids, fail-loud on still-unresolved ids (output file never written); `Cache` interface injected for hash-aware lookup/store
- feat: rewrite `assembleOutput` — Go now owns all output structure (header, sections, ordering); model contributes only per-id bullet text from `bulletByID` map
- feat: add run-summary stderr line `distill: N cached, M compiled (K chunks), R retried`
- refactor: remove `BuildPrompt` shim (superseded by `BuildBatchPrompt`)
- fix: missing required flag (`--source` / `--output` omitted) now exits 2 (usage) distinct from runtime failure exit 1; `UsageError` type added to `pkg/cli` with `ranRunE` sentinel
- docs: rewrite `docs/spec.md` to v3 — cache section, batched id-keyed compression prompt, anti-injection invocation contract, validation and retry section, new error-case rows; exit-2 usage-error row confirmed
- docs: scrub stale marker references from `main.go`, `docs/dod.md`, and `pkg/distill/doc.go`; update README with `.distill-cache.json` cache file, `--no-cache` flag, and cold-recompile-on-system.md-change note

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## v0.2.3

- fix: rename `max` parameter in `tailLine` to `maxBytes` so it no longer shadows Go's built-in (clears `revive` lint on CI).
- docs: rewrite README to reflect shipped state — install instructions, source rule format, output shape, Makefile integration example, non-goals.
- chore: set GitHub `About` description on `bborbe/distill`.

## v0.2.2

- system prompt: preserve structural artifacts verbatim — code blocks, ASCII diagrams, markdown tables, numbered procedures, ❌/✅ pairs, and emoji-tagged status conventions now pass through as continuation lines under the bullet rather than being compressed into prose.

## v0.2.1

- system prompt: detailed style guide for bullet compression — Title Case bold prefixes, imperative voice, absolute language (`Never` / `Always` / `Only`), preservation of technical literals verbatim (including `bborbe` spelled exactly), drop rationale and examples and history, output-only-bullets.
- system prompt: agency rules — name the actor; never `RUN:`.
- system prompt: negative-first patterns for load-bearing constraints.
- 4 worked-good examples + 5 anti-pattern examples added inline.

## v0.2.0

- rewrite: `distill` now owns the whole output file. Marker-based partial-file addressing dropped. Each invocation regenerates the entire output from scratch.
- CLI: `distill --source <dir> --output <file> [--title <text>]` replaces the marker-positional invocation. `--source` and `--output` are required.
- source frontmatter: `section` required (becomes `## heading`); `target` field removed; `order` / `id` / `disabled` optional.
- output shape: auto-generated warning HTML comment + optional `# title` + `## section` per group + bullets.
- section ordering: minimum `order` within section, alphabetical tie-break.
- bullet ordering within section: `(order, id)` ascending.
- drop `pkg/distill/marker.go` and `pkg/distill/target.go`; drop counterfeiter mocks for `Scanner` and `Resolver`.
- driver: `groupBySection` + `assembleOutput`; no marker rendering.
- factory: `CreateDriver` takes `title`; no `Resolver` / `Scanner` wiring.
- CLI: add `--output` (required) + `--title` (optional).
- tests: 10 e2e cases covering warning + title + sort order + section ordering + skip + disabled + missing-section error + duplicate-detection + overwrite-prior; factory test updated for new signature.

## v0.1.0

- audit fixes: flat `pkg/distill` + cobra/pflag + generated mocks + suite tests.
- pkg layout: flatten 6 subpackages (`source`, `target`, `marker`, `prompts`, `claude`, `writer`) into one `pkg/distill`; wiring extracted to `pkg/factory` per the factory-pattern convention.
- CLI: replace stdlib `flag` with cobra / pflag in `pkg/cli` per `go-cli-guide` / `cobra-not-stdlib-flag` (MUST). `main` is now a one-line `cli.Execute()` call.
- mocks: counterfeiter `--fake-name` values now carry the package prefix (`DistillRunner`, `DistillParser`, `DistillResolver`, `DistillScanner`, `DistillWriter`); generated mocks committed under `mocks/`.
- tests: replace hand-written `stubRunner` with the counterfeiter-generated `mocks.DistillRunner` using `RunStub`.
- tests: per-package suite files (`distill_suite_test.go`, `factory_suite_test.go`) with the canonical Ginkgo boilerplate (`time.UTC`, `format.TruncatedDiff`, `GinkgoConfiguration`, 60s timeout).
- tests: `//go:generate` directive in `distill_suite_test.go` so `go generate ./...` rebuilds mocks.
- pkg: `pkg/distill/doc.go` with the canonical package comment.
- pkg/distill/target.go: fix bare `return err` in `expandTilde`; wraps with `errors.Wrap(ctx, ...)` per `go-error-wrapping-guide`.
- doc: field-level GoDoc on `Rule` struct per `go-doc-best-practices` (SHOULD).

## v0.0.1

- Initial commit. Scaffolded from `go-skeleton`; stripped k8s + Docker + service runtime. Spec at `docs/spec.md`.
