import {
  ApplicationConfig,
  ErrorHandler,
  provideZonelessChangeDetection,
} from '@angular/core';
import {
  provideRouter,
  withComponentInputBinding,
  withRouterConfig,
} from '@angular/router';
import {
  getStandardSneatProviders,
  provideAppInfo,
  provideRolesByType,
} from '@sneat/app';
import { SneatApiBaseUrl } from '@sneat/api';
import { authRoutes } from '@sneat/auth-ui';
import { ErrorLogger, IErrorLogger, SneatApp } from '@sneat/core';
import { EVENTIUS_API_BASE_URL } from '@sneat/extension-eventius-contract';
import { provideEventius } from '@sneat/extension-eventius';
import { ChunkLoadErrorHandler } from '@sneat/logging';
import { eventiusAppEnvironmentConfig } from '../environments/environment';
import { appRoutes, fallbackRoute } from './app.routes';

// Uncaught errors must reach the user, not just the console: the standard
// providers wrap Angular's DEFAULT (console-only) handler with chunk-reload
// recovery, so a thrown error in a click handler was invisible in the UI.
// Compose the same chunk recovery around the standard ErrorLogger instead.
class ErrorLoggerErrorHandler implements ErrorHandler {
  constructor(private readonly errorLogger: IErrorLogger) {}

  handleError(error: unknown): void {
    this.errorLogger.logError(error);
  }
}

export const appConfig: ApplicationConfig = {
  providers: [
    // Angular 22 and Ionic 9 are zoneless by default. Keep the mode explicit
    // so a future provider change cannot quietly restore Zone.js behavior.
    provideZonelessChangeDetection(),
    ...getStandardSneatProviders(eventiusAppEnvironmentConfig),
    // AFTER getStandardSneatProviders so this ErrorHandler wins (last-wins,
    // same sanctioned override seam as SneatApiBaseUrl).
    {
      provide: ErrorHandler,
      deps: [ErrorLogger],
      useFactory: (errorLogger: IErrorLogger) =>
        new ChunkLoadErrorHandler(new ErrorLoggerErrorHandler(errorLogger)),
    },
    // 'eventius' is not yet in the published @sneat/core SneatApp union (0.9.0);
    // cast until a newer @sneat release adds it. The literal appId still flows
    // into analytics + the title strategy.
    provideAppInfo({ appId: 'eventius' as SneatApp, appTitle: 'Eventius' }),
    // withComponentInputBinding(): the ext-eventius event pages read spaceID (and
    // eventID) via input.required(), bound from the route params.
    // paramsInheritanceStrategy 'always': events/:eventID pages also inherit the
    // parent space route's :spaceType/:spaceID params (without this, a child
    // route that has its own param does not inherit the parent's).
    provideRouter(
      [...appRoutes, ...authRoutes, fallbackRoute],
      withComponentInputBinding(),
      withRouterConfig({ paramsInheritanceStrategy: 'always' }),
    ),
    provideRolesByType(undefined),
    // The Eventius client appends /api4eventius/... to this base. Reuse the
    // shared Sneat API origin and /v0 prefix so requests reach the backend
    // instead of falling through the eventius.app SPA worker.
    {
      provide: EVENTIUS_API_BASE_URL,
      deps: [SneatApiBaseUrl],
      useFactory: (apiBaseUrl: string) => apiBaseUrl.replace(/\/+$/, ''),
    },
    // Binds the concrete eventius services to their contract tokens so the
    // shared pages/space-menu (which inject the I*Service tokens) resolve.
    ...provideEventius(),
  ],
};
