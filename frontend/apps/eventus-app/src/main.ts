// Main entry point for eventus.app
//
// Scaffold bootstrap: a minimal standalone Ionic app with a single placeholder
// home route. The Sneat framework wiring (auth, spaces, Firebase) is
// intentionally deferred until the Eventus domain starts being built.
import { bootstrapApplication } from '@angular/platform-browser';
import { provideRouter } from '@angular/router';
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { registerIonicons } from './register-ionicons';

bootstrapApplication(App, {
  providers: [provideRouter(appRoutes)],
}).catch((err) => console.error(err));

registerIonicons();
