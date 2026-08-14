import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router } from '@angular/router';
import { Subject } from 'rxjs';
import { CockpitShellComponent } from './cockpit-shell.component';

describe('CockpitShellComponent', () => {
  const events = new Subject<unknown>();
  const router = { events, url: '/space/company/room/events/cup-2026' };

  beforeEach(async () => TestBed.configureTestingModule({ imports: [CockpitShellComponent], providers: [{ provide: Router, useValue: router }, { provide: ActivatedRoute, useValue: { snapshot: {} } }] }).compileComponents());

  it('renders a non-empty contextual menu for a cold Happening URL', () => {
    const fixture = TestBed.createComponent(CockpitShellComponent);
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelectorAll('nav a').length).toBeGreaterThan(2);
    expect(fixture.nativeElement.querySelector('[aria-current="page"]')).toBeTruthy();
  });

  it('does not reserve a private menu for a public RSVP URL', () => {
    router.url = '/r/opaque-token';
    const fixture = TestBed.createComponent(CockpitShellComponent);
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('.cockpit-menu')).toBeNull();
  });

  it('opens the narrow-screen drawer and closes it with Escape', () => {
    router.url = '/space/company/room/events/cup-2026';
    const fixture = TestBed.createComponent(CockpitShellComponent);
    fixture.detectChanges();
    const toggle = fixture.nativeElement.querySelector('.drawer-toggle') as HTMLButtonElement;
    toggle.click(); fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('.cockpit-layout').classList).toContain('is-open');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })); fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('.cockpit-layout').classList).not.toContain('is-open');
  });
});
