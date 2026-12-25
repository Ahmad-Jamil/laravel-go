# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

@AGENTS.md

## Additional notes

- Local dev: `npm run dev` runs the Go server (via air, `.air.toml`), the queue worker (`queue:work`), and Vite together. Run them individually with `npm run dev:server`, `dev:queue`, `dev:vite`.
- Frontend tooling is Vite Plus (`vp`): `npm run check` / `check:fix` wrap `vp check`.
- `AGENTS.md` is the source of truth for project layout, commands, conventions, and the `.agents/skills/` list. Edit it there rather than duplicating content here.
