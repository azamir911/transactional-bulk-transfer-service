# AI Usage

Qonto explicitly encourages using AI during the test, but expects candidates to explain how it was used, challenged, and where its output was rejected or modified.

I used AI assistance during this project to help plan the implementation, generate first drafts of some code and tests, and review the solution for missing cases. I treated the output as suggestions, not as an authority: the final design choices, review decisions, and acceptance of changes stayed with me.

## Human Decisions Retained

- Use integer cents for all money storage and processing.
- Avoid floats entirely for monetary values.
- Use PostgreSQL as the runtime persistence layer instead of relying on SQLite fixture assets.
- Process one bulk request in one database transaction to preserve all-or-nothing semantics.
- Implement idempotency with a canonical hash of the normalized command.
- Use the Go standard library HTTP server instead of adding a web framework.
- Add concurrency tests for same-key retries and different-key account races.
- Add an end-to-end smoke-style check of the API behavior during development, in addition to focused package tests.

## Prompt Categories

Examples of prompts and prompt categories I used:

- Asking for an implementation plan for validating and processing a Qonto bulk transfer request.
- Asking how to structure package boundaries between money parsing, transfer validation, persistence, and HTTP handling.
- Asking for edge cases around decimal amount parsing without floats.
- Asking for idempotency behavior and failure-mode analysis.
- Asking for test ideas covering validation, insufficient funds, replay, idempotency conflict, and concurrent requests.
- Asking for review of untracked diffs before committing, to catch accidental or unrelated changes.

## Concrete Prompt Examples

The prompts were iterative, and I reviewed the outputs before accepting or adapting any suggestion. Examples included:

- "Review this design specifically for race conditions across multiple load-balanced instances. Assume PostgreSQL, process crashes at any point, and do not rely on application-level mutexes."
- "Design edge-case tests for parsing positive EUR amount strings into integer cents without floats. Cover malformed decimals and int64 overflow."
- "Challenge this idempotency design. Analyze crashes before commit, crashes after commit before HTTP response, concurrent retries with the same key, and the same key reused with a different payload."
- "Review this diff adversarially for missing concurrency, request-decoding, body-size, and replay tests. Do not change code; report gaps first."

## How AI Output Was Challenged

Several AI suggestions or assumptions were checked against the exercise requirements and the repository state:

- Corrected assumptions about SQLite assets and kept runtime behavior on PostgreSQL.
- Added missing idempotency tests instead of assuming the first implementation was enough.
- Added concurrency tests for same idempotency key retries and different keys racing on the same account.
- Added a body size test for the HTTP layer.
- Reviewed untracked diffs before commit to ensure only intended project files were included.

The AI helped accelerate exploration and review, but I did not rely on it to define correctness. I cross-checked generated ideas against the schema, tests, and the all-or-nothing requirement, then adjusted the implementation where the suggestions were incomplete or too generic.
