// Main entry point for eventius.app
import { ErrorHandler } from '@angular/core';
import { provideAnimationsAsync } from '@angular/platform-browser/animations/async';
import { providePrimeNG } from 'primeng/config';
import Aura from '@primeuix/themes/aura';
import { bootstrapApplication } from '@angular/platform-browser';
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
import { ErrorLogger, IErrorLogger, SneatApp } from '@sneat/core';
import { ChunkLoadErrorHandler } from '@sneat/logging';
import { authRoutes } from '@sneat/auth-ui';
import { provideEventius } from '@sneat/extension-eventius';
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { eventiusAppEnvironmentConfig } from './environments/environment';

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

bootstrapApplication(App, {
  providers: [
    provideAnimationsAsync(),
    providePrimeNG({ theme: { preset: Aura } }),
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
      [...appRoutes, ...authRoutes],
      withComponentInputBinding(),
      withRouterConfig({ paramsInheritanceStrategy: 'always' }),
    ),
    provideRolesByType(undefined),
    // Binds the concrete eventius services to their contract tokens so the
    // shared pages/space-menu (which inject the I*Service tokens) resolve.
    ...provideEventius(),
  ],
}).catch((err) => console.error(err));
