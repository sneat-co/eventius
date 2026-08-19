import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { providePrimeNG } from 'primeng/config';
import Aura from '@primeuix/themes/aura';
import { CockpitShellComponent } from './cockpit-shell.component';

@Component({ template:'' }) class EmptyPage {}

describe('CockpitShellComponent', () => {
  afterEach(() => {
    document.querySelectorAll('.p-drawer-mask').forEach((element) => element.remove());
    document.body.classList.remove('p-overflow-hidden');
  });
  beforeEach(async () => TestBed.configureTestingModule({
    imports:[CockpitShellComponent],
    providers:[providePrimeNG({ theme:{ preset:Aura } }), provideRouter([
      { path:'r/:token', component:EmptyPage }, { path:'login', component:EmptyPage }, { path:'app', component:EmptyPage },
      { path:'space/:spaceType/:spaceID/events', component:EmptyPage },
      { path:'space/:spaceType/:spaceID/events/:eventID', component:EmptyPage },
      { path:'space/:spaceType/:spaceID/events/:eventID/:action', component:EmptyPage },
    ])],
  }).compileComponents());

  async function render(url: string) {
    await TestBed.inject(Router).navigateByUrl(url);
    const fixture = TestBed.createComponent(CockpitShellComponent); fixture.detectChanges();
    return fixture;
  }

  it('uses real router navigation and exposes the exact Space menu with one active item', async () => {
    const fixture = await render('/space/company/room/events');
    const text = fixture.nativeElement.querySelector('.desktop-menu').textContent;
    expect(text).toContain('Dashboard'); expect(text).toContain('Happenings'); expect(text).toContain('Calendar');
    expect(fixture.nativeElement.querySelectorAll('.desktop-menu [aria-current="page"]')).toHaveLength(1);
    expect(fixture.nativeElement.querySelector('.desktop-menu [aria-current="page"]').textContent).toContain('Happenings');
  });

  it.each([
    ['/space/company/room/events/cup','Overview'], ['/space/company/room/events/cup/edit','Edit'],
    ['/space/company/room/events/cup/responses','RSVP & responses'], ['/space/company/room/events/cup/invitees','Guests'],
  ])('has exactly one active Happening item for %s', async (url, label) => {
    const fixture = await render(url); const current = fixture.nativeElement.querySelectorAll('.desktop-menu [aria-current="page"]');
    expect(current).toHaveLength(1); expect(current[0].textContent).toContain(label);
    expect(fixture.nativeElement.querySelector('.desktop-menu').textContent).toContain('Booking & payment');
  });

  it.each(['/r/opaque-token','/login','/app'])('does not expose a private menu on %s', async (url) => {
    const fixture = await render(url); expect(fixture.nativeElement.querySelector('.cockpit-menu')).toBeNull();
    expect(fixture.nativeElement.querySelector('.drawer-toggle')).toBeNull();
  });

  it('uses Prime Drawer, focuses its first link, closes on Escape and restores the trigger', async () => {
    const fixture = await render('/space/company/room/events/cup');
    const trigger = fixture.nativeElement.querySelector('button.drawer-toggle') as HTMLElement;
    fixture.componentInstance.openDrawer(trigger); fixture.detectChanges(); await fixture.whenStable();
    fixture.componentInstance.focusDrawerFirst(); await new Promise<void>((resolve) => queueMicrotask(() => resolve()));
    expect(document.activeElement?.textContent).toContain('Happenings');
    const escape = new KeyboardEvent('keydown',{ key:'Escape', code:'Escape', bubbles:true });
    Object.defineProperty(escape, 'which', { value:27 });
    document.dispatchEvent(escape); fixture.detectChanges(); await fixture.whenStable();
    expect(fixture.componentInstance.drawerOpen()).toBe(false);
    document.body.querySelector('.p-drawer-mask')?.dispatchEvent(new Event('animationend'));
    await new Promise<void>((resolve) => queueMicrotask(() => resolve()));
    expect(document.activeElement).toBe(trigger);
  });

  it('keeps closed drawer links out of the accessibility tree', async () => {
    const fixture = await render('/space/company/room/events');
    expect(fixture.componentInstance.drawerOpen()).toBe(false);
    expect(document.body.querySelector('.p-drawer')).toBeNull();
  });
});
