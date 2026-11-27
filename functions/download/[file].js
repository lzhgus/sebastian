// GET /download/latest  → 302 to the DMG of the version the update manifest names
// GET /download/<file>  → the file, streamed from R2 (bucket sebastian-downloads), with
// ranges so interrupted downloads resume. scripts/release.sh uploads them:
//   sebastian-<version>.dmg, sebastian-<version>-darwin-universal.tar.gz (the update),
//   update-darwin-universal.json (what installed apps check), install.sh, SHA256SUMS.
// /download/ itself is the static download page.

const VERSIONED = /^sebastian-[0-9][0-9A-Za-z.-]*\.(dmg|tar\.gz)$/;
const CURRENT = /^(update-[a-z0-9-]+\.json|install\.sh|SHA256SUMS)$/; // same name every release
const MANIFEST = 'update-darwin-universal.json';

export async function onRequestGet({ params, env, request }) {
  const name = params.file;
  if (name === 'latest') {
    const manifest = await env.DOWNLOADS.get(MANIFEST);
    const version = manifest && (await manifest.json()).version;
    if (!/^[0-9][0-9A-Za-z.-]*$/.test(version || '')) return new Response('Not found', { status: 404 });
    return new Response(null, {
      status: 302,
      headers: { Location: `/download/sebastian-${version}.dmg`, 'Cache-Control': 'no-store' },
    });
  }
  const versioned = VERSIONED.test(name);
  if (!versioned && !CURRENT.test(name)) return new Response('Not found', { status: 404 });

  const object = await env.DOWNLOADS.get(name, { range: request.headers, onlyIf: request.headers });
  if (!object) return new Response('Not found', { status: 404 });

  const headers = new Headers();
  object.writeHttpMetadata(headers);
  headers.set('ETag', object.httpEtag);
  headers.set('Accept-Ranges', 'bytes');
  if (name.endsWith('.dmg')) headers.set('Content-Disposition', `attachment; filename="${name}"`);
  // A versioned name never changes; the others change with each release.
  headers.set('Cache-Control', versioned ? 'public, max-age=31536000, immutable' : 'no-cache');
  if (!('body' in object)) return new Response(null, { status: 304, headers }); // If-None-Match hit

  if (object.range && request.headers.has('Range')) {
    const { offset = 0, length = object.size - offset } = object.range;
    headers.set('Content-Range', `bytes ${offset}-${offset + length - 1}/${object.size}`);
    headers.set('Content-Length', String(length));
    return new Response(object.body, { status: 206, headers });
  }
  headers.set('Content-Length', String(object.size));
  return new Response(object.body, { headers });
}

export const onRequestHead = onRequestGet;
