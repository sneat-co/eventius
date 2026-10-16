import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { SNEAT_FIREBASE_AUTH } from '@sneat/core';
import { appRoutes, fallbackRoute, requireSignedIn } from './app.routes';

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
    expect(root?.canActivate).toEqual([requireSignedIn]);
  });

  it('redirects an unauthenticated Firebase callback to login without AngularFire AuthGuard', async () => {
    const router = { parseUrl: vi.fn((url: string) => ({ url })) };
    TestBed.configureTestingModule({
      providers: [
        { provide: Router, useValue: router },
        {
          provide: SNEAT_FIREBASE_AUTH,
          useValue: {
            onAuthStateChanged: (next: (user: null) => void) => {
              next(null);
              return vi.fn();
            },
          },
        },
      ],
    });

    const result = await TestBed.runInInjectionContext(() =>
      requireSignedIn({} as never, {} as never),
    );

    expect(router.parseUrl).toHaveBeenCalledWith('/login');
    expect(result).toEqual({ url: '/login' });
  });

  it('allows an authenticated Firebase callback without redirecting', async () => {
    const router = { parseUrl: vi.fn() };
    TestBed.configureTestingModule({
      providers: [
        { provide: Router, useValue: router },
        {
          provide: SNEAT_FIREBASE_AUTH,
          useValue: {
            onAuthStateChanged: (next: (user: { uid: string }) => void) => {
              next({ uid: 'signed-in-user' });
              return vi.fn();
            },
          },
        },
      ],
    });

    const result = await TestBed.runInInjectionContext(() =>
      requireSignedIn({} as never, {} as never),
    );

    expect(result).toBe(true);
    expect(router.parseUrl).not.toHaveBeenCalled();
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
  // SPA fallback serves the shell for it (landings/wrangler.jsonc). Every URL
  // published outside the SPA must resolve to a real route — this is the test
  // that was missing when /app threw NG04002 in production.
  it('serves the app home at the published /app entry URL', () => {
    const app = appRoutes.find((r) => r.path === 'app');
    expect(app?.pathMatch).toBe('full');
    expect(typeof app?.loadComponent).toBe('function');
    expect(app?.canActivate?.length).toBeGreaterThan(0);
  });

  it('keeps the fallback after appended auth routes so /login is reachable', () => {
    expect(appRoutes.some((route) => route.path === '**')).toBe(false);
    expect(fallbackRoute.path).toBe('**');
    expect(fallbackRoute.redirectTo).toBe('app');
  });
});
