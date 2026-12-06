# Field findings, 2026-12-06: writing a product's guides in repo mode

Context: `ds` v0.1.10 was used to write the user guides of a product whose schema and settings are JSONC files, with `[include] mode = "repo"` so the guides read on github.com with their code copied in, and with the guides written in a `git worktree` beside the main checkout. Everything below was reproduced on a scratch repository; the product itself is not named.

## Status

Every finding below is fixed in 0.1.11 and pinned by a case in `scripts/e2e/field-findings.sh` (D1 to D6) that runs against the built binary. Those cases fail 13 of their 14 checks on v0.1.10 (the one that passes is that the check passes once `ds refresh` has run), which is how it is known they test what they claim.

| # | Finding | Fixed by |
|---|---|---|
| D1 | a `// ds:def` in a `.jsonc` file is not a def | `.jsonc` and `.json5` are read by a new `jsonc` tier: a def binds the JSON value below it, a member by its key path (bug 164) |
| D2 | copies of `.jsonc`, `.ndjson` and `.txt` files get a bare fence | fence languages `jsonc`, `json5`, `json` and `text` (bug 165) |
| D3 | a repo-mode citation whose copy was never written passes `ds check` | it is `stale`, with `run ds refresh` as the fix (bug 166) |
| D4 | the caption of a `lines=` copy names the whole block | it names and links the lines shown (bug 167) |
| D5 | a caption link into a markdown file has no working line anchor on github.com | links into rendered files carry `?plain=1` (bug 168) |
| D6 | a worktree and the main checkout write different repository names into `.ds/*.tsv` | a repository with no remote is named by its main working tree (bug 169) |

## D1. A `ds:def` in a `.jsonc` file is silently not a def

JSONC allows `//` and `/* */` comments, but docsync had no comment style for `.jsonc` (nor for `.json5`), so the file fell to the text tier, where only a bare line is a directive. A `// ds:def id=…` line was neither a def nor a problem: the scan said nothing, and every citation of the id was `broken … is not defined`. `ds def file.jsonc:N` could not help either.

```sh
printf '// ds:def id=table-k3m4n5p6\n{\n  // a comment JSONC allows\n  "port": 8081\n}\n' > cfg/app.jsonc
printf '# Doc\n\n<!-- ds:block id=table-k3m4n5p6 -->\n' > docs/a.md
ds scan; ds check    # broken: table-k3m4n5p6 is not defined
```

Workaround: every region a guide shows was bound with a remote def (`file=cfg/app.jsonc pick=file`), so it could only be cited whole or by line numbers (`lines=`), and a key that moved was not followed.

## D2. Copies of JSONC, JSON lines and text files have no fence language

A repo-mode copy of a `.jsonc`, `.ndjson` or `.txt` file was written in a bare fence, so github.com showed it without highlighting.

## D3. A repo-mode citation whose copy was never written passes the check

With `mode = "repo"`, a block-position `<!-- ds:block id=… -->` that `ds refresh` had not filled yet (the writer forgot to run it) was reported `ok`, so the gate passed while github.com showed no code under the citation at all.

```sh
perl -pi -e 's/^mode = "build"/mode = "repo"/' .ds/config.toml
printf '#!/bin/sh\n\n# ds:def id=hello-k3m4n5p6\necho hello\n' > src/run.sh
printf '# Doc\n\n<!-- ds:block id=hello-k3m4n5p6 -->\n' > docs/a.md
ds scan; ds check    # 1 ok, exit 0
```

Workaround: the product's own docs gate failed a block-position citation with no copy under it.

## D4. The caption of a `lines=` copy names the whole block

A `<!-- ds:block … lines=24-36 -->` of a `pick=file` def wrote lines 24 to 36 into the copy, under the caption `receiver.py · examples/receiver.py:1-42` linking `#L1-L42`.

## D5. A caption link into a markdown file has no working line anchor

A copy of a block defined in a `.md` file linked `report.md#L1-L14`. github.com renders markdown, so line anchors exist only in the plain view (`report.md?plain=1#L1-L14`), and the link opened the top of the rendered page. Workaround: the example's markdown input was saved as a `.txt` file.

## D6. Ledger headers name the checkout folder

With no remote, every scan wrote `repo=<directory name>` into the headers of `.ds/ledger.tsv`, `refs.tsv` and `acks.tsv`, and into every row, so the same repository scanned from a worktree and from its main checkout produced a diff of three committed files over nothing.
