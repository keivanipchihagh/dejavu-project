---
name: frontend-development
description: Use when working on any frontend code — components, pages, styles, hooks, or API calls within frontend/.
---

# Frontend Development

## Stack

React SPA (Vite), served in production by Express (`server.js`) which also proxies `/api` to the backend.

## Styles

- **Single file**: all CSS lives in `styles/global.css` — never create component-level stylesheets
- **CSS variables**: `--bg0`..`--bg4` (backgrounds), `--t1`..`--t3` (text), `--acc` (accent), `--grn`, `--red`
- **Naming**: BEM-like (`.card`, `.card__title`, `.card--active`)

## Icons

Use `I.{name}` from `constants.jsx` before creating new SVGs. Add new icons to `constants.jsx` if missing.

## Charts

No external chart library. All charts are custom SVG in `components/charts.jsx`. Extend there if you need a new chart type.

## Proto → JSON

Proto `snake_case` fields arrive as `camelCase` in frontend JSON (protobuf-gateway convention). E.g. `number_of_trades` → `numberOfTrades`.

## Error Handling

- Always show **server error messages** directly — never replace with hardcoded strings
- Login: only non-empty validation. Password strength only on register

## Build Check

```bash
cd frontend && npx vite build    # Must pass before reporting any frontend task done
```
