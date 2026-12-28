# Review viewer enhancements

Start the local viewer with `ocr viewer`. On Windows, the npm launcher is `ocr.cmd`.

## Shared settings

Keep the same service account, `OCR_HOME` and environment across upgrades and restarts. Single and joint reviews use the same settings.

- A saved viewer default takes priority. Otherwise, **Server default** follows the CLI order of `config.json`, OCR environment variables, Claude Code environment variables and supported shell profiles. Settings shows the model, protocol, host and authentication status without running credential commands or checking credentials online. Live catalog selection happens at review time.
- If the server can already fetch your repositories, leave the Git credentials blank. Expand **Projects available for review** to check existing repositories and their checkout paths.
- Saving viewer settings does not copy server keys, historical repositories or discovered paths into `viewer-settings.json`. Refresh after editing the server config file. Restart the viewer after changing its environment.

Open **Settings** in the workbench. On the first visit the viewer creates an admin token. Read it on the server with `cat "${OCR_HOME:-$HOME/.opencodereview}/viewer-admin.key"` as the account running the viewer. If you configured `OCR_VIEWER_ADMIN_TOKEN` before startup, use that value instead. Enter the token to save changes.

- Open **Add model** and enter the gateway URL, protocol, model ID and API key together. Chat Completions and Responses accept a base URL such as `https://gateway.example.com/v1`. For Anthropic Messages, use a URL such as `https://gateway.example.com/v1/messages`. Clearing the gateway restores the server defaults.
- Set a Git base URL such as `https://git.example.com/team`. Enter one repository per line as a full URL or a relative path such as `web.git`. Keep credentials out of URLs. The optional Git username and password or read-only access token apply only within the HTTP(S) scheme, host, port and base path. SSH uses the server's existing configuration.
- Specify an absolute checkout directory on the server, such as `/srv/ocr/repos`. The default is `repos` under the viewer data directory. Each new project gets its own subdirectory. Historical and queued checkouts keep their original paths.

### Switching models and rotating credentials

- Save a separate profile for each gateway and model. Use a profile name to distinguish duplicate model IDs. Existing single-gateway viewer settings load automatically. If the server already has a default, select **Set the new model as the default** to switch. Otherwise, the first profile becomes the default.
- Set **Default review model** to a saved profile or **Server default**. For a one-off change, use **Model for this review** on **Submit review**. This works for single and joint reviews. The task list shows the selected profile. Direct CLI reviews keep their existing configuration.
- Queued tasks keep their chosen profile and checkout directory when the default changes. Rotating a key affects tasks that have yet to start. Running tasks keep their credentials. Changing the model ID, protocol or URL, or deleting the profile, requires resubmitting queued tasks that used the previous profile.
- Expand a saved profile to replace its API key. Leave secret fields empty to retain them or use the removal checkboxes to clear them. Re-enter the corresponding secret when changing an endpoint or Git username. Removing the default profile restores the server default unless another profile is selected.
- Under **Change admin token**, enter the current token and the new token twice. Use at least 16 characters. The change takes effect immediately. For an environment-managed token, update `OCR_VIEWER_ADMIN_TOKEN` on the server and restart the viewer.

Secrets are stored in plaintext in `viewer-settings.json` under the data directory, created with mode `0600` on Linux. Restrict access to that directory and its backups. The token protects settings changes only. Anyone with workbench access can view project metadata and submit reviews using shared credentials. Use localhost or an authenticated HTTPS proxy.

## Joint review across projects

For a change spanning `web`, `orders` and `billing`, push the same feature branch to each remote, then open **Submit review**.

1. Enter the review branch (for example, `feature/order`) and base branch (`main`) once.
2. Select the projects. The list includes shared repositories, previous submissions and Git repositories under the configured checkout directory. You can also open **Add Git repositories** and paste one URL per line, including alongside existing selections.
3. Choose **Queue review**. The submitter and additional instructions are optional for joint reviews. For example, ask the reviewer to check that the order form, API and billing event use the same currency units.
4. Open the single result session from the task list. Findings use paths such as `web/src/order.ts` and `orders/src/OrderController.java`.

Each repository needs both remote branches, a distinct project name and its own checkout directory. A failed fetch or missing merge base stops the joint review. Correct the issue and resubmit the task. Unpushed edits are excluded and existing checkouts stay on their current branches.

The viewer combines each project's merge base and review tip into two snapshots in a temporary Git repository. The reviewer can read across projects to check API and event contracts, even when a large change is split into several review groups. The viewer keeps one session and removes the temporary repository after the run. Session resume remains available for single-project reviews only.

The repository list distinguishes joint runs by project count and a short ID, with project names underneath. Hover over the title for the original encoded path. Search accepts project names, IDs and encoded paths. Existing links still work.

### Last modified by

Joint reviews run `git blame` in each original repository at the frozen review commit. Removed lines use the project's merge base. Findings spanning multiple commits show each contiguous range with its Git author and email. This helps route findings and does not establish who introduced a defect.

Missing revisions or incomplete history yield an unavailable result. Resubmit old reviews showing `OCR <ocr@localhost>` to obtain the original authors. Stored reports remain unchanged.

### Business call chains

The report and each flow start collapsed, including issues and unverified flows. Select the summary to see the list, then select a flow to inspect its evidence. The status and counts remain visible when collapsed.

New joint reviews request both Chinese and English for names, conclusions, actions, checks and follow-up steps. The viewer and standalone HTML use the selected language. Paths, code excerpts, contract identifiers and search terms keep their original text. For older single-language fields, the viewer uses an installed browser translation pack when available, otherwise it shows the original. Resubmit to generate both languages.

The task list shows the model recorded in the session. Queued tasks show the server model available at submission. Historical tasks keep their original label when the session has no model information.

Deleted files count separately under their original paths. To resolve an unverified flow, a validated cross-project trace must retain the same flow name, covered files and original source locations. Task details identify remaining gaps. Select **View call chain report** to inspect the evidence in the session.

Even when every changed file has a citation, each unverified flow needs follow-up. To finish a group with an unresolved flow, the reviewer must search the target snapshot across all selected projects for a cited identifier, inspect the result and record the remaining gap and next step. Repeated traces with the same name, status, covered files, ordered locations and contract identifiers count once.

- **Missing source evidence** — supply the entry point, route mapping or business context.
- **External implementation missing** — include the relevant service repository when resubmitting.
- **Runtime verification needed** — check deployment settings, gateway routing or actual message delivery.

These flows remain unverified. Old or interrupted reviews without a follow-up show **Unclassified**. Upgrading leaves the original sessions in place. Choose **Resubmit** to run the new checks.

Selecting multiple projects automatically enables evidence checks, even with custom prompts. Single-project reviews keep their existing workflow. Before submitting findings or finishing a file group, the reviewer must record the affected flows and cite changes in every selected file that has a nonblank changed line. Files with only renames, permission changes or blank line edits remain uncovered in the report without blocking findings on other files. The viewer checks source paths, line numbers and quotes against the target or previous snapshot. Verified cross-project steps need a shared contract identifier in adjacent quotes.

Each flow covers contracts, field propagation, state, persistence, failures, idempotency, events and compatibility. Open **Business call chains** in the session to inspect the evidence and gaps. File review and flow verification have separate statuses. When file review finishes with source coverage for every selected file and project and a cross-project trace, the task shows **Completed** even if some flows still need verification. **Flows pending verification** shows how many. Findings remain available. Check the outstanding flows before relying on cross-service behavior. Missing projects, missing file evidence, no cross-project trace, invalid records and unfinished reviews still prevent completion. Upgrading rechecks recognized historical notices without rerunning the review or clearing failures, timeouts or cancellations.

Joint findings include Simplified Chinese and English versions of the same report, including impact, suggested fixes, verification and pending questions. Switching languages preserves IDs and marks. Older findings use installed on-device translation when available and otherwise retain the original prose.

Success indicates evidence coverage. Defects can still be present. Excluded files are outside the coverage count. Static checks cannot establish every runtime path or replace integration tests.

## Markdown reports

Use **Markdown** in the sessions list or **Export Markdown** on a session page.
The download includes session metadata, coverage, token counts, every persisted
finding, full paths, line ranges, original code and suggested changes. Browser
filters and local Fixed/Ignored marks do not change the report. LLM conversation
payloads are excluded.

The CLI defaults to HTML for compatibility:

```powershell
ocr.cmd session export --format md -o review.md
ocr.cmd session export <session-id> --format md -o review.md
```

## Compare sessions

Choose **Before** and **After** above the sessions table, then **Compare sessions**.
The per-row Compare link still compares against the next older session.
The page uses the same matching engine as `ocr.cmd session compare`:

- **New**: findings detected only in the after session.
- **Persisting**: findings detected in both sessions (not fixed).
- **Resolved**: previous findings no longer detected in re-reviewed files.
- **Not reviewed**: files without a successful after verdict; fix status is unknown.

Persisting and new findings show deterministic recommendations: **Fix first** for
critical/high severity or security; **Recommended fix** for medium severity, bugs
or performance; otherwise **Review and schedule**. The overview counts persisting
findings in the first two recommendation levels and displays coverage and run metadata.

Matching uses path, category and original code, falling back to finding text.
A resolved result is not proof of correctness. Renames or rewritten findings may
appear as resolved plus new. Legacy runs without coverage manifests retain CLI
behavior and display a warning that resolution is unverified.

## Delete sessions

Use **Delete** in the list or **Delete session** on the detail page. The browser
asks for confirmation with the session ID. Cancel leaves the record untouched.
Confirmation permanently removes only that session's JSONL record; source files
and other sessions are unaffected. Failed deletion shows an error without removing
the row. The endpoint requires a same-origin request and an explicit confirmation
header; read-only page routes still reject writes.

## Full paths

Hover over a file path to see its full value. **Copy** copies the untruncated path
on findings, comparison cards, conversations, reviewed files and token breakdowns.
Clipboard failure falls back to a selectable full-path prompt. Standalone HTML
exports also support path copying.
