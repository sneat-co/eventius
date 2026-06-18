// Main entry point for eventus.app
//
// Scaffold bootstrap: a minimal standalone Ionic app. The Sneat framework
// wiring (auth, spaces, Firebase) is intentionally deferred; this provides the
// pieces the event screens need today — HTTP client, Ionic, and router
// component-input-binding so route params reach page `input()`s.
import { provideHttpClient } from '@angular/common/http';
import { bootstrapApplication } from '@angular/platform-browser';
import { provideRouter, withComponentInputBinding } from '@angular/router';
import { provideIonicAngular } from '@ionic/angular/standalone';
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { registerIonicons } from './register-ionicons';

bootstrapApplication(App, {
  providers: [
    provideIonicAngular(),
    provideHttpClient(),
    provideRouter(appRoutes, withComponentInputBinding()),
  ],
}).catch((err) => console.error(err));

registerIonicons();
