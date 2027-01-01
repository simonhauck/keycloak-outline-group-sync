## Temporary content

Files describe the current state, as if it had always been this way. Keep a
comment or paragraph only if it still helps a reader a year after the merge.

- Migration, cutover and rollback steps, before/after comparisons and test
  results go into the pull request description. If the work continues after the
  merge, they go into an issue.
- Code that is needed only for a while (`moved` and `removed` blocks, shims,
  compatibility flags) gets one line: `TEMPORARY(#123): delete after <condition>`.
  Open that issue in the same change; it holds the details and the cleanup.
- Lasting reasons, procedures that are repeated, ADRs and upgrade guides for
  other users stay in the repo.

Before committing, reread every comment and Markdown line you added and move
what fails this test.

## Agent skills

### Issue tracker

Issues and specs live as GitHub issues, operated via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical role labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.