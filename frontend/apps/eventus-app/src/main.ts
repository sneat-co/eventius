// Main entry point for eventus.app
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
import { SneatApp } from '@sneat/core';
import { authRoutes } from '@sneat/auth-ui';
import { provideEventusInternal } from '@sneat/extension-eventus-internal';
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { eventusAppEnvironmentConfig } from './environments/environment';
import { registerIonicons } from './register-ionicons';

bootstrapApplication(App, {
  providers: [
    ...getStandardSneatProviders(eventusAppEnvironmentConfig),
    // 'eventus' is not yet in the published @sneat/core SneatApp union (0.9.0);
    // cast until a newer @sneat release adds it. The literal appId still flows
    // into analytics + the title strategy.
    provideAppInfo({ appId: 'eventus' as SneatApp, appTitle: 'Eventus' }),
    // withComponentInputBinding(): the ext-eventus event pages read spaceID (and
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
    // Binds the concrete eventus services to their contract tokens so the
    // shared pages/space-menu (which inject the I*Service tokens) resolve.
    ...provideEventusInternal(),
  ],
}).catch((err) => console.error(err));

registerIonicons();
