import { NgZone } from '@angular/core';
import { TestBed } from '@angular/core/testing';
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
});
