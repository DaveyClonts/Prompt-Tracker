# Prompt Tracker

This code gets triggered with these Codex Hooks:

- UserPromptSubmit
- Stop

The users prompt is copied to an obsidan file with a diff of what was chagned for that prompt

## Obsidian Format

Tracker data lives under `DIR_PATH/tracker`: the Obsidian vault is
`tracker/<VAULT_NAME>`, and snapshots are stored in
`tracker/<session ID>/<turn ID>/pre-snapshot` and `post-snapshot`.
The `tracker/` directory is ignored by Git so it is excluded from snapshots.

In this checkout, `Test` is a Windows directory junction to `tracker/Test`,
preserving Obsidian's existing vault path and settings. Both paths open the same vault.

Each file in the project has a record with links to each modification that affected it next to a time stamp

For example:

### handler.go

_Modification #10/28/2026-10:54PM_

_etc etc_

--End of file--

### Modification #10/28/2026-10:54PM

_User's prompt_

_Diff of whats changed_

--End of file--

saving for later:

"Stop": [
{
"hooks": [
{
"type": "command",
"command": "C:\\projects\\Prompt-Tracker\\prompt-tracker.exe"
}
]
}
]
