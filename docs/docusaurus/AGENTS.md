# Docusaurus documentation

Paths below are relative to `docs/docusaurus/` unless stated otherwise.

## Commands

Run from `docs/docusaurus/`:

- Install: `make install`
- Develop: `make dev`
- Build: `make build`
- Clear Docusaurus cache: `npm run clear`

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
- Lead with the reader's goal. Use consistent, verified platform terminology.
- Use relative links between nearby docs. Store images and attachments in `static/`; ensure links in React and raw HTML work with the configured base URL. Give images meaningful alt text.
- Markdown files support MDX. Reuse existing tabs, admonitions, Mermaid, and components where useful; avoid custom UI or raw HTML when existing features suffice.
- Use language-tagged code fences and verify commands and examples against the current platform. Use realistic placeholders without exposing credentials.

### Guide style

- Write in concise, direct language. Each paragraph should explain one idea or help the reader take the next step; remove repeated context and filler.
- Keep the tone friendly and practical. Use reader-facing question headings when they help navigation (for example, **Which role do I need?**) and occasional first-person plural to guide a walkthrough (for example, "Now we'll add the dataset's catalogue record.").
- In procedures, use imperatives for actions and future tense for their expected result: "Select **Add New Group**. This will open the group form." Avoid describing an action's result in present tense ("This opens the form"). Use present tense for facts that are currently true.
- Use brief orientation lines before a step when they help readers prepare (for example, "Before we start, find the details your service needs for a request."). Keep these useful, not conversational filler.
- For task guides, state the goal, audience, and prerequisites up front. Use numbered steps, exact UI labels, and short explanations of required versus optional choices. End with the relevant next step or links.
- For field-reference guides, group fields by Backoffice section and give each field its own heading and one cohesive paragraph. Explain the field's purpose, what to enter (with a realistic example when useful), and any important distinction from nearby fields.
- Describe Platform display or EPOS-DCAT-AP mappings only when verified against current code or behavior. State when a field is not displayed or uses a different Platform label; do not imply a counterpart where none exists.
- Place screenshots next to the step or field they illustrate. Prefer contextual Backoffice views with the relevant control outlined in red; add a Platform screenshot only when it clearly shows the corresponding value or UI.

## Navigation and verification

- Update `sidebars.js` when adding, moving, or reordering sidebar pages. Doc IDs normally follow paths under `docs/` without extensions; check front matter for overrides and ensure category-linked docs exist.
- Update `docusaurus.config.js` for navbar or footer links and `src/pages/index.js` for homepage links. After moving pages, check these files and cross-links for stale references.
- Run `make build` after documentation or site changes. For navigation, route, asset, or component changes, also verify affected pages, links, images, and next/previous navigation render as intended.
