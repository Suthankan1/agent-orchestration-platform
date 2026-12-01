@AGENTS.md

## Gemini CLI guidance

- Treat the shared repository instructions above as the baseline for all work.
- Read the relevant architecture document, accepted ADRs, and roadmap section before making changes in those areas.
- Follow repository-specific context and security boundaries; do not infer that a planned feature is implemented.
- Gemini imports add the imported text to the model context. Keep this entrypoint and the shared instructions concise rather than assuming imports reduce context usage.
- This repository uses the default `GEMINI.md` entrypoint. If a developer has customized Gemini CLI's `context.fileName` setting, respect that configuration instead of creating duplicate context files.
