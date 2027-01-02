# sebastian.lzhgus.com

A static site (no build step) on Cloudflare Pages, project `sebastian`: `wrangler.toml` at
the repository's root names `site/` as the output and binds the R2 bucket of downloads.

- `index.html` and `zh/index.html` are the English and Chinese pages; change both.
- `/download/latest` and `/download/<file>` are `functions/download/[file].js`: the DMG of the
  version in `update-darwin-universal.json`, and the files `scripts/release.sh` uploads,
  which the app checks for updates.
- `media/` has screenshots of the app, at 1600 px wide in WebP.

Preview with the function: `npx wrangler pages dev` at the root, on http://localhost:8788.
Deploy: merge to `main` and `.github/workflows/deploy-site.yml` publishes it. By hand:
`npx wrangler pages deploy` at the root.
