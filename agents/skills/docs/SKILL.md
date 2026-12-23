---
name: docs
description: Write or update public package documentation for the DefStudio Docs site. Use for a package's versioned docs/, including installation, quickstarts, feature guides, API reference, troubleshooting, and publication checks.
---

# Package documentation

Write the publishable Markdown and assets in the target package repository's root `docs/`. Read the bundled [DefStudio Docs format](references/defstudio-docs.md) for publishing rules and [Documentation structure](references/structure.md) for the sidebar, home page layout, and patterns for each page type. Use the target package's implementation and tests to verify its behavior.

## Establish the scope

- Inspect the target package's `docs/`, README, manifest, relevant changelog or tags, implementation, and tests. Identify the audience, intended branch or release, and the public API that exists there. If the task names no release, work from the current checkout and flag any content that depends on unreleased behavior.
- Trace installation and examples through the actual service provider, publish tags, configuration, commands, migrations, and public entry points as applicable. Use the manifest for version requirements. Check defaults, optional setup, return values, errors, persistence, and external or application responsibilities where they affect the reader.
- For new documentation, map the pages in sidebar order using the bundled structure before drafting. For edits, fit changes into the existing map and use the pattern for each affected page. Preserve published slugs and anchors where possible, and update incoming links as part of an intentional rename.

## Write for a developer using the package

- Use the target package's documentation language, with English as the default. Use direct instructions and short paragraphs. Start each ordinary page with what the reader will accomplish or learn. Follow the dedicated home pattern for `0.index.md`.
- Introduce each command in its execution context, including which repository or host app to run it in. Put examples alongside the step or behavior they illustrate and state the expected result. Link to the canonical page for optional branches and detailed settings.
- Use fenced blocks with language labels. Include imports, setup and named placeholders when needed to run the example. Identify snippets that belong inside an existing file or assume an object from a previous step. Keep secrets and personal data out of examples, outputs and screenshots. Use local fakes or tests for examples with external effects when available.
- When creating or reworking the home or an illustrated guide, check the package's existing artwork and capture or generate missing visuals as appropriate. Follow [Missing visual assets](references/defstudio-docs.md#missing-visual-assets) and include the actual files with the Markdown.

## Verify the deliverable

- Review the sidebar order and the actual sequence of headings, examples and site blocks against the relevant pattern. Validate front matter, navigation, links, fragments and assets from the package files. If a preview is available, check that each link opens the intended page and fragment. A missing page can redirect to the index and appear to load successfully.
- Run relevant existing example or integration tests when practical. For new examples, verify the significant behavior with the package's fakes, a local run, or source and syntax checks as appropriate. Report which checks ran and any verification still pending.
- Deliver the package source files. A release must contain those files for the site to import them. Treat publishing a release, running a sync, or deploying the site as separate actions that require user authorization.
