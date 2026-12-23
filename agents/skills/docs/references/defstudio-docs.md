# DefStudio Docs format

DefStudio Docs imports the Markdown and assets in the package's root `docs/` from a release tag. The site selects the major from the tag prefix before the first dot, so a tag such as `v1.4.0` supplies the `v1` documentation. For a first publication, record the repository slug and confirm the package is registered with docs enabled if you have access to that information.

## Files, navigation and metadata

- Use `docs/0.index.md` for the landing page. The version route sends readers to the `index` slug. Use numeric prefixes on page files and section directories to order the sidebar, with distinct positions among siblings. A file such as `docs/11.quickstart/6.build-your-first-bot.md` has the public slug `quickstart/build-your-first-bot`. Keep file and section slugs in kebab case.
- For authored pages, use YAML front matter with a clear `title`. Use the literal dotted key `navigation.title` for a shorter sidebar label when useful. A `description` is optional editorial metadata. The current SEO description comes from the first rendered paragraph and falls back to the package description.
- The site renders the front-matter title as the article H1 on ordinary pages. Start ordinary page sections at `##` and use `###` for subsections. Both levels enter the table of contents. On the index, the package name in the site header is the H1 and the article has no generated H1.
- The site supports a `redirect` front-matter value for an intentional redirect. Verify its served target and how it appears in the sidebar. Use the existing path for a compatibility redirect when a public page must move.

```markdown
---
title: 'Build your first import'
navigation.title: 'First import'
---

Import a CSV file and check that the application created the expected records.

## Run the import
```

## Links and images

For new same-version links, use the public slugs relative to the rendered page URL. For example, from `quickstart/first-import`, link to `troubleshooting` within the same section or `../installation#content-configuration` at the version root. From the index, link to `quickstart/first-import`. Leave numeric prefixes and the `.md` extension in source paths only. The site preserves relative Markdown link paths as written. Check heading fragments against the target headings. The renderer generates `#content-configuration` for `## Configuration`, and repeated headings can receive suffixes. Use the full published URL from a GitHub README or for explicit cross-version links.

Store local images under the package's `docs/img/` and link to them with a package-docs-root path, for example `![First import result](/img/screenshots/first-import.png)`. The page model rewrites this to `/docs/<package>/<major>/img/screenshots/first-import.png`. Confirm that the asset is present with the right case and provides meaningful alt text. Relative HTML image paths found in older pages should be checked against the public asset path.

### Missing visual assets

- **Home banner.** Reuse suitable package artwork, including an existing README banner. When creating or redesigning the home and no suitable banner exists, generate an original horizontal banner with the available image tool. Use the package's actual name, purpose and existing visual identity as input. Keep any lettering minimal and check its spelling. Use the docs page for the summary, badges and commands, and keep the banner legible at narrow widths. Save it as `docs/img/banner.png` or use the chosen image format consistently in the filename and link. If image generation is unavailable or the result is unsuitable, start the home with badges.
- **Screenshots.** Capture the actual package UI or workflow in a local or demo environment when an image helps readers recognize a screen, control, or result. Use sample data and save the image under `docs/img/screenshots/`. If the flow cannot be run, describe it using verified instructions, code or output. Keep generated artwork for illustrations.
- **Guide illustrations.** Generate a conceptual illustration or create a diagram only when it clarifies a workflow, inputs and outputs, or the relationship between components. Base it on verified behavior and describe it as an illustration or diagram where readers might otherwise mistake it for a product screenshot.
- **Before linking.** Inspect the final file for readable details and accidental secrets or personal data. Use a descriptive filename, a reasonably sized export and alt text appropriate to the image's purpose. Include the asset in the package repository alongside the page and check its published path.

## Supported Markdown

- The renderer uses CommonMark with tables, heading permalinks, attributes and selected embeds. Use tables for compact comparisons, configuration fields, or symptom-to-fix summaries. Prefer ordinary links for external resources unless an embed helps the reader complete the task.
- Use language-tagged fences such as `php`, `shell`, `bash`, or `dotenv`. Keep commands and example output in separate blocks so users can copy commands as written.
- Use GitHub-style callouts sparingly. Put one of `> [!NOTE]`, `> [!TIP]`, `> [!IMPORTANT]`, `> [!WARNING]` or `> [!CAUTION]` on its own line, then the quoted content. The renderer expects these five types.
- Use `[replace:name]` on its own line for a site-owned block inside an authored page with its own front matter. The home uses `badges`, `full-source-code` and `powered-by`. See [Sidebar](structure.md#sidebar) for the pages the site adds automatically.

To check links from the package files, map the Markdown tree to published slugs by dropping the numeric prefixes and `.md`. Resolve relative paths from the current page's public URL and compare them against that map. For example, `../installation#content-configuration` from `quickstart/first-import` resolves to `installation`, and the fragment expects a `## Configuration` heading in `docs/2.installation.md`. The image URL `/img/screenshots/first-import.png` maps to the asset under the package's `docs/`.
