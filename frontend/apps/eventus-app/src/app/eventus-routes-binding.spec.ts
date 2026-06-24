import { TestBed } from '@angular/core/testing';
import {
  Route,
  provideRouter,
  withComponentInputBinding,
  withRouterConfig,
} from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { of } from 'rxjs';

// Integration guard for the bug that shipped when eventus was first mounted in a
// host app: the host mounts eventusRoutes under space/:spaceType/:spaceID, and
// the pages read spaceID/spaceType via input.required(). That only works when the
// host router enables withComponentInputBinding() + paramsInheritanceStrategy
// 'always' (which this app's main.ts now does). Here we reproduce that exact
// wiring and assert a page actually receives the space context — a missing router
// feature is what made the page fail to open.
//
// @sneat/extension-eventus-shared is imported via dynamic import() only:
// eventus-app references it solely as a lazy route, and nx forbids mixing static
// + lazy imports of one lib.
describe('eventus pages receive the space context from the host route', () => {
  beforeEach(async () => {
    const { eventusRoutes } = await import('@sneat/extension-eventus-shared');
    const { EVENTUS_EVENT_SERVICE } = await import(
      '@sneat/extension-eventus-contract'
    );
    const routes: Route[] = [
      { path: 'space/:spaceType/:spaceID', children: eventusRoutes },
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
          provide: EVENTUS_EVENT_SERVICE,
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

  it("routes the 'eventus' alias to the events list with the space bound", async () => {
    const harness = await RouterTestingHarness.create();
    await harness.navigateByUrl('/space/family/sp1/eventus');
    const page = harness.routeDebugElement?.componentInstance as {
      spaceID(): string;
    };
    expect(page.spaceID()).toBe('sp1');
  });
});
