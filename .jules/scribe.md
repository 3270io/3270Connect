# Scribe Journal — 3270Connect

## 2026-12-22 - A tightened upload check reached the code and tests but not the docs
Learning: The README listed only the `overrideOutputFilePath` check, so a workflow that runs with `-config` but is refused by the console's upload (absolute `OutputFilePath` or `InputFilePath`) looked like a bug.
Impact: Input hardening changes what a previously working workflow may contain, and the person hitting it has no page that says why.
Action: When a handler gains a new refusal, document it where that input is described (`docs/dashboard.md`), not only in the README's security list.
