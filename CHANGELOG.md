# Changelog

All notable changes to **docsync** are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.11] - 2026-12-06

A release of the `ds` binary and the `cli` module (0.1.11), the library (0.1.9) and `ext/structured` (0.1.3); `ext/treesitter` and `ext/records/sqlite` are unchanged. Fixes the findings of writing a product's guides in repo mode ([field report](docs/FIELD-FINDINGS-2026-12-06.md)), bugs 164 to 169, and bug 170, found while fixing them: JSONC files take directives, a repo-mode citation with no copy fails the check, a copy's caption names the lines it shows, links into markdown land on their line, a worktree writes the same `.ds` files as its main checkout, and a YAML, TOML or HCL value holding a colon is no longer cut at it. This release moves the extraction rule from 5 to 6: read Upgrading first.

### Upgrading

- The extraction rule is now 6. The first `ds check` after upgrading warns that the ledger was recorded under rule 5, and the next `ds scan` restamps it; after that scan a `ds` older than 0.1.11 refuses the repository, so upgrade every machine and CI job that runs `ds` on it together, and pin `v0.1.11` where you pin versions. The only hashes that change are those of a YAML, TOML or HCL value holding a colon or an equals sign after its first character, such as `url: http://example.com:8080` (bug 170): a citation of one reports `unacked … changed (value)` once, with the diff from the cut value to the whole one, and you ack it with a note.
- Repo mode: every block-position citation that has no copy under it now fails `ds check` as `stale` until `ds refresh` writes it (bug 166), and a copy with `lines=` written by an older version, or one of a block defined in a markdown file, is `stale` until `ds refresh` rewrites its caption (bugs 167 and 168). Run `ds refresh` once after upgrading, then commit the pages.
- A repository with no git remote is now named by its main working tree. A main checkout writes the name it always did; a `git worktree` of it writes the same name instead of its own directory's (bug 169).
- Library users: use `ext/structured` 0.1.3 with the library at 0.1.9, which it requires. The scanner no longer sets a key's value, so `ext/structured` 0.1.2 with the library at 0.1.9 records a one-line YAML or TOML collection (`hosts: [a, b]`) as its whole line instead of its value.
- A `.jsonc` or `.json5` file is read by the new `jsonc` tier. A `// ds:def` in one is now a def, and a `[x](ds:…)` link in one of its values is no longer a citation (only links in comments are). A remote def that binds such a file with `pick=file` and `lines=` can be replaced by a `ds:def` in the file itself, which follows the key when it moves.

### Added

- The `jsonc` tier for `.jsonc` and `.json5` files, which take `//` and `/* … */` comments. A `ds:def` binds the JSON value below it, as a YAML or TOML def binds a key: a member from its key to the end of its value, named by its key path (`server.port`, `workers[0]`), an array element by its index, and the top-level object or array whole. A scalar member's value is a fact (`ds facts`, `ds:cfg`), and `ds def path#key.path` and `ds def path:line` write the directive as a `//` comment above the value. Links are read in comments only, since the values are data (bug 164).
- Fence languages for repo-mode copies and rendered blocks of `.jsonc` (`jsonc`), `.json5` (`json5`), `.ndjson` and `.jsonl` (`json`), and `.txt` and `.text` (`text`) files (bug 165).
- `render.PlainView` in the library, which adds `?plain=1` to a link into a file a git host renders.

### Fixed

- Repo mode: a block-position citation whose copy `ds refresh` never wrote was reported `ok`, so `ds check` passed while the page showed no code under it. It is `stale` (`no copy written under the citation yet`) with `run ds refresh` as the fix, unless refresh would not write it either: a secret, a `lines=` that does not fit and a block over `max_lines` are reported as before (bug 166).
- The caption of a `lines=a-b` copy named and linked the whole block's lines (`receiver.py:1-42`, `#L1-L42`). It names the lines shown (`receiver.py:24-36`, `#L24-L36`), wherever the block's content is the source line for line (bug 167).
- A link into a markdown file (and reStructuredText, AsciiDoc, a notebook, an SVG, a CSV or TSV) used a bare `#L` anchor, which github.com ignores on a rendered page. Rendered captions and citations, foreign block links and `ds github comment` line links now ask for the plain view, `report.md?plain=1#L1-L14`, and the Docusaurus plugin's `sourceUrl` rewrite keeps it (bug 168).
- A repository with no remote was named by the directory `ds` ran in, so a `git worktree` and the main checkout wrote different names into the header and every row of `.ds/ledger.tsv`, `refs.tsv` and `acks.tsv`. `ds init` and the JSON envelope of `ds audit --json` used the directory even when there was a remote (bug 169).
- A YAML, TOML or HCL value holding a colon or an equals sign was cut at it: the scanner read every key's content again as a `key: value` line after the tier had set it to the parsed value, so `url: http://example.com:8080` was recorded, shown by `ds facts` and rendered by `ds:cfg` as `//example.com:8080`. The tier that binds a key now sets its value, once (bug 170).

## [0.1.10] - 2026-11-22

A release of the `ds` binary and the `cli` module (0.1.10) and the library (0.1.8); the tier modules are unchanged. Fixes GitHub issue 9 and bugs 157 to 163: of several sentences on one line citing one id, each is now acked and checked on its own, and a directive comment that shares its line with prose binds the right sentence. This release moves the extraction rule from 1 to 5: read Upgrading first, and upgrade every machine and CI job that runs `ds` on a repository together.

### Upgrading

- The extraction rule is now 5. The first `ds check` after upgrading warns that the ledger was recorded under rule 1, and the next `ds scan` restamps it. After that scan, a `ds` older than 0.1.10 refuses the repository (`recorded under a newer extraction rule`), so upgrade every machine and CI job that runs `ds` on it at the same time; pin `v0.1.10` where you pin versions. Block hashes are unchanged except for a block that spans a line starting with a directive comment followed by more text or code on that line, or a def written that way: those report `unacked` once, and you ack them with a note. A citation or claim whose sentence binding changed (a comment after a sentence whose paragraph goes on to the next line, or a comment at the start of a line) reports `ack was recorded under sentence rule 1, not 5` once; ack it again.
- A line where several sentences cite one id, acked with an older version, has an ack for one of its sentences only, so the first check with this version may report the others `unacked`. Run `ds ack <id> --doc <doc> --line <n>` once for that line; it now acks every sentence on it. A line with one citing sentence is checked exactly as before.

### Added

- `System.AckEach` in the library builds one ack row per sentence a request selects: every sentence on the requested line that cites the id. `System.Ack` still returns one row, the first sentence's.

### Fixed

- Of several sentences on one line citing one id, only one could ever be acked. Acks were found by doc and line, so `ds ack <id> --doc D --line N` recorded the first sentence only and `--all` recorded it twice; the other sentence stayed `unacked` forever, reported as the first one rewritten. Each sentence now has its own ack: `ds ack --line` and `--all` (and a `ds:ack id=…` commit message) ack every sentence on the line that cites the id, once each, and each is checked against its own ack. Two `ds:claim`s on one line are renewed the same way. When a line yields several rows, `ds ack` quotes each row's sentence, and `ds ack --dry-run` quotes each sentence it would ack instead of one sentence twice (bug 157, GitHub issue 9).
- In an editor, hovering the second of two sentences on one line citing one id showed the first sentence's state and diff. It now shows its own (bug 158).
- A directive comment after a sentence bound the next line's sentence when the paragraph went on below it (`Saves are atomic. <!-- ds:claim … -->` followed by more of the paragraph on the next line), so a rewrite of the sentence it was written for went unnoticed and the claim was renewed against the wrong sentence. It now binds the sentence it follows (bug 160).
- A directive comment at the start of a line with prose after it (`<!-- ds:claim … --> The cache is warmed nightly.`) was read as a carrier on a line of its own. The prose on that line was left out of the hash of every section or paragraph containing it, so editing it flagged nothing; a citation or claim there bound no sentence; and a `ds:def` written that way bound the next line instead of its own paragraph. The comment is now about the text that follows it: that text counts in hashes, a citation or claim binds the sentence it begins, and a def binds the paragraph or heading it begins, without the directive itself, so editing the def's keys changes no hash (bug 161).
- A link after a comment at the start of its line could bind a later sentence, because its column was measured with the comment and the sentence without it (bug 162).
- `ds sync` wrote `.ds/foreign.tsv` with no extraction rule in its header, so it read as rule 1 whatever build wrote it. It now records the rule of the build that wrote it, as every other header does (bug 163).
- `ds report --stalest` ranked a page by its acks when an acked line also held a citation nobody had acked, of another id or another sentence on that line. Such a page is now listed as never acked, and `gaps` says to review it, because each citation counts on its own (bug 159).

## [0.1.9] - 2026-10-14

A release of the `ds` binary and the `cli` module (0.1.9) and the library (0.1.7); the tier modules are unchanged. Fixes GitHub issues 5 to 8 and bugs 144 to 156: every directive on a line is read, a `ds:claim about=` keeps its baseline until it is renewed, and a workspace index missing on this machine no longer stops every command. Read Upgrading first if you use `about=` claims.

### Upgrading

- A claim with `about=` that an older version recorded gets its baseline at the first `ds scan` with this version, taken from the blocks as the older version's last scan recorded them (`ledger.tsv`, and `foreign.tsv` for blocks of other repositories), not from the blocks as they are now. A change made since that scan is therefore still reported. A claim last renewed by an older version stays reviewed while its blocks match that renewal, and is reported `expired` (class `unknown`) once they do not. The only change this version cannot see is one made and scanned entirely under the older version, after the claim's last renewal: the older version recorded no baseline it could be compared with. For a claim about another repository's block, the older version's `foreign.tsv` held the block only if a link also cited it; otherwise that block is baselined as it is at the upgrade.

### Changed

- Renewing a `ds:claim` now records one hash per def it is about (`id|env|hash`, comma-separated) in the ack's block hash, and `refs.tsv` carries it as the claim row's `acked_hash`. The claim's next change is classified against what was renewed, def by def, so a body-only edit to a `stability=api` block after a renewal is no longer reported. Acks recorded by older versions, which hold one combined hash, still load and still count as a review while the blocks match them. `acks.tsv` and `refs.tsv` keep their formats.

### Fixed

- Only the first directive on a line was read. A second `<!-- ds:block … -->` or `{/* ds:block … */}` on the same line, after a sentence, beside another on a line of its own, or in the next cell of a table row, was dropped without a word, so the sentence it guards was never flagged and its def was reported `uncovered`. Every comment on a line is now read, one directive per comment, and each table cell keeps its own sentence. The directives guide also no longer says a directive in an HTML comment broken across lines is not read; it has been read since 0.1.5 (bug 144, GitHub issue 5).
- Two directives inside one comment (`<!-- ds:block id=a ds:block id=b -->`) were reported as `bare word where key=value was expected`, which does not say what is wrong. The problem now reads `a second directive in one comment is not read; put each directive in its own comment`, at the column of the second directive (bug 148).
- `ds scan` re-baselined a `ds:claim` with `about=`: once a scan had recorded a changed block, `ds check` reported the claim `ok`, though nobody had acked it. A claim is now measured against its own baseline in `refs.tsv`, as a citation is. That baseline is the state of its blocks at its latest renewal (`ds ack --doc D --line N`), or when it was first scanned if it was never renewed. A scan never moves it. A change the block's `stability` does not flag still leaves the claim alone (bug 145, GitHub issue 6).
- A `ds:claim` with `about=` naming an id published by another repository in the workspace never expired. It now expires as a local one does, both live and under `check --frozen`. `ds sync` now records a claim's `about=` ids in `.ds/foreign.tsv`, and `ds prune` (also with `--index`) keeps the bodies a claim's baseline names, so the change is still classified (bug 146, GitHub issue 7).
- A `ds:claim` with `about=` naming an id nothing defines stayed `ok` for good, whether the block was deleted or the id was mistyped. It is now `broken`, with the same message and fix as a citation of that id, and a renewal does not clear it. A claim reviewed against an environment of the id that is no longer defined, while other environments still are, is `expired` until it is renewed (bug 149).
- A new definition of a claim's `about=` id did not expire the claim, and the next scan adopted it. That covers both a def for another environment and the first def of an id just added to `about=`. Such a claim now reports `claim is about X: a new definition of X appeared` until it is renewed, and a scan never adds a definition to a claim's baseline (bug 152).
- A workspace index that is not on this machine stopped every command except `check --frozen` with exit 2, including `ds scan` and `ds def`, which only touch the repository they run in. That covers a local `workspace` path that does not exist here and a git index that was never cloned and cannot be reached now. Every command except `ds sync` and `ds publish` now prints a warning and carries on: citations of other repositories are read from the committed `.ds/foreign.tsv`, as `--frozen` does. Without that file such a citation is reported `broken` (`is cited but is not recorded in foreign.tsv`), never passed, and `ds check --strict` exits 1 because nothing could check them. `ds doctor`'s `index` row is `WARN` when `.ds/foreign.tsv` exists and `FAIL` when it does not (bug 147, GitHub issue 8).
- `ds doctor` reported an unreachable git index with the last line of git's error, `and the repository exists.`, instead of the reason. It now shows the line that says why, such as `'/srv/idx.git' does not appear to be a git repository` or `Could not resolve host`, and so does the warning when a first clone fails (bug 150).
- A `workspace` value that is not an existing directory and does not look like a git URL was passed to `git clone`, so the error was git's `repository '../shared-index' does not exist`. It is now treated as a path and named as one: ``workspace path ../shared-index does not exist (resolved to …); create the index there, or point `workspace` in .ds/config.toml at it``. A git URL is a value with a scheme (`https://`, `ssh://`, `file://`), git's `user@host:path` form, or a bare `host/path` whose first segment is a host name. The bare form, the one the configuration guide shows (`github.com/org/ds-index`), is now cloned over https; before, git read it as a local path and it never worked. A `workspace` path that is a symlink to a missing directory is named as one, with the target it points at (bug 151).
- A published entry in the workspace index that does not parse, or an index directory that cannot be opened, stopped every command in every repository reading that index, and the error (`repos/api: ledger: missing or malformed header line`) did not say it was in the index. Commands now warn with ``workspace index <dir> cannot be read: …; republish the entry from its repository with `ds publish`, or fix the index`` and carry on as they do with no index. `ds sync` still stops on it (bug 153).
- A `.ds/foreign.tsv` that does not parse or cannot be read was ignored without a word by every command except `check --frozen`, the default in CI, which stops on it. Commands now warn that moves of foreign blocks are not reported and that `check --frozen` will fail, and `ds doctor`'s `ledger` row fails on it (bug 154).
- `ds sync` refused to replace a `.ds/foreign.tsv` that does not parse, though sync is what rewrites the file and every other error about it says to run sync. It now warns, replaces the file, and lists every cited block as new. A snapshot written by a newer docsync still stops sync, with the advice to upgrade (bug 155).
- An empty, truncated or hand-edited `.ds/ledger.tsv`, `refs.tsv`, `acks.tsv` or `foreign.tsv` was named with no way out, and the command that writes it failed on it too. The error now says what to do: restore it with `git restore .ds/<file>`; for the ledger, or delete it and run `ds scan`, which rebuilds it from the source; for refs and acks, what deleting it instead costs; for foreign.tsv, run `ds sync`. A file written by a newer docsync says to upgrade ds instead (bug 156).

## [0.1.8] - 2026-10-11

A release of the `ds` binary and the `cli` module (0.1.8), the library (0.1.6) and `ext/structured` (0.1.2); `ext/treesitter` and `ext/records/sqlite` are unchanged. Fixes GitHub issue 4 and bugs 136 to 143: copies `ds refresh` cannot write are reported instead of staying `stale`, and directives are read only where they are real.

### Changed

- SPEC "Reading directives" now says where each kind of directive is read, as a table. A link `[x](ds:…)` in a comment or in a string literal in code is a citation, because strings hold prose such as help text, errors and UI text; a whole-line directive is one only in a comment, never in a string, where it is fixture text; a link in bare code is still read. The reasons are in SPEC §36. Behaviour in code files is unchanged; the formats with no comment syntax and the YAML, TOML and HCL comments changed as listed under Fixed.

### Fixed

- Repo mode: a `ds:block` whose `lines=` range runs past the end of the block (or is not a range, such as `lines=abc` or `lines=5-3`) is now reported by `ds check` as `range`, an error in repo mode, with "adjust lines=" as the fix. It used to be reported as `stale` with "run `ds refresh`" as the fix, forever: refresh could not write that copy, said only "0 repo-mode copies rewritten", and `ds ack` did not clear it. A bad range is reported before a changed block, because no refresh can bring the copy up to date until the range fits. A block that shrinks under a citation that used to fit reports the same (bug 136, GitHub issue 4).
- `ds refresh` never skips a repo-mode copy silently. It prints `skipped <doc>:<line>: <reason>` for each copy it could not write and a `N repo-mode copies skipped` line, and `link only <doc>:<line>: <reason>` for a copy written with only its caption and link (a block over `max_lines`, an `at=` with no snapshot); `--dry-run` prints the same. The existing count lines are unchanged. The library has `System.FencesReport`, which returns the same notes as `CopyNote` values; `Fences` is unchanged (bug 136).
- Repo mode: a copy citing `env=` was rendered from the first def of the id rather than the one its environment names, so an `env=prod` copy could not be written and was reported `stale` forever. Refresh now resolves the def exactly as `check` does (bug 137).
- A `ds:` link inside a JSON, CSV or `go.sum` file (for example a note stored as a JSON string that describes how a repository cites its code) was read as a citation and reported `broken`. These formats have no comment syntax and no prose, so such a link is data; `check` and the editor extension now ignore it. A whole-line directive in them is still reported as damage (bug 139).
- A whole-line `ds:block` outside a comment was read as a citation in JSON, CSV and `go.sum`, and in files that take `#` or `//` comments but are read line by line (`.gitignore`, `.dockerignore`, `go.mod`, `go.work`, `.vue`, `.svelte`). It cites nothing there and is now reported as `directive is not inside a comment`, as a whole-line `ds:def` already was (bug 140).
- Build mode: a repo-mode copy already in a page (left from repo mode, or pasted) was compared with its block and reported `stale` with "run `ds refresh`" as the fix, but refresh only touched copies in repo mode. `ds refresh` now brings such copies up to date in build mode too, and names any it cannot write; it still adds none, and says nothing about copies when a page holds none (bug 141).
- A link-form directive inside a YAML, TOML or HCL comment (`# see [8081](ds:cfg?id=…)`) cited nothing: those tiers read only the comment form of a directive. A comment is the primary carrier, so it is now a citation there, as it already was in INI, shell and code comments. Text outside comments is read as before (bug 142).
- A `ds:def` written as a bare line outside a comment was silently ignored in INI, env, properties, HTML, Markdown, AsciiDoc and reStructuredText files; it is now read and reported as `directive is not inside a comment`, as the code tiers already did, so `ds repair` can comment it (bug 143).
- A block-position `ds:block` of a secret, which never renders, is reported as a `problem` naming a carrier that works (`ds:cfg` or `ds:chain`). In repo mode it used to be `stale` forever; in build mode it passed silently and rendered nothing (bug 138).

## [0.1.7] - 2026-10-05

A release of the `ds` binary and the `cli` module (0.1.7) and the library (0.1.5, which adds the `[update]` config key); the tier modules are unchanged. `ds` can now update itself.

### Added

- `ds update` updates `ds` and the `ds-resolve-*` plugins beside it to the newest release, in colour at a terminal: it prints the current version, checks, downloads the archive for the machine, verifies it against the release's `checksums.txt` before replacing anything, and says what changed. `--check` (or `--dry-run`) only reports, `--version vX.Y.Z` installs a named release (also to go back), `--force` reinstalls, and `--json` prints the result. A development build or a `go install` build is told how it is updated instead of being overwritten.
- A release build keeps itself current: at most once a day, before a command run at a terminal, it checks for a newer release (waiting at most two seconds), installs it and runs the command on it. It stays out of CI, `--json`, piped output, `ds doctor` and the `lsp` and `mcp` servers; a failed check is silent and a failed install is one warning, after which the command runs on the current version. Turn it down with `DS_UPDATE=notify` (only say a release exists) or `DS_UPDATE=off`, for one run with `--no-update`, or for a whole team with the new `[update] mode` key in `.ds/config.toml`; the strictest setting wins.
- The update settings show up where they are needed: the message before an automatic install names `DS_UPDATE=notify` and `DS_UPDATE=off`, the notify-mode notice says how to stop it, `ds update` ends with the mode in effect and what set it, `ds doctor` has an `update` row (mode, source, last check; `WARN` when a release is waiting), and `ds --help` now has an Environment section listing `DS_UPDATE`, `NO_COLOR` and `CI`.

## [0.1.6] - 2026-10-04

A release of the `ds` binary and the `cli` module (0.1.6) and the library (0.1.4); the tier modules are unchanged. Remote defs can now bind whole blocks (GitHub issue 3), and the VS Code extension works in a real editor.

### Added

- A remote def can bind a whole block without a directive in the target file. `pick=yaml:tasks.deploy` binds a Taskfile task (the key and everything under it), `pick=toml:server` a TOML table, and `pick=symbol:Manifest` a declaration in a code file, found and hashed exactly as `ds def file#Name` would. A change inside the block flags its citations; moving it within the file is reported as `moved`. JSON objects and HCL blocks already worked this way (bugs 132 and 133).
- `task vscode:try` opens a small demo repository in a VS Code window running the docsync extension from `editors/vscode`, with a cited value that has changed, so the code lens, hover, go-to-definition and `ds:` links can be tried without installing anything; `task vscode:package` builds the installable `.vsix`.

### Fixed

- `pick=yaml:` split a key at its first colon, so a namespaced Taskfile task such as `tasks.state:bootstrap` could not be picked, although `ds def Taskfile.yml#tasks.state:bootstrap` worked. The pick and the config tier now share one key-path grammar: a key ends at a colon followed by whitespace, and a segment holding a dot is quoted (`tasks."a.b"`) (bug 135).
- A pick whose value spans several lines said "use ds:block", which read as a fault in the citation even when it already was `ds:block`. It now says to pick the key, table, section or symbol that holds those lines (bug 134).
- The VS Code extension never started: VS Code's language client runs the server as `ds lsp --stdio`, and `ds lsp` rejected the flag and exited. `ds lsp` now accepts `--stdio`, and the extension no longer asks for it, so it also works with an older `ds` (bug 130).
- In VS Code, clicking a `[text](ds:cfg?id=…)` or `ds:block` link in markdown failed with "Unable to resolve resource". The extension now opens what it names: it reveals the block in its file and shows the id, location and current body (bug 131).

## [0.1.5] - 2026-10-01

A release of the `ds` binary and the `cli` module (0.1.5), the library (0.1.3), and the tier modules (`ext/structured` 0.1.1, `ext/treesitter` 0.1.2, `ext/records/sqlite` 0.1.1): 81 fixes from a sweep that ran every documented behaviour against the binary. Read Upgrading first.

### Changed

- `--resolve` now also needs `[resolve] enabled = true`, as `--run` needs `[run] enabled`; without it `ds` says so on stderr and contacts nothing. Add the key to a nightly job's config if it used `--resolve`.
- Config keys that were accepted and did nothing are refused when the config loads, naming the key: `notify.github_issues`, `[sources.*]`, `[workspace.id]` and `[workspace.env]`.
- `env.known` applies to every environment name: `env.default`, `[run.env.<name>]`, `--env` on `check`, `render` and `def`, and `env=` on defs and citations.
- `[id] suffix_length` and `suffix_alphabet` are checked when the config loads.
- Agent acks (MCP and `ds ack --agent`) require a delegate listed in `[owners]`; MCP acks are recorded under the client's name.
- `ds def`, `ds adopt` and `ds def --fix` derive an id's suffix from the repository, the file, the line and its content, so a dry run prints the id the real run writes.
- Rendered links are relative to the page, so links in `docs/` work on GitHub; `{rel}` joins `{file}` in `[check] permalink`. A repo-mode copy written with the old root-relative links is accepted as it is, and the next `ds refresh` rewrites it.
- The `ds check` text summary counts passing findings as `ok` instead of `none`, and prints the diff under each finding.
- A citation must carry its block's current label: one with a stale label is `broken` and names the id it meant (the spec said the suffix alone identified it).
- `<!-- ds:cfg -->` in block position is a scan problem, since render cannot show it.
- Reports `ds` writes (`check --json`, `audit --export`) are not scanned, so they create no phantom citations; the CI template from `ds init` writes its report to `$RUNNER_TEMP`.
- The scanner skips any checkout nested in the repository (a directory with its own `.git`: a worktree, a submodule, a cloned dependency), as the spec already said it did for submodules.

### Added

- `ds-resolve-env`, shipped in the release archives and install scripts: `source=env` hops are checked against the environment `ds` runs in.
- A `stale copy` finding: after a rotation, a copy that still holds the old value.
- A `run failed` finding for a `ds:run` that fails under `check --run`; a run not executed is `skipped` with the reason.
- `ds doctor` rows for the workspace, the reachability of its index, and each `resolve.providers` plugin.
- `ds init --agents` registers `ds mcp` with Cursor, VS Code and Gemini configs where they exist, and honours `agents.mcp` and `agents.session_hook`.
- The MCP `impact` tool takes `staged`; `ds why` lists citations from other repositories; `ds context --since <commit>` works.
- The GitHub action commits acks recorded under the `docs-acked` label to the pull request branch; the publish workflow template produces the JUnit report it publishes.
- The Docusaurus plugin gains `sourceUrl` and refuses the `remarkPlugins` position with a clear error.
- `scripts/e2e/determinism.sh`, `round-trips.sh`, `upgrade.sh`, `resolvers.sh`, `def-targets.sh`, `cli-commands.sh`, `classify-and-diff.sh`, `workspace-surfaces.sh`, and source-scanning tests that config keys take effect, that messages name real keys and commands, and that SPEC's findings table and library API match the code.

### Fixed

- Checking and diffs: a finding's diff comes from the stored body of the hash its citation was acked or first seen at, and `ds ack` stores the body it approves, so the diff is never the wrong old version or missing. A change checked without a prior scan is never classified `body` by default, so `stability=api` no longer passes a signature change; a changed one-line constant is `value`. `ds find`, `ds map`, `ds report --stalest` and same-line findings are ordered by place, not by random id suffix.
- `ds def`: it no longer writes a trailing directive into `.properties`, INI and `.env` values (where it became part of the value); `path#Name` finds every name a scan records (`Holder.Member`, Python constants and class attributes, TypeScript object paths, HCL and TOML tables, shell functions); `path:A-B` binds that range or refuses; a dotfile gets a label; a target on an existing directive returns that def instead of adding a second one.
- Directives: `.mts`, `.cts`, `.cjs`, `.pyi`, `.tfvars`, `.markdown` and `.env.*` take directives; a directive comment over several lines is read; a link-form directive with spaces is written `[text](<ds:…>)` and one markdown cannot read is reported instead of dropped; quoted link values lose their quotes; `span=` works in YAML, TOML and HCL; `type=` and ids are validated; two inline facts in one sentence, and two remote defs picking different values on one line, are separate blocks.
- Render, context and commands: `render --at` takes everything from that commit; `ds:block at=` renders its snapshot; `.txt` pages lose the bare directive line; `context` shows block-position citations and the same diff as `check`; `ds lsp` uses the client's workspace root; `github comment --dry-run` needs no token; `review --out` works without `--ai`; `undo --list` labels moved committed writes correctly; a renewed claim clears at once; `ack --from-commit` records `note=`; `refresh` with nothing to record writes nothing.
- Secrets, URLs and runs: 1Password addresses resolve through the shipped `ds-resolve-onepassword`; Vault addresses lose their `vault:` prefix; a signed-out `op` is `unverifiable`; a `local=true` def is checked where its file exists; `ds:run` honours `timeout=` and `expect=<status>` and requires a zero exit; `ds:url` honours `expect=`, and a link that gets no answer is `unverifiable` and never cached as dead.
- Cross-repo: `ds publish` commits a local git index; `stale_after_commits` and `index` take effect; another repository's citation says which repository and where to ack it; a git-hosted index is cloned by the first command that needs it; repo-mode copies of another repository's block carry its body and are not printed twice.
- A repo-mode copy whose code is all still in its block, only moved (a def added inside it, a `lines=` window shifted), is `stale` for `ds refresh`, not `tampered`.
- `cli.WithName` reaches `version`, remedies and doctor rows; the Hugo status partial lists only the current page's references; the spec's findings table, library API, scan-skip wording and `ds init` docs default match the code.

### Upgrading

Two changes may report once after upgrading. Repo-mode copies are accepted with their old links, so nothing is needed there; run `ds refresh` when convenient to make their links relative to the page. If a nightly job runs `ds check --resolve`, add `[resolve] enabled = true` to `.ds/config.toml`, or it will check nothing.

## [0.1.4] - 2026-10-01

A release of the `ds` binary and the `cli` module (0.1.4), the library (0.1.2) and the tree-sitter tier (0.1.1). Read Upgrading before you scan with it: Go blocks containing strings report once.

### Changed

- docsync is now licensed under the Apache License 2.0 instead of the GNU AGPL v3.0, for every module, the VS Code client and the Docusaurus plugin. Releases up to and including ds 0.1.3, cli 0.1.3 and the library 0.1.1 remain available under the AGPL terms they were published with.

### Fixed

- In Go, the text inside a string literal was not part of a block's hash: changing `errors.New("account locked")` to `"account suspended"`, a URL, a query or a flag name inside a function never flagged the sentences citing it (bug 22). Go's grammar gives a string no node for its text, and the hash was built from the parse tree's leaves. Text that no child node covers is now hashed with its node. Only Go interpreted strings (`"…"`) were affected; raw strings, runes, and strings in TypeScript, JavaScript, Python and SQL already hashed their text, and their hashes do not change. The extraction rule stays at 1. See Upgrading.
- The extraction cache is now keyed on the `ds` build as well as the rule, prefix, tiers and line limit. Keyed on the rule alone, an upgrade that fixes what a hash covers without changing the rule kept serving unchanged files their old hashes until `ds check --full`, so the fix appeared to apply only to files someone had edited. Each new build re-extracts once.
- `policy.require_doc` and the unmarked view of `ds report` did nothing for Go, TypeScript, TSX, JavaScript, Python or SQL files: they only looked at files the heuristic code tier had read, and the standard `ds` reads those languages with their tree-sitter grammars. A file now counts by its extension, whichever tier read it.
- `ds github comment`: the closing fence of each block diff was written on the diff's last line, so the code block never closed and everything after it in the comment rendered as code.

### Upgrading

After upgrading, a Go block whose code contains a `"…"` string has a new hash although its code did not change, so `ds check` reports each citation of it once, as a change. Re-ack those after confirming the code really is unchanged. A coding agent can do it with this prompt:

```text
docsync was upgraded, and its hash now includes the text inside Go string
literals. Citations of Go blocks that contain a "..." string may be reported
once even though their code did not change. Clear only those, and nothing else:

1. Run `ds scan`, then `ds check --json`. Work only on findings whose block
   file ends in .go.
2. For each one, find when that citation was last acked: `ds audit --id <id>`
   prints one line per ack, starting with its time. Take the commit the
   repository was at then: `git log -1 --before=<time> --format=%H`. If the id
   was never acked, or that prints nothing, use the last commit that changed
   .ds/refs.tsv. Compare the
   block's lines at that commit with the working tree: `ds locate <id>` gives
   the file and line range, and `git diff <commit> -- <file>` the changes.
3. If those lines did not change, the finding is the upgrade. Read the citing
   sentence once to be sure it is still true, then run
   `ds ack <id> --doc <doc> --line <line> --note "re-ack after the Go string hashing fix; code unchanged"`.
4. If the lines did change, this is a real finding. Do not ack it: fix the
   sentence, or report it, as you would any other.
5. Run `ds check` again and report what you acked and what you left.
```

## [0.1.3] - 2026-10-01

A release of the `ds` binary and the `cli` module (0.1.3), and of the library (0.1.1), which adds `run.shell` to the config. The end-to-end matrices now run on Linux and on Windows under Git Bash as well as on macOS.

### Added

- `[run] shell` names the shell that `ds:run` commands and the `[review]` command run under (default `sh`).

### Fixed

- When the shell is not on PATH, `ds check --run` and `ds review --ai` now stop with an error naming the shell and the `[run] shell` key. Before, every command was recorded as a failed run with no output, which on a Windows machine without Git for Windows read as the runbook being broken.
- On Windows, a `ds check` running beside a `ds scan` could fail, or make the scan fail, because Windows refuses to replace a file another process has open at that instant. Reads and writes under `.ds/` now wait that out.
- A `ds:run file=` script is handed to the shell as an argument of its own instead of inside a quoted command line.

## [0.1.2] - 2026-09-30

A release of the `ds` binary and the `cli` module, after the first run of docsync on Windows.

### Added

- A `ds` build for Windows on ARM64 (`ds_v0.1.2_windows_arm64.zip`), installed by `install.ps1`.
- `.github/workflows/windows.yml` and `scripts/windows-smoke.ps1`: every module's tests, a build from source, and the published release, run on Windows amd64 and ARM64. Manual trigger.

### Fixed

- On Windows, a rooted path with no drive letter (`/etc/hosts`, `\etc\hosts`) was accepted as a path inside the repository, and `ds:run file="/etc/hosts"` was not refused. A path argument is now taken from the root, and `file=` is judged by its text on every platform: a leading slash of either kind, or a drive, is refused.
- On Windows, a file sitting where `.ds/blocks` or `.ds/ledger` should be was read as an empty store instead of an error.

## [0.1.1] - 2026-09-30

A release of the `ds` binary and the `cli` module; the library and the tier modules stay at 0.1.0.

### Changed

- The `ds` release archives carry the five secret-resolver plugins (`ds-resolve-aws`, `ds-resolve-gcp`, `ds-resolve-github`, `ds-resolve-onepassword`, `ds-resolve-vault`) beside `ds`, and `install.sh` / `install.ps1` install them with it. In 0.1.0 they could only be built with `go install`, so `ds check --resolve` needed a Go toolchain.

## [0.1.0] - 2026-09-30

The first release: the root library `github.com/ubgo/docsync`, the tier modules `ext/structured`, `ext/treesitter` and `ext/records/sqlite`, the `cli` module, and the `ds` binary for darwin/arm64, linux/amd64, linux/arm64 and windows/amd64, installable with `install.sh` / `install.ps1` or `go install`. `ds` carries the tree-sitter tier and is built with cgo, so there is no prebuilt Intel Mac binary; `go install github.com/ubgo/docsync/cli/cmd/ds@v0.1.0` with a C compiler covers it. The five secret-resolver plugins install with `go install` as well.

### Added

- `install.sh` (macOS, Linux) and `install.ps1` (Windows): download the newest `ds` release for the machine, verify it against the release's `checksums.txt`, and install it. Generated by `volt gen install cli/cmd/ds`.
- `ds version` reports the release version a release build stamps (`-X github.com/ubgo/docsync/cli.releaseVersion=…`), instead of the pseudo-version the toolchain records for a build from a checkout.
- A spec-promise gate: every sentence in `docs/SPEC.md` saying "never", "always", "refuses", "must not", "deterministic" or "hard error" is listed in `testdata/promises.txt`, and each testable one is pinned by a test naming it (`promise:<id>`). `task` fails on an unlisted promise, a listed one reworded, or one with no test.
- The root library, the `ds` CLI, and the structured (YAML, TOML, HCL), syntax (tree-sitter: Go, TypeScript, TSX, JavaScript, Python, SQL) and document (Markdown, HTML, AsciiDoc, reStructuredText) tiers.
- An MCP server (`ds mcp`) and a language server (`ds lsp`), with a VS Code client.
- A GitHub Action and workflows, pre-commit hooks, a Docusaurus plugin, and a Hugo module.
- Workspaces: citations across repositories through a published index, with a committed snapshot so checks are reproducible offline.
- Sentence-level acks: a cited sentence rewritten since its ack is reported, with the old and new wording. Every ack records the extraction rule it was made under (rule 1). An ack made under another rule still holds when its sentence is unchanged; only when both the rule and the wording differ is it reported, once, as recorded under another rule rather than as a rewrite.
- `--dry-run` for `ack` and `publish`; root discovery from any subdirectory.
- `task perf`, measuring the performance targets on a generated 100,000-file repository.
- Group entries and body members are defs in their own right: an entry of `const ( … )`, `var ( … )` or `type ( … )`, a struct field, an interface method, an import, a TypeScript interface property, enum member or object-literal property (`server.port`). Each binds its own line and is found by `path#Name`.
- `ds repair`: finds directives an older build wrote as bare lines into files that cannot hold one, comments them, or deletes them where the format has no comment syntax. Prints by default; `--apply` writes, and `ds undo` reverses it byte for byte, deletions included.
- `ds version` and `ds --version`: the commit a binary was built from and whether that checkout was dirty.
- Go module and workspace files (`go.mod`, `go.work`) and Pkl take `//` comments.

### Changed

- The extraction cache skips reading files whose size and modification time are unchanged; `check --full` still reads every file.
- `ds init` and the shipped GitHub workflows trigger manually. Their automatic triggers are in each file's header, to paste back where Actions minutes are not metered.
- `ds adopt` resolves a relative link against the page holding it, then the repository root, and leaves a heading link into another page alone.
- An id minted for a block the lookup cannot name takes the scanning tier's name (`server-port-…`) rather than the file's.

### Security

- The fork guard on `check --run` and `check --resolve` failed open: a deleted fork, a pull request whose head repository was missing, or an event file that could not be read or parsed was treated as not a fork, so committed commands ran. It now fails closed, and `review --ai`, which runs the committed `[review]` command and had no guard, has the same one.
- A secret's value is never shown. `secret=true` on a line holding a real value, or any line in a `[secret] paths` file, was printed by `render`, `facts`, `context`, `read`, `blame`, `triage`, `review`, `export hugo`, the MCP `read`, `facts`, `context` and `check` tools, and the change diff in `check --json` — sixteen paths in all. Only an address (`${{ secrets.X }}`, `op://…`, an AWS or GCP secret resource, a `vault:` path) is shown now; everything else is withheld with its hash kept, so a rotated secret is still reported.

### Fixed

- The pre-commit hooks file moved to the repository root. Under `integrations/pre-commit/`, the documented `repo: https://github.com/ubgo/docsync` entry could not find it, since pre-commit reads it only at the root.
- `ds def` and `ds adopt` refuse to mint a def in a file under `[scan] generated`, naming the file; the spec promised this, but both wrote the directive, and the next code generation erased it while every sentence citing it stayed. An id already in such a file is still returned.
- The spec said the `whitespace` class is never reported; a re-indent is silent only where the syntax tier hashes the token stream (Go and the other tree-sitter languages). In a file with no grammar, indentation is content and a re-indent is a body change. The spec now says so.
- A ledger or refs file recorded under a newer extraction rule was compared silently: unchanged blocks reported drift, and `ds scan` rewrote the files under the older rule. Every command now refuses it, naming the file and both rules, and `doctor` reports `FAIL`. An older rule is a warning instead, since that is the upgrade path. Repositories that ran a pre-release build hold `extract=2` to `4` for what is now rule 1; setting `extract=1` on the first line of `.ds/ledger.tsv` and `.ds/refs.tsv` and running `ds scan` fixes them.
- `ds doctor` exits non-zero when any row is `FAIL`; it exited 0 even with a ledger it could not read.
- A duplicated id's remedy names `ds def --fix` instead of the generic "fix the directive".
- JSON-RPC responses with no result now carry `"result": null`, as the protocol requires.
- A change made since the last scan is diffed against its previous body as the scan produced it, not the raw lines of the old file: a config value changed from 443 to 8443 is shown as `-443 / +8443`, not as the whole old line with its directive comment against the new value.
- A directive is never written into a file that cannot hold one. `ds def` and `ds adopt` used to insert it bare into any type they did not recognise, which broke a Go workspace's build and would have left JSON unparseable; they now refuse, name the file type, and change nothing. `ds scan` reports a bare directive already sitting in such a file.
- A directive is never written where it would not bind: the edit is checked in memory with the scanning tier first, so `--dry-run` predicts a refusal instead of a later scan finding it.
- A directive above a grouped constant bound the next top-level declaration instead (bug 18), and a directive above any construct a grammar did not recognise did the same. It now binds the declaration below it or reports.
- Two ids bound to the same block are reported.
- An unknown `stability=` is reported instead of silently becoming `stable`.
- A typed standalone Go constant or variable (`const X T = v`) can be found by name (bug 19).
- A YAML key containing a colon, such as a Taskfile task `wfsys:up`, can be addressed.
- An ack from another extraction rule no longer asks for its unchanged sentence to be re-read (bug 17).
- The extraction cache is keyed on the directive prefix and the extractor tiers as well as the rule, so changing either is never served stale results.

<!-- Release process: move the [Unreleased] entries under a new version heading, date it (## [1.2.0] - YYYY-MM-DD), tag the release, and update the link references below. -->

[Unreleased]: https://github.com/ubgo/docsync/commits/main
