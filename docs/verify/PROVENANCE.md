# Verification provenance — 2026-12-06

- Source page: `http://localhost:4173`, served from `docs/_site` by `bun run docs/serve.ts` after `bun run docs/build.ts`.
- Direction source: `.impeccable/surfaces/docs-index-html.md` (`seed:233ca8aa03df5c0d`, pinned by the coordinator).
- Capture tool: `impeccable first-viewport` with `--thesis .datasheet --action .btn-primary --figures-supplied --capture docs/verify`.

| File | Viewport | Capture |
| --- | --- | --- |
| `desktop.png` | 1440×900 | Full page from document top; 100% thesis visible, primary action in fold, action answers a click. |
| `mobile.png` | 390×844 | Full page from document top; 51% thesis visible, primary action in fold, action answers a click. |

Both screenshots are review artifacts. The shipped site contains no raster assets: the signal path is inline SVG geometry, and the only binary assets are self-hosted WOFF2 fonts.

Font provenance: Archivo and Chivo Mono WOFF2 files in `docs/fonts/`, fetched from Google Fonts with `impeccable font-fetch` on 2026-12-06.

Mechanical scan: `impeccable detect --json http://localhost:4173` — final result `[]`, exit 0. An earlier pass flagged 11px notes and a label above a heading; the notes were raised to 12–14px and section labels were moved below their headings.

Contrast (WCAG, computed): ink on paper 16.14:1, ink-soft on paper 8.35:1, signal-deep on paper 5.72:1, ink on cyan 6.62:1, raised paper on signal-deep 6.15:1. All exceed 4.5:1.

Keyboard: Tab order reaches the skip link, wordmark, both actions, both copy buttons, and every document link in DOM order; no console errors in the headless browser pass.
