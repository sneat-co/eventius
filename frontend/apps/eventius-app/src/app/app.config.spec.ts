import { NgZone } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { SneatApiBaseUrl } from '@sneat/api';
import { EVENTIUS_API_BASE_URL } from '@sneat/extension-eventius-contract';
import { appConfig } from './app.config';

describe('appConfig', () => {
  it('boots the Eventius app with Angular zoneless change detection', () => {
    TestBed.configureTestingModule({ providers: appConfig.providers });

    // NoopNgZone is Angular's public runtime behavior for
    // provideZonelessChangeDetection(). The implementation class is not a
    // public Angular export, so asserting the injected service guards the
    // application configuration without importing private framework API.
    expect(TestBed.inject(NgZone).constructor.name).toBe('NoopNgZone');
  });

  it('places the fallback after the auth login route', () => {
    TestBed.configureTestingModule({ providers: appConfig.providers });

    const routes = TestBed.inject(Router).config;
    const loginIndex = routes.findIndex((route) => route.path === 'login');
    const fallbackIndex = routes.findIndex((route) => route.path === '**');

    expect(loginIndex).toBeGreaterThanOrEqual(0);
    expect(fallbackIndex).toBeGreaterThan(loginIndex);
  });

  it('routes Eventius API calls through the shared Sneat API base', () => {
    TestBed.configureTestingModule({ providers: appConfig.providers });

    const apiBaseUrl = TestBed.inject(SneatApiBaseUrl);
    expect(TestBed.inject(EVENTIUS_API_BASE_URL)).toBe(
      apiBaseUrl.replace(/\/+$/, ''),
    );
    expect(TestBed.inject(EVENTIUS_API_BASE_URL)).toMatch(/\/v0$/);
  });
});
