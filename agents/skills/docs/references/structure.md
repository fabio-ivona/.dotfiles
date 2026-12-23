# Documentation structure

## Sidebar

Use this order for a new documentation set. Keep the introduction, installation and a path to the first result as the core. Include other pages or sections when there is content the reader needs. Use the same relative order for the sections you include and preserve existing paths when editing a published set.

```text
docs/
  0.index.md
  2.installation.md
  11.quickstart/
    1.first-import.md
    2.troubleshooting.md
  12.features/
    1.validation.md
  13.api/
    1.importer.md
  14.models/
    1.import-result.md
  15.integrations/
    1.overview.md
  17.testing/
    1.fake.md
    2.assertions.md
  img/
    banner.png
```

- The site supplies About us, Questions and Issues, Support us, Links, Contributing, Releases and Changelog automatically. Leave these pages out of the package's documentation tree, including Markdown files that contain only a replacement token.
- Use the quickstart for a first result, feature pages for tasks, and the API section for grouped lookups by public class or capability. Use separate model, integration, or storage sections only when the package has enough material to warrant them. Keep one canonical explanation for each behavior and link to it from other pages.
- Within a section, put any overview before task pages and troubleshooting after the workflow it diagnoses. A small package can cover its core usage in one quickstart and keep its sidebar short.

## Home page

Follow this order in `docs/0.index.md`.

1. **Front matter.** Set `title: 'Introduction'` and `navigation.title: 'Introduction'` by default. Use a short package description if supplying `description`. The portal already renders the package name as the page H1 in its header.
2. **Banner.** Place the package's banner first in the Markdown body. For a new or redesigned home without suitable artwork, follow the [missing visual asset rules](defstudio-docs.md#missing-visual-assets) to create one when feasible. If the home has no banner, start the body with the badge row.
3. **Badge row.** Put `[replace:badges]` immediately below the banner, or first when no banner is included. The portal supplies the registry and configured package badges. Keep a single badge row.
4. **Package summary.** Put a one-line description beneath the badges as `####`. Name the package and state what it enables. The level-four heading follows the home convention and keeps the summary out of the side table of contents.
5. **Start here.** Point first-time users to the quickstart or installation page. Use a short paragraph and add a troubleshooting or primary feature link only when it helps readers choose their next step.
6. **Representative example.** Show one short, language-tagged example using the package's public API or command and a safe sample input. Pick the use case that demonstrates the package's main value. Add one sentence for the outcome when it is not evident from the example.
7. **Source and attribution.** Close with `[replace:full-source-code]` and then `[replace:powered-by]`, each on its own line.

Example using a fictional package. Adapt the description, links, artwork and call to the actual package.

````markdown
---
title: 'Introduction'
description: 'Import CSV records into a Laravel application.'
navigation.title: 'Introduction'
---

![CSV Importer for Laravel](/img/banner.png)

[replace:badges]

#### CSV Importer adds CSV imports to Laravel applications

Start with [Build your first import](quickstart/first-import). If a file fails
validation, see [Troubleshooting imports](quickstart/troubleshooting).

```php
use Example\CsvImporter\Facades\CsvImporter;

$result = CsvImporter::import(storage_path('app/contacts.csv'));
```

The result reports the number of records imported.

[replace:full-source-code]

[replace:powered-by]
````

## Ordinary pages

Use front matter for the visible title and sidebar label. Lead with a short paragraph that states the task or the scope, except when an API reference can start directly with its first entry. The portal renders the title above that content. Use H2 for each main topic and H3 for detail within a topic. Place prerequisites before the first command and checks near the outcome they verify.

| Page type | Order within the page |
| --- | --- |
| Installation | State compatibility and prerequisites. Show the install command. Under `## Set up`, put required publish, migration or registration steps in execution order. Under `## Configuration`, explain optional settings with their defaults and effects. Close with the quickstart or the first meaningful usage. |
| Quickstart | State the result. List prerequisites. Use numbered H2 steps for the sequence from setup to a working example. For each step, give the action, its command or snippet, then any result the reader needs to confirm. Finish with a verification step and links for troubleshooting or what to try next. |
| Feature guide | State when to use the feature. Show the typical call or workflow early. Group options, alternate flows and limits under descriptive H2 headings, with H3 for variants. Place callouts beside the affected step or example. Link to the relevant reference or diagnostic page. |
| API or model reference | State what the page covers if useful. Give each public method or independently addressable concept its own H2. Format method names such as `import()` as inline code in the heading. Explain the action, required inputs and meaningful defaults, then show a minimal example and describe the return value, side effects or errors where relevant. |
| Testing | State what the test verifies. Set up the package fake or fixture, run the operation, and assert a meaningful result in the main example. Group custom responses, failure cases and additional assertions after the basic example. |
| Troubleshooting | Open with when to use the page. Put each observable problem under an H2 and use `### Symptoms`, `### Likely cause` and `### Check or fix` in that order. Give concrete diagnostics, what the results mean, and a way to confirm recovery. |

Use each pattern at the scale the task calls for. Omit steps that do not apply, and keep each command or code example with the explanation that the reader needs to use it.
