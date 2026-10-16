// Post-deploy smoke test for the single eventius.app origin. Asserts both halves
// of the routing model render: the static Astro LANDING at reserved public paths
// and the root-mounted Angular APP shell for application deep links. A broken
// deploy (blank page, 404, wrong half served, dead deploy) fails here before
// users see it. See landings/public/_redirects (mirrors the rsvp.express deployment).
//
// Usage: node scripts/post-deploy-smoke.mjs [baseUrl]
//   baseUrl defaults to https://eventius.app

const base = (process.argv[2] || 'https://eventius.app').replace(/\/$/, '');

async function get(path, redirect = 'follow') {
  const res = await fetch(base + path, { redirect });
  const body = res.status < 400 ? await res.text() : '';
  return { url: res.url, status: res.status, body, res };
}

const isLanding = (b) => /Eventius/i.test(b) && !/<eventius-root>/.test(b);
const isAppShell = (b) => /<eventius-root>/.test(b);

async function runChecks() {
  const failures = [];
  const check = (cond, msg) => {
    if (!cond) failures.push(msg);
  };

  // --- Landing (reserved public paths) ---
  const home = await get('/');
  check(home.status === 200, `GET / → ${home.status}, want 200`);
  check(isLanding(home.body), 'GET / should render the landing (Eventius home)');

  // --- Root-mounted app (application deep links) ---
  for (const path of ['/my', '/signed-out']) {
    const r = await get(path);
    check(r.status === 200, `GET ${path} → ${r.status}, want 200 (app shell)`);
    check(isAppShell(r.body), `GET ${path} should serve the <eventius-root> app shell`);
  }
  return failures;
}

// Retry: a fresh deploy's assets/version take a few seconds to propagate across
// the edge, so an immediate probe can 404 a just-uploaded asset. Retry the whole
// suite before declaring failure.
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const MAX_ATTEMPTS = 6;
const DELAY_MS = 10_000;

console.log(`Smoke: ${base}`);
let failures = [];
for (let attempt = 1; attempt <= MAX_ATTEMPTS; attempt++) {
  failures = await runChecks();
  if (!failures.length) break;
  if (attempt < MAX_ATTEMPTS) {
    console.log(
      `Attempt ${attempt}/${MAX_ATTEMPTS} failed (${failures.length}) — ` +
        `retrying in ${DELAY_MS / 1000}s (edge propagation)…`,
    );
    await sleep(DELAY_MS);
  }
}

if (failures.length) {
  console.error(`\nSMOKE FAILED (${failures.length}):`);
  for (const f of failures) console.error(`  ✗ ${f}`);
  process.exit(1);
}
console.log('Smoke OK: landing + root-mounted app both serve correctly.');
