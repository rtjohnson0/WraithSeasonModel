# Protected state publishing: incident runbook

## GH013 / GH006
A permanent rules rejection is not a transient network error. Do not retry repeatedly, force push, or disable branch protection. The generated-state artifacts are recovery evidence, not proof of publication.

1. Identify the failed workflow run, job, commit, and target branch. Check the full rule violation message and the workflow's actual push authentication (not the git commit author).
2. Verify the actor against the repository ruleset bypass list. Prefer a dedicated, least-privilege publishing identity restricted to this repository; never add a general contributor role or unrelated integration. An always-bypass actor can bypass the whole ruleset, not just the push restriction. Review that scope before approving it.
3. Check the artifact retention deadline and save the relevant generated-state artifact. Never publish raw private inputs or credentials.
4. Re-run the correct workflow after authorization is repaired, using fresh inputs when required. Confirm the sync step and downstream deployment succeed; compare the published board timestamp with the expected run, not just the workflow conclusion.
5. If recovery is still blocked, retain artifacts and escalate. A skipped deploy or a successful research check is not a successful publication.

## Development gate migration
The existing research check is path-filtered. Do not remove it until the universal PR validation job has run successfully and is configured as a required check. Enable up-to-date branch enforcement only after evaluating contention from generated-state commits; do not weaken protections just to clear a failing job.

## Longer-term isolation
Prefer a separate data publishing branch or artifact-backed deployment, after verifying that all consumers read the new location. Keep source changes subject to PR checks. Do not migrate production data paths without a replay and rollback plan.
