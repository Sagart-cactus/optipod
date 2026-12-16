# OptiPod website dependency review

## Current implementation

The [site configuration](../website/astro.config.ts) disables Pagefind indexing.
[Build code](../website/src/search/build.ts) uses the existing MIT parse5 parser
to extract titles, text and section links from the rendered docs and README.
The [search dialog](../website/src/search/Search.astro) loads a local JSON index,
[MiniSearch 7.2.0](https://github.com/lucaong/minisearch) and
[stemmer 2.0.1](https://github.com/words/stemmer) on demand.
Both browser libraries are MIT-licensed and have no runtime dependencies.
The [notices](../website/public/third-party-notices.txt) include the upstream
texts and preserve attribution for previous deployments.

Starlight 0.37.4 imports Pagefind at startup even when indexing is off.
An npm override resolves that import to an [OptiPod guard](../website/vendor/disabled-pagefind/index.js).
It fails if called. The lock removes all seven native platform packages.
Starlight still installs the unused JavaScript package `@pagefind/default-ui`.
Revisit the override whenever Starlight changes its integration or imports.

On 15 December 2026 the candidate produced 55 HTML routes and a search index
with 29 documents and 1,079 sections. No Pagefind binary, WebAssembly module
or minicbor code was identified in the output. Seven queries in Chromium at
desktop and mobile widths returned the same 128 page matches and the same
six leading results as the previous local build. Lower ranks and snippets
changed. See [search regression tests](../website/tests/search.test.mjs)
and [deployment validation](website_review.py). Repeat the comparison after
future search changes.

### Deployment and historical license review

On 15 December 2026, [PR #134](https://github.com/Sagart-cactus/optipod/pull/134)
[deployed MiniSearch](https://github.com/Sagart-cactus/optipod/actions/runs/49495966755)
in place of Pagefind. On 16 December, the [live index](https://sagartrivedi.dev/optipod/search.json)
matched the deployed build with 29 documents and 1,079 sections. Both former
WebAssembly URLs returned HTTP 404. [Historical notices](https://sagartrivedi.dev/optipod/third-party-notices.txt)
remain available.

[CNCF Foundation #1629](https://github.com/cncf/foundation/issues/1629)
remains open for historical browser distribution of BlueOak-1.0.0
`minicbor` 2.1.1 in Pagefind 1.4.0 and 2.3.1 in Pagefind 1.6.0.
The [follow-up](https://github.com/cncf/foundation/issues/1629#issuecomment-7773575988)
asks whether prior distribution or cached copies still require an exception.

Separately, the [1.4.0 browser lock](https://github.com/Pagefind/pagefind/blob/8c3de15a6b5ab603985d98062e748463daf42d65/pagefind_web/Cargo.lock#L50-L54)
and static analysis strongly indicate that both historical 1.4.0 modules
included `pagefind_microjson` 0.1.4. Its [manifest](https://docs.rs/crate/pagefind_microjson/0.1.4/source/Cargo.toml.orig)
declares GPL-3.0-only, while the [source header](https://docs.rs/crate/pagefind_microjson/0.1.4/source/src/lib.rs)
permits GPLv3 or later. [Upstream replaced the parser](https://github.com/Pagefind/pagefind/pull/1392)
before 1.6.0. Earlier distribution and source availability remain under review.

## Earlier Pagefind builds

Reviewed 2026-12-15. Compared the integration build at `2208428` with a local Pagefind 1.6.0 candidate. Both publish the contents of `website/dist` via [GitHub Pages](https://github.com/Sagart-cactus/optipod/blob/22084289ce120915793a92ff0cd6040ff4920e21/.github/workflows/static.yml). The comparison below predates the MiniSearch deployment.

### Findings and changes

- **Search delivered to browsers.** [Pagefind 1.4.0's browser lock](https://github.com/Pagefind/pagefind/blob/v1.4.0/pagefind_web/Cargo.lock) includes [pagefind_microjson 0.1.4](https://crates.io/crates/pagefind_microjson/0.1.4), verified as GPL-3.0-only from the matching crate. Both local search WebAssembly modules expose the [ranking](https://github.com/Pagefind/pagefind/blob/v1.4.0/pagefind_web/src/lib.rs#L142-L145) and [filter](https://github.com/Pagefind/pagefind/blob/v1.4.0/pagefind_web/src/filter.rs#L317-L319) paths that call it. This is strong evidence from source, lock and exports. An optimized binary cannot be identified solely by grepping for license strings. [Upstream confirmed the omission](https://github.com/Pagefind/pagefind/issues/1381) and [replaced the parser](https://github.com/Pagefind/pagefind/pull/1392).
- **Candidate.** Updated the CLI, matching default UI and platform packages to [1.6.0](https://github.com/Pagefind/pagefind/releases/tag/v1.6.0). The [browser lock](https://github.com/Pagefind/pagefind/blob/v1.6.0/pagefind_web/Cargo.lock) now includes MIT-licensed hifijson 0.5.0. All 35 registry crate archives matched upstream SHA-256 checksums. Their declared licenses contain no GPL, AGPL, SSPL or BUSL signal. This covers the locked browser graph, including possible build dependencies. It is not a complete binary provenance audit.
- **Open CNCF review.** Both candidate WebAssembly files still contain source paths for [minicbor 2.3.1](https://crates.io/crates/minicbor/2.3.1). Its [Blue Oak terms](https://blueoakcouncil.org/license/1.0.0) are included in the new public notices. BlueOak is absent from the [CNCF allowlist](https://github.com/cncf/foundation/blob/main/policies-guidance/allowed-third-party-license-policy.md). The historical request above covers both browser versions. It excludes the native indexer and GPL parser.
- **Attribution.** The site embeds 42 distinct [Tabler 3.34.1](https://github.com/tabler/tabler-icons/blob/v3.34.1/LICENSE) SVGs via `@iconify-json/tabler` 1.2.20. Each SVG body matched the locked package. No flat-color icon, Inter, font binary or external font request was observed. The new `website/public/third-party-notices.txt` contains 18 verified notice blocks covering the identified site and search assets, including [Pagefind](https://github.com/Pagefind/pagefind/blob/v1.6.0/LICENSE), Svelte, mark.js, [Snowball](https://snowballstem.org/license.html), [Tailwind reset styles](https://github.com/tailwindlabs/tailwindcss/blob/v3.4.17/src/css/LICENSE), Prism and Astro. The separate AstroWind MIT notice is retained. Both files match their published copies byte for byte and are linked from Terms.

### Distribution follow-up

[PR #126](https://github.com/Sagart-cactus/optipod/pull/126) deployed Pagefind
1.6.0 in [Pages run 49471923545](https://github.com/Sagart-cactus/optipod/actions/runs/49471923545).
All 133 public files matched the downloaded build during the 15 December
check, including 55 HTML routes, both notice files and both search modules.
The earlier candidate hashes below describe the local build only.

A subsequent source review found additional attribution in
[pagefind_stem 1.0.0](https://docs.rs/crate/pagefind_stem/1.0.0/source/src/lib.rs).
Its archive matched the [browser lockfile](https://github.com/Pagefind/pagefind/blob/v1.6.0/pagefind_web/Cargo.lock).
The updated notices reproduce the embedded rust-stemmers MIT notice and
the Snowball BSD notice from that exact source. The [subsequent deployment](https://github.com/Sagart-cactus/optipod/actions/runs/49481258073)
included both notices and additional Rust source credits. Earlier releases and the BlueOak question remain open.

### Build dependencies and limits

The candidate has 908 npm dependency entries, 40 direct specifications and 249 entries without lockfile integrity. The 899 unchanged entries were checked against the [historical inventory](https://github.com/Sagart-cactus/optipod/blob/22084289ce120915793a92ff0cd6040ff4920e21/compliance/v1.6.4-inventory.csv) by path and version. Of 908 entries, 675 declare a license directly, 232 use previous registry metadata matched to integrity, and one uses historical verified package terms. Nine Pagefind entries changed or were added. Metadata alone does not establish distribution or approval.

| Dependency | Observed scope |
| --- | --- |
| Sharp 0.34.3 and Astro's 0.33.5 | Apache-2.0 wrappers with 24 LGPL-bearing platform entries. Image processing at build time. No Sharp or libvips binary identified in the 133 static files. The two WebAssembly files are Pagefind search modules. |
| Lightning CSS 1.29.3 | All 11 earlier MPL package variants were removed with the compression integration. No remaining MPL signal in the website npm inventory. |
| jackspeak 2.3.6 and path-scurry 1.10.2 | BlueOak tooling under glob 10.3.12. No browser copy identified. Distinct from shipped minicbor. |
| mdn-data 2.0.28, 2.0.30 and 2.12.2 | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) CSS tooling. type-fest 4.26.1 also offers MIT as an alternative to CC0. |
| caniuse-lite 1.0.30001714 | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) compatibility data for Browserslist and Autoprefixer. No database copy identified. Preserve attribution, license and change information if redistributing the data. |

CNCF's policy does not provide a blanket build-tool exemption. Confirm scope for nonlisted terms and document any exception decisions. The native indexer's full Rust dependency graph, external Decap CMS and Netlify Identity scripts in `website/public/decapcms/index.html`, embedded media rights and complete minified-code provenance remain unverified.

### Verification

A clean npm install from the candidate lock and a production build preserved all 55 HTML routes and 29 indexed English pages. Chromium at 390 and 1440 pixels opened the installation guide from search, fetched the worker and English WebAssembly successfully, and opened both notice files and the architecture link. No page errors, local HTTP failures, font requests or horizontal overflow were observed on the tested pages. Hosted deployment was outside this test.

Candidate SHA-256 fingerprints

- `website/package-lock.json` — `36dc5e4cffd077f136937fcb45a90ac15c1839e3c93cec4c329185c900ea327b`
- `website/dist/pagefind/wasm.en.pagefind` — `a2bc2068e113b49d03ea6d9985cad708016555ec3ae811e308a81193aa79ef15`
- `website/dist/pagefind/wasm.unknown.pagefind` — `2289cc9af9f629dbf6670222d8e12785ec35454417000cc60978fafec34fcca0`
