# Status (2026-11-18)

Repository: https://github.com/RashKash103/get-cooked (MIT).

Everything in `docs/design.md` is implemented, tested and committed:

- Recipe language: expressions, options, vars, variants, templates, divided
  ingredients, recipe references, validation sweep.
- Units, conversion, rounding ladders and compound quantities.
- Go and TypeScript runtimes with golden parity tests (models and HTML, in
  English and Spanish).
- Site builder: multi-language, PWA, JSON-LD, sitemap, responsive images,
  live-reload dev server.
- CLI: init, new, serve, validate, build, render, import, i18n
  (init/extract/status), skills (install/list), docs, schema, version.
- Claude skills: import-recipe, recipe-illustration, add-site-language,
  translate-recipe.
- Shopping list, saved recipes, personal notes, scale-to-what-you-have,
  cook-mode step navigation, Atom feed, ranges, `validate --strict`.
- Export: browser print/PDF layout, Markdown and text; CLI `export` to
  md/txt/typ/pdf (PDF via the typst CLI).
- CI (lint, race tests, golden drift, fuzzing, example validation,
  Playwright e2e, action smoke test), GoReleaser release with the skills
  asset, composite GitHub Action, Dependabot.

## Releases

- v0.1.0 published 2026-11-18 (binaries for linux/darwin/windows × amd64/arm64,
  checksums, `get-cooked-skills.tar.gz`; floating `v0` tag for the Action).
- v0.1.1: installable with `go install …@latest` (bundle committed).
- v0.2.0: per-language digits.
- v0.3.0 (2026-11-19): structured densities (breaking: run `get-cooked migrate`),
  native/diagonal fractions, fix for the display order of non-Latin numbers,
  `get-cooked migrate`.
- v0.4.0 (2026-11-19): inline ingredient overrides, `measure` as a display
  preference in every unit system, "All recipes" control fix.
- v0.5.0 (2026-11-19): "Aa" display menu (theme + text size), migration that
  adds missing i18n strings.
- v0.5.1 (2026-11-19): full PWA (PNG/maskable/Apple icons, complete manifest,
  `icon:` option, offline page), nginx/Docker docs.
- v0.6.0 (2026-11-19): time ranges `~{4, 5}` with a picker, migration
  `0.6.0-timer-ranges`; Start over; In progress badge + filter; swipe in cook
  mode; collapsed timer stack + tap a timer to go to its step; tap a step
  ingredient to tick it; Share list links (#l= deflate-raw base64url);
  conversions sheet on tapping an amount (replaces the scale prompt; accepts
  localized digits); `subs:` substitutes incl. combinations (compile-time
  expansion of @id into {if}, extra parts get ids like dairy_lemon_juice);
  fixed 150% text overflow from `.step` negative margins.
- v0.6.1 (2026-11-19): footer shows the get-cooked version (links to its release; dev
  and pseudo-versions link to the releases list) plus <meta name="generator">.
- v0.6.2 (2026-11-19): print/PDF page breaks — headings stay with their steps,
  steps and ingredients never split, equipment moves to a header line (site print
  uses a float, not a grid; Typst uses sticky titles and unbreakable items).
- v0.7.0 (2026-11-20): `source:` gains `credit:` (translatable "Adapted from
  {source}" line), `page:` and `pdf:` (a PDF in the site, published under
  assets/pdf/ and opened in a pdf.js viewer at pdf/?f=…&p=…; pdf.js lazy-loads
  from assets/lazy/). Example site has books/example-cookbook.pdf.
- v0.8.0 (2026-11-20): `makes:` (a recipe's yield in a real unit, with
  ingredient fields; `makes.ingredient` auto-links every use of that DB
  ingredient), `recipe:` refs with `unit:` (measured; link servings computed
  via Table.Convert), "Makes …" in the times row. Example: Cinnamon Sugar.
- v0.8.1 (2026-11-20): PDF viewer loads byte ranges only (disableAutoFetch/
  disableStream; the service worker skips assets/pdf/); two-unit ranges keep
  both numbers in the high end's unit; servings from a link apply to that
  visit only.
- v0.9.0 (2026-11-20): ingredient `ladder:` (per-ingredient US display steps
  mixing volume and counted units, e.g. tbsp ⇄ sticks of butter); Go/TS
  ladder code shared via climb(base, rungs, size).
- v0.10.0 (2026-12-17): issues #8/#9 (step mentions of a recipe are toggles
  with a ↗ link; back returns to the recipe you came from, named); reader notes
  on any step (gc:sn:<slug>, keyed by StepM.k = "section.item" position; the
  recipe note keeps gc:n:<slug> from earlier versions) and in exports
  (Markdown/text/print, "Include your notes" toggle); `include:` of one recipe
  in another (compile-time expansion under `<id>__`, `params:`, `with:`,
  `part: true`, step sections woven in with `- include: id.section`).
- v0.10.1 (2026-12-17): Clear notes (all, only step notes, or only the
  recipe note) in a confirming sheet; skills say when to link or include.
- v0.11.0 (2026-12-17): step notes follow their step across recipe edits
  (gc:sn values are now {text, src, lang}; src is the step's flattened
  template; placeNotes in web/src/ui/stepnotes.ts re-matches by word Dice
  ≥ 0.5, else sets the note aside under "?n" for the reader to move/delete);
  optional step `id:` makes the key "#id" (include ids prefixed).
- To release: tag `vX.Y.Z` and push the tag; the Release workflow does the rest.

## Ideas

- Static PDFs per recipe at build time (needs typst in the build).
- Share the shopping list as a link (encode it in the URL).
- Nutrition per serving from the ingredient database.
- WebP image variants.
- Native wrapper app using the `window.GetCookedNative` bridge.
