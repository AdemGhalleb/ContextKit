# Integrations

Generate project instructions with `contextkit integrate --tool claude`, `cursor`, or `copilot`. The generated files contain detected languages, framework signals and a command for obtaining task-specific context. Review and extend them with your project's own conventions.

- [Claude Code project instructions](https://code.claude.com/docs/en/memory) use `CLAUDE.md`.
- [Cursor rules](https://cursor.com/docs/context/rules) use project rules in `.cursor/rules/`. ContextKit generates an always-applied rule.
- [GitHub Copilot repository instructions](https://docs.github.com/en/copilot/customizing-copilot/adding-repository-custom-instructions-for-github-copilot) use `.github/copilot-instructions.md`.

For an OpenAI-compatible client, export with `contextkit context --task "Describe the change" --format json` or `--format markdown --output context.md`. The `openai` integration writes a Markdown file to `.contextkit/context.md`. Supply that content through your client's supported input mechanism. ContextKit does not call a hosted API.

Integration generation preserves existing files by default. Use `--force` only when you intend to replace the target.
