// Vitest setup: initialize the Angular TestBed environment once per worker.
// Without this every TestBed-based spec fails with "initTestEnvironment was
// never called" — which silently exempted all component/service specs in this
// lib from actually running (found during the organiser-GTM engagement).
// Guarded because parts of the nx/vite Angular pipeline may have initialized
// the environment already for some invocation paths; init must be idempotent.
import '@angular/compiler';
import { getTestBed } from '@angular/core/testing';
import {
  BrowserTestingModule,
  platformBrowserTesting,
} from '@angular/platform-browser/testing';

try {
  getTestBed().initTestEnvironment(BrowserTestingModule, platformBrowserTesting(), {
    errorOnUnknownElements: true,
    errorOnUnknownProperties: true,
  });
} catch {
  // Already initialized by the runner — fine.
}
