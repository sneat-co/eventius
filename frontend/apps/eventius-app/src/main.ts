// Main entry point for eventius.app
import { bootstrapApplication } from '@angular/platform-browser';
import { App } from './app/app';
import { appConfig } from './app/app.config';
import { registerIonicons } from './register-ionicons';

bootstrapApplication(App, appConfig).catch((err) => console.error(err));

registerIonicons();
