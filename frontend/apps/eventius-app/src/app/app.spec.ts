import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router } from '@angular/router';
import { EMPTY, of } from 'rxjs';
import { SneatAuthStateService, TelegramAuthService } from '@sneat/auth-core';
import { AnalyticsService, TopMenuService } from '@sneat/core';
import { App } from './app';

// App extends BaseAppComponent, whose constructor completes a pending OAuth
// redirect via Firebase getRedirectResult(). With the REAL provider set
// (getStandardSneatProviders) that call runs against real Firebase auth, which
// in the jsdom/node test env rejects with auth/operation-not-supported and
// crashes the vitest worker. So — like sneat-app's own App spec — mock the
// services BaseAppComponent uses and strip the component's template, rather than
// bootstrapping the real Sneat/Firebase stack.
describe('App', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [App],
      schemas: [CUSTOM_ELEMENTS_SCHEMA],
      providers: [
        { provide: Router, useValue: { events: EMPTY, url: '/' } },
        {
          provide: ActivatedRoute,
          useValue: {
            firstChild: null,
            paramMap: of({ get: () => null }),
            queryParamMap: of({ get: () => null }),
            snapshot: {
              paramMap: { get: () => null },
              queryParamMap: { get: () => null },
            },
          },
        },
        {
          provide: TelegramAuthService,
          useValue: { authenticateIfTelegramWebApp: vi.fn() },
        },
        { provide: AnalyticsService, useValue: { logEvent: vi.fn() } },
        { provide: TopMenuService, useValue: { visibilityChanged: vi.fn() } },
        {
          provide: SneatAuthStateService,
          useValue: { authState: of({ status: 'notAuthenticated' }) },
        },
      ],
    })
      .overrideComponent(App, {
        set: { imports: [], template: '', schemas: [CUSTOM_ELEMENTS_SCHEMA] },
      })
      .compileComponents();
  });

  it('creates the root component', () => {
    const fixture = TestBed.createComponent(App);
    expect(fixture.componentInstance).toBeTruthy();
  });
});
