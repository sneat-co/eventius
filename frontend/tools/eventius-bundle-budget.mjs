#!/usr/bin/env node
import { gzipSync } from 'node:zlib';
import { readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { join, relative } from 'node:path';

const output = process.argv[2] ?? 'dist/apps/eventius-app/browser';
const files = [];
const walk = (dir) => readdirSync(dir).forEach((entry) => {
  const file = join(dir, entry); statSync(file).isDirectory() ? walk(file) : files.push(file);
});
walk(output);
const assets = files.filter((file) => /\.(?:js|css)$/.test(file)).map((file) => ({ file: relative(output, file), gzipBytes: gzipSync(readFileSync(file)).length }));
const initial = assets.filter(({ file }) => !file.includes('-') || file.startsWith('main-') || file.startsWith('styles-'));
const initialBytes = initial.reduce((sum, asset) => sum + asset.gzipBytes, 0);
const manifest = { limits: { publicInitialGzipBytes: 180 * 1024, cockpitInitialGzipBytes: 300 * 1024, ionicIslandAdditionalGzipBytes: 220 * 1024 }, measured: { initialGzipBytes: initialBytes }, assets };
writeFileSync(join(output, 'eventius-bundle-manifest.json'), `${JSON.stringify(manifest, null, 2)}\n`);
if (initialBytes > manifest.limits.cockpitInitialGzipBytes) throw new Error(`Eventius initial gzip budget exceeded: ${initialBytes} > ${manifest.limits.cockpitInitialGzipBytes}`);
console.log(`Eventius gzip manifest: ${initialBytes} bytes initial`);
