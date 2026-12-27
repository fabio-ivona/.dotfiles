# Codex development instructions

## Scope and implementation

- Read applicable repository instructions and the project plan before changing files. Respect the requested scope, preserve unrelated work and keep changes focused. Put project-specific operating rules in repository AGENTS.md and milestone status, approvals, decisions, findings and verification evidence in the project plan.
- Reuse established project conventions and security libraries. Preserve trust boundaries, least privilege and secure defaults. Keep credentials and sensitive data out of source, logs and test artifacts. Get explicit approval for destructive actions or changes to live systems when existing authorization does not cover them.

## Milestones and review

- Follow documented milestone and owner-review gates. Start only authorized work. Treat implementation, verification and owner acceptance as separate states, and require explicit owner approval before advancing through an approval gate. Completion of one milestone does not authorize the next.
- Run the relevant formatting, static analysis and automated tests. Verify the affected behavior through its normal entry point and exercise material failure or recovery paths. Use the project’s documented environment for integration, device or external checks.
- Review the full diff for scope, correctness, regressions, security and omissions. Record actual commands and outcomes, identifying the tested revision and environment when relevant. Distinguish local, CI, device and live evidence. Report skipped checks, blockers and pending approvals. Claim completion only for work supported by the evidence.

## Git, CI and publication

- Treat Git and release instructions as procedures. Obtain authorization before committing, pushing, merging, tagging or publishing, including publication triggered by a push. Leave changes for owner review when requested. Preserve unrelated work and inspect the staged diff before any authorized commit.
- After an authorized push, verify required CI checks for the exact remote revision. Inspect failures and retry or fix within scope. When release is authorized, verify the published revision and expected artifacts. Report pending, failed, skipped or unavailable checks accurately.

<!-- BEGIN Codex Android testing -->
## Local Flutter Android testing

- Use the shared tools in `~/.dotfiles/tools/bin` and settings in `~/.config/codex-android/config.env`. Run relevant unit and widget tests first. Start Android only for device-level validation.
- Check `android-status` and use `android-start` (or `android-start --gui` for a visible launch). Use `android-test [integration_test/path_test.dart] [Flutter test options]` from the project root. It starts the configured emulator if needed and targets it explicitly.
- For direct device commands, verify the AVD with `android-status` and explicitly target the configured serial (`emulator-5554` for `Codex_Android_API35`) with `-d` for Flutter or `-s` for ADB. Avoid physical devices and other AVDs.
- For UI changes, capture a PNG with `android-screenshot PATH` and inspect it when image viewing is available. On failure, collect `android-logs` and `android-logs --crash` and check launch logs in `~/.local/state/codex-android/`.
- Use `android-stop` when done with an emulator you started. Reset data only on explicit user request. Keep sandbox protections enabled and request scoped approval when needed.
<!-- END Codex Android testing -->
