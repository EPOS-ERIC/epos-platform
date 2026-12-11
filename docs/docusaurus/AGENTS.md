# Docusaurus documentation

This site lives in the EPOS platform monorepo. Root `AGENTS.md` also applies.
Paths below are relative to `docs/docusaurus/` unless stated otherwise.

## Migration context

- The site and its content were copied from the old deployment. Treat existing documentation, examples, screenshots, terminology, links, and configuration as legacy until verified against the refactored platform.
- Check relevant monorepo code, configuration, and module guidance before documenting behavior. Ask when behavior or terminology cannot be verified; do not infer that legacy behavior still applies.
- `docusaurus.config.js` targets GitHub Pages at `https://epos-eric.github.io/epos-platform/`. Check the current configuration when editing routes or assets.

## Commands

Run from `docs/docusaurus/`:

- Install: `make install`
- Develop: `make dev`
- Build: `make build`
- Clear Docusaurus cache: `npm run clear`

There is no dedicated lint or test script. Use the build to verify documentation and site changes.

## Site structure

- `docs/documentation/`: main documentation; `docs/documentation/index.md` is its landing page.
- `docs/citation/index.md` and `docs/contributors/index.md`: standalone navbar pages.
- `sidebars.js`: explicit `documentationSidebar`, including order and category links.
- `docusaurus.config.js`: docs plugin, navbar, footer, Mermaid, search, and site URL settings. The docs plugin uses `routeBasePath: '/'`.
- `src/pages/index.js`: custom homepage.
- `src/components/`: reusable React/MDX helpers, including `MermaidFullScreen.tsx` and `RemoteCodeBlock.js`.
- `static/`: images, examples, and downloadable assets.

## Authoring

- Put content in the closest appropriate section under `docs/documentation/`, unless it is a standalone page. Use lowercase kebab-case names and `index.md` for section landing pages.
- Use front matter with at least `title`. Add `id` only when a custom doc ID is needed.
- Lead with the reader's goal. Keep guides task-oriented, reference pages precise, and landing pages focused on navigation. Use consistent, verified platform terminology.
- Use relative links between nearby docs. Store images and attachments in `static/`; ensure links in React and raw HTML work with the configured base URL. Give images meaningful alt text.
- Markdown files support MDX. Reuse existing tabs, admonitions, Mermaid, and components where useful; avoid custom UI or raw HTML when existing features suffice.
- Use language-tagged code fences and verify commands and examples against the current platform. Use realistic placeholders without exposing credentials.

## Navigation and verification

- Update `sidebars.js` when adding, moving, or reordering sidebar pages. Doc IDs normally follow paths under `docs/` without extensions; check front matter for overrides and ensure category-linked docs exist.
- Update `docusaurus.config.js` for navbar or footer links and `src/pages/index.js` for homepage links. After moving pages, check these files and cross-links for stale references.
- Run `make build` after documentation or site changes. For navigation, route, asset, or component changes, also verify affected pages, links, images, and next/previous navigation render as intended.
