// GET /download/latest  → 302 to the DMG of the version the update manifest names;
//   latest-windows and latest-windows-arm64 to the installer for Windows on x64 or Arm
// GET /download/<file>  → the file, streamed from R2 (bucket sebastian-downloads), with
// ranges so interrupted downloads resume. scripts/release.sh uploads them:
//   sebastian-<version>.dmg, sebastian-setup-<version>-<amd64|arm64>.exe,
//   sebastian-<version>-<platform>.tar.gz (the updates), update-<platform>.json (what
//   installed apps check), install.sh, install.ps1, SHA256SUMS.

const VERSIONED = /^sebastian-(setup-)?[0-9][0-9A-Za-z.-]*\.(dmg|exe|tar\.gz)$/;
const CURRENT = /^(update-[a-z0-9-]+\.json|install\.(sh|ps1)|SHA256SUMS)$/; // same name every release
const LATEST = {
  latest: ['update-darwin-universal.json', (v) => `sebastian-${v}.dmg`],
  'latest-windows': ['update-windows-amd64.json', (v) => `sebastian-setup-${v}-amd64.exe`],
  'latest-windows-arm64': ['update-windows-arm64.json', (v) => `sebastian-setup-${v}-arm64.exe`],
};

export async function onRequestGet({ params, env, request }) {
  const name = params.file;
  if (Object.hasOwn(LATEST, name)) {
    const [manifestName, file] = LATEST[name];
    const manifest = await env.DOWNLOADS.get(manifestName);
    const version = manifest && (await manifest.json()).version;
    if (!/^[0-9][0-9A-Za-z.-]*$/.test(version || '')) return new Response('Not found', { status: 404 });
    return new Response(null, {
      status: 302,
      headers: { Location: `/download/${file(version)}`, 'Cache-Control': 'no-store' },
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
  if (/\.(dmg|exe)$/.test(name)) headers.set('Content-Disposition', `attachment; filename="${name}"`);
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
