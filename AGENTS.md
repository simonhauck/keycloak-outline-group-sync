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

## Issues and pull requests

- A PR that finishes an issue has `Closes #123` in its description, so merging it
  closes the issue. If more PRs follow, write `Part of #123`; only the last one
  closes it. Across repos, use `Closes owner/repo#123`.
- Split larger work into real sub-issues (`gh issue create --parent 123`, or
  `gh issue edit 123 --add-sub-issue 124` for an existing one) instead of a task
  list in the parent. For an issue in another repo, use its full URL.
- A parent issue closes with its last sub-issue. GitHub does not do this by itself:
  the PR for the last open sub-issue also gets `Closes #<parent>`. If the last one
  is closed without a PR, close the parent by hand.
- Every change goes through a PR, including small ones: releases and the changelog
  are built from the PR titles, which must follow Conventional Commits.

## Agent skills

### Issue tracker

Issues and specs live as GitHub issues, operated via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical role labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.