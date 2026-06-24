import { eventusRoutes } from './eventus-routing';

describe('eventusRoutes', () => {
  it('is an array', () => {
    expect(Array.isArray(eventusRoutes)).toBe(true);
  });

  // The space menu links to spacePageUrl('eventus'); that alias must redirect to
  // the events list, otherwise the menu item dead-ends. Guards the redirect that
  // the host (sneat-app / eventus-app) relies on.
  it("redirects the 'eventus' alias to the events list", () => {
    const alias = eventusRoutes.find((r) => r.path === 'eventus');
    expect(alias).toBeDefined();
    expect(alias?.pathMatch).toBe('full');
    expect(alias?.redirectTo).toBe('events');
  });

  it('exposes the events list + per-event sub-pages as lazy routes', () => {
    const byPath = (p: string) => eventusRoutes.find((r) => r.path === p);
    for (const path of [
      'events',
      'events/new',
      'events/:eventID',
      'events/:eventID/edit',
      'events/:eventID/invitees',
    ]) {
      const route = byPath(path);
      expect(route, `route '${path}' should exist`).toBeDefined();
      expect(
        typeof route?.loadComponent,
        `route '${path}' should be lazy-loaded`,
      ).toBe('function');
    }
  });
});
