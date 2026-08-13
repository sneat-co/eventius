import { appRoutes } from './app.routes';

describe('appRoutes', () => {
  it('serves an authenticated home component at the root path', () => {
    const root = appRoutes.find((r) => r.path === '');
    expect(root?.pathMatch).toBe('full');
    // Root must render a landing component, NOT redirect to login (which would
    // bounce signed-in users straight back to the login page).
    expect(root?.redirectTo).toBeUndefined();
    expect(typeof root?.loadComponent).toBe('function');
  });

  it('guards the root path so unauthenticated users go to login', () => {
    const root = appRoutes.find((r) => r.path === '');
    expect(root?.canActivate?.length).toBeGreaterThan(0);
    expect(typeof root?.data?.['authGuardPipe']).toBe('function');
  });

  it('keeps the public RSVP responder route un-gated and top-level', () => {
    const rsvp = appRoutes.find((r) => r.path === 'r/:token');
    expect(rsvp).toBeDefined();
    // No auth guard: an invitee follows this link anonymously.
    expect(rsvp?.canActivate).toBeUndefined();
    expect(typeof rsvp?.loadComponent).toBe('function');
  });

  it('mounts the space-scoped routes lazily', () => {
    const space = appRoutes.find((r) => r.path === 'space/:spaceType/:spaceID');
    expect(space).toBeDefined();
    expect(typeof space?.loadChildren).toBe('function');
  });

  // PUBLISHED-ENTRY CONTRACT: the Astro landing's CTAs link to /app and the
  // edge worker serves the SPA shell for it (landings/worker.js). Every URL
  // published outside the SPA must resolve to a real route — this is the test
  // that was missing when /app threw NG04002 in production.
  it('serves the app home at the published /app entry URL', () => {
    const app = appRoutes.find((r) => r.path === 'app');
    expect(app?.pathMatch).toBe('full');
    expect(typeof app?.loadComponent).toBe('function');
    expect(app?.canActivate?.length).toBeGreaterThan(0);
  });

  it('resolves unknown paths via a trailing catch-all instead of NG04002', () => {
    const last = appRoutes[appRoutes.length - 1];
    expect(last.path).toBe('**');
    expect(last.redirectTo).toBe('app');
  });
});
