# 0011: Install target

Status: Accepted (2026-12-21) by the user ("install target: .local").

## Context
[Question 1](../questions.md) asked where the accepted prototype goes, and whether services should autostart at login.

## Decision
- The devkit binary goes to `~/.local/bin/devkit`. No sudo is needed, and Homebrew's prefix is left alone.
- No launchd agent. The user didn't ask for autostart; services start with `devkit start` or `devkit group up`.

## Consequences
- `~/.local/bin` must be on `PATH`. [scripts/install.sh](../../scripts/install.sh) checks this and prints the line to add if it isn't.
- The user accepted the prototype on 2026-12-21, which lifted AGENTS.md rule 6 for this install.
