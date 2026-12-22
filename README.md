# pricer-guide

Public client pages for Pricer (storefront `/`, features `/features`, connection guide `/guide`, privacy policy `/privacy`; ru/cs/en), served by GitHub Pages:
https://pricer.cloud/ (custom domain, `CNAME`; the old `akmaks.github.io/pricer-guide` address redirects)

Pricer itself does not serve or store these pages. When Pricer changes in a way clients see (tools, sources, answer format, connection, login),
the Pricer change comes with a pull request to this repo.

## Edit
- Texts: `src/{ru,cs,en}.json` — same keys in all three languages. Markup: `src/*.html`.
- Styles and script: `guide/style.css`, `guide/app.js`. Screenshots: `guide/img/` (see `src/` templates for file names; a missing file hides its frame).
- Skill archives: `guide/skills/*.zip` are built from the Pricer repo (`make guide-skills` there), do not edit by hand.
- Rebuild pages: `go run ./build`, commit the generated `index.html` files together with the sources.

The connector address on the guide is a placeholder (`https://YOUR-SERVER/mcp`): no server host (`mcp.`, `api.`, `admin.`), IP or token ever goes into this public repo; the root domain in `CNAME` is public anyway.
