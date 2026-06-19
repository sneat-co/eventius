// Main entry point for eventus.app
import { bootstrapApplication } from '@angular/platform-browser';
import { provideRouter, withComponentInputBinding } from '@angular/router';
import {
  getStandardSneatProviders,
  provideAppInfo,
  provideRolesByType,
} from '@sneat/app';
import { SneatApp } from '@sneat/core';
import { authRoutes } from '@sneat/auth-ui';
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
    provideRouter([...appRoutes, ...authRoutes], withComponentInputBinding()),
    provideRolesByType(undefined),
  ],
}).catch((err) => console.error(err));

registerIonicons();
