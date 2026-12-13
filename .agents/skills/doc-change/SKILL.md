---
name: doc-change
description: Change any document in this repository and update every related document found by the traceability graph. Use for every edit to docs, ADRs, specs in Markdown, tasks or skills.
---

# Change a document with traceability

## Steps

1. Make the requested change in the target document.
2. List affected documents:
   `make trace-impact FILES="<changed file> [<other changed files>]"`
   - `AFFECTED` lines: documents that reference an ID defined or changed in your file, or declare it in `trace.depends_on`. Each must be checked.
   - `LINKS TO` lines: documents that only link to your file. Check them when the change alters what the link promises (a renamed section, a removed rule).
3. Open each affected document and decide:
   - **Needs change**: the statement there is now wrong or incomplete. Edit it in the same commit.
   - **No change**: the reference is still true. Record it in the commit message as `Trace-Reviewed: <path>`.
4. For a pure rename (same meaning, new name, for example a tool replaced by another), change every occurrence in all affected documents in one commit.
5. If a new ID is introduced (FR, NFR, UI, EC, ADR, risk), define it once as the first cell of a table row (or the heading for ADRs and tasks). Never define an ID in two files.
6. If a document depends on another without sharing an ID, declare it in frontmatter:

   ```yaml
   ---
   trace:
     depends_on: [adr/0009-blob-storage-modes.md]
   ---
   ```

7. Regenerate and check:
   `make trace-matrix && make trace-check`
8. Commit the change, the affected documents and `docs/traceability.md` together. Add `Trace-Reviewed:` lines for documents checked but not changed. CI (`.github/workflows/trace.yml`) fails if an affected document is neither changed nor listed.

## Output
- One commit containing the change, all required follow-up edits, the regenerated matrix and the review trailers.
