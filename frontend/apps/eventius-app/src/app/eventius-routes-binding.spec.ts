import { TestBed } from '@angular/core/testing';
import {
  Route,
  provideRouter,
  withComponentInputBinding,
  withRouterConfig,
} from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { of } from 'rxjs';

// Integration guard for the bug that shipped when eventius was first mounted in a
// host app: the host mounts eventiusRoutes under space/:spaceType/:spaceID, and
// the pages read spaceID/spaceType via input.required(). That only works when the
// host router enables withComponentInputBinding() + paramsInheritanceStrategy
// 'always' (which this app's main.ts now does). Here we reproduce that exact
// wiring and assert a page actually receives the space context — a missing router
// feature is what made the page fail to open.
//
// @sneat/extension-eventius-shared is imported via dynamic import() only:
// eventius-app references it solely as a lazy route, and nx forbids mixing static
// + lazy imports of one lib.
describe('eventius pages receive the space context from the host route', () => {
  beforeEach(async () => {
    const { eventiusRoutes } = await import('@sneat/extension-eventius-shared');
    const { EVENTIUS_EVENT_SERVICE } = await import(
      '@sneat/extension-eventius-contract'
    );
    const routes: Route[] = [
      { path: 'space/:spaceType/:spaceID', children: eventiusRoutes },
    ];
    TestBed.configureTestingModule({
      providers: [
        provideRouter(
          routes,
          withComponentInputBinding(),
          withRouterConfig({ paramsInheritanceStrategy: 'always' }),
        ),
        // Mock the events read so the list page renders without Firestore.
        {
          provide: EVENTIUS_EVENT_SERVICE,
          useValue: { watchEvents: () => of([]) },
        },
      ],
    });
  });

  it('binds spaceID/spaceType to the events list page', async () => {
    const harness = await RouterTestingHarness.create();
    await harness.navigateByUrl('/space/family/sp1/events');
    const page = harness.routeDebugElement?.componentInstance as {
      spaceID(): string;
      spaceType(): string;
    };
    expect(page.spaceType()).toBe('family');
    expect(page.spaceID()).toBe('sp1');
  });

  it("routes the 'eventius' alias to the events list with the space bound", async () => {
    const harness = await RouterTestingHarness.create();
    await harness.navigateByUrl('/space/family/sp1/eventius');
    const page = harness.routeDebugElement?.componentInstance as {
      spaceID(): string;
    };
    expect(page.spaceID()).toBe('sp1');
  });
});
