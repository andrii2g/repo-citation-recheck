# repo-citation-recheck

Verify that a code quote appears at the cited lines in its original Git commit, then find the same quote at the same file path in a target commit. The CLI uses the Go standard library and the installed Git executable to read committed files and write a standalone HTML report.

## Run the demo

Install Go 1.22 or later and Git. Run these commands from the repository root. Choose a fresh output path if `demo` already exists.

```sh
go run ./examples/fixture --out ./demo
go run . --repo ./demo/repo --target HEAD --citations ./demo/citations.json --out ./demo/proof.html
```

Open `demo/proof.html` in a browser. The fixture has two commits and generates the same [proof](examples/proof.html) checked in here.

| Result | What the fixture shows |
| --- | --- |
| Still matches | The quote is still at line 2. |
| Moved | The exact quote shifted from lines 5–6 to lines 9–10. |
| Changed | The original quote verifies, but the target file no longer contains it. |
| Invalid original | The cited lines contain different text. The target search is skipped even though the quote appears in the target. |

## Check your own citations

Supply a JSON array of records like this one. A codebase RAG agent can save these fields when it generates a citation and recheck the same records against a later commit. Use the full commit ID to pin the evidence to its original revision.

```json
[
  {
    "id": "retry-policy",
    "commit": "c7a33f604cd5bacb5fbcdd645df1d328c7016dce",
    "path": "policy.txt",
    "start_line": 5,
    "end_line": 6,
    "quote": "retry.initial_ms=100\nretry.max_attempts=3"
  }
]
```

- Use a unique `id`, a repository-relative path with forward slashes, and a 1-based inclusive line range. Quotes match consecutive whole lines in UTF-8 text. LF and CRLF are equivalent. Case, indentation, and trailing spaces are significant.
- Pass a commit, branch, or tag to `--target`. The CLI records the resolved target commit in the report. If the quote matches at its original range, the result is **Still matches**. Otherwise, the report lists every exact match in the target file. If there are none or the target path is missing, the report explains the **Changed** result.
- `--repo` defaults to the current directory and `--out` defaults to `proof.html`. The CLI succeeds when it writes a report, including reports with **Changed** or **Invalid original** results. Invalid target revisions, malformed input, and Git or filesystem failures return a nonzero exit code.

Run `go test ./...` to regenerate the fixture during testing and verify all four outcomes and the checked-in proof.
