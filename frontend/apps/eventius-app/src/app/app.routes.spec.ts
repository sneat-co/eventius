import { appRoutes } from './app.routes';

describe('appRoutes', () => {
  it('keeps RSVP public and lazily isolates its Firebase/Eventius providers', () => {
    const rsvp = appRoutes.find((route) => route.path === 'r/:token');
    expect(rsvp?.canActivate).toBeUndefined();
    expect(typeof rsvp?.loadChildren).toBe('function');
    expect(rsvp?.providers).toBeUndefined();
  });

  it('loads auth and authenticated route trees lazily from the lightweight root', () => {
    const emptyTrees = appRoutes.filter((route) => route.path === '');
    expect(emptyTrees).toHaveLength(2);
    expect(emptyTrees.every((route) => typeof route.loadChildren === 'function')).toBe(true);
  });

  it('keeps sign-out and catch-all behavior', () => {
    expect(appRoutes.find((route) => route.path === 'signed-out')?.redirectTo).toBe('login');
    expect(appRoutes.at(-1)).toMatchObject({ path:'**', redirectTo:'app' });
  });
});
