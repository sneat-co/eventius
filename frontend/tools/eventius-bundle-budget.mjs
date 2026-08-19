#!/usr/bin/env node
import { gzipSync } from 'node:zlib';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join, normalize, relative, resolve } from 'node:path';
import { init, parse } from 'es-module-lexer';

const output = resolve(process.argv[2] ?? 'dist/apps/eventius-app/browser');
const html = readFileSync(join(output, 'index.html'), 'utf8');
const refs = [...html.matchAll(/<(?:script|link)\b[^>]*(?:src|href)=["']([^"']+)["'][^>]*>/gi)].map((match) => match[1]).filter((ref) => /\.(?:js|css)$/.test(ref));
const roots = [...new Set(refs.map((ref) => normalize(ref.replace(/^\.\//, '').split('?')[0])))];
const visited = new Set();
const assets = [];

await init;
function visit(asset) {
  if (visited.has(asset)) return;
  const file = join(output, asset);
  if (!existsSync(file)) throw new Error(`Referenced build asset is missing: ${asset}`);
  visited.add(asset);
  const source = readFileSync(file);
  assets.push({ file: asset, gzipBytes: gzipSync(source).length, root: roots.includes(asset) });
  if (!asset.endsWith('.js')) return;
  for (const imported of parse(source.toString())[0]) {
    if (imported.d !== -1 || !imported.n || !imported.n.startsWith('.')) continue;
    visit(normalize(relative(output, resolve(dirname(file), imported.n))));
  }
}
roots.forEach(visit);
assets.sort((a, b) => a.file.localeCompare(b.file));
const initialGzipBytes = assets.reduce((sum, asset) => sum + asset.gzipBytes, 0);
const limits = { publicInitialGzipBytes:180 * 1024, cockpitInitialGzipBytes:300 * 1024, ionicIslandAdditionalGzipBytes:220 * 1024 };
const manifest = { measurement:'index.html roots plus recursive static ESM imports; dynamic import() excluded', roots, limits, routes:{ public:{ paths:['/new-event','/r/:token','/book/:token','/events/**'], initialGzipBytes }, cockpit:{ paths:['/app','/space/**'], initialGzipBytes } }, csp:{ status:'blocked', reason:'Eventius Worker does not emit CSP; built HTML contains inline critical CSS/onload behavior and PrimeNG styled mode needs a nonce.' }, assets };
writeFileSync(join(output, 'eventius-bundle-manifest.json'), `${JSON.stringify(manifest, null, 2)}\n`);
const failures = [];
if (initialGzipBytes > limits.publicInitialGzipBytes) failures.push(`public ${initialGzipBytes} > ${limits.publicInitialGzipBytes}`);
if (initialGzipBytes > limits.cockpitInitialGzipBytes) failures.push(`cockpit ${initialGzipBytes} > ${limits.cockpitInitialGzipBytes}`);
console.log(`Eventius static initial closure: ${initialGzipBytes} gzip bytes across ${assets.length} assets`);
if (failures.length) throw new Error(`Eventius gzip budget exceeded: ${failures.join('; ')}`);
