import { Component, HostListener, computed, inject, signal } from '@angular/core';
import { NavigationEnd, Router, RouterLink } from '@angular/router';
import { filter, map } from 'rxjs';
import { toSignal } from '@angular/core/rxjs-interop';

type CockpitContext = 'space' | 'happening' | 'tournament';

@Component({
  selector: 'eventius-cockpit-shell',
  imports: [RouterLink],
  template: `
    @if (isCockpit()) {
      <div class="cockpit-layout" [class.is-open]="drawerOpen()">
        <button #drawerToggle class="drawer-toggle" type="button" aria-label="Open cockpit navigation" (click)="openDrawer(drawerToggle)">Menu</button>
        <button class="scrim" aria-label="Close navigation" (click)="closeDrawer()"></button>
        <aside class="cockpit-menu" aria-label="Cockpit navigation">
          <div class="brand"><a routerLink="/app">Eventius</a><span>Game room cockpit</span></div>
          <nav>
            @for (item of menuItems(); track item.label) {
              <a [routerLink]="item.url" [attr.aria-current]="item.active ? 'page' : null" (click)="closeDrawer()">{{ item.label }}</a>
            }
          </nav>
        </aside>
        <main id="main" class="cockpit-content"><ng-content /></main>
      </div>
    } @else {
      <main id="main" class="public-content"><ng-content /></main>
    }
  `,
  styles: `
    :host { display: block; min-height: 100dvh; color: var(--p-text-color, #172033); }
    .cockpit-layout { display: grid; grid-template-columns: 17.5rem minmax(0, 1fr); min-height: 100dvh; background: #f7f8fc; }
    .cockpit-menu { background: #111a31; color: #e8edff; padding: 1.5rem 1rem; }
    .brand { display: grid; gap: .2rem; padding: .25rem .65rem 1.5rem; }
    .brand a { color: white; font-size: 1.25rem; font-weight: 750; text-decoration: none; }
    .brand span { color: #aebbe2; font-size: .8rem; }
    nav { display: grid; gap: .2rem; } nav a { border-radius: .6rem; color: #d8e0fb; padding: .7rem .75rem; text-decoration: none; }
    nav a:hover, nav a:focus-visible, nav a[aria-current='page'] { background: #314677; color: white; outline: none; }
    .cockpit-content, .public-content { min-width: 0; }
    .scrim, .drawer-toggle { display: none; }
    @media (max-width: 700px) { .cockpit-layout { display:block; } .drawer-toggle { display:block; margin:.75rem; } .cockpit-menu { box-shadow: 8px 0 30px #0005; height:100dvh; left:0; position:fixed; top:0; transform:translateX(-105%); transition:transform .18s ease; width:17.5rem; z-index:20; } .is-open .cockpit-menu { transform:translateX(0); } .is-open .scrim { background:#0007; border:0; display:block; inset:0; position:fixed; width:100%; z-index:10; } }
  `,
})
export class CockpitShellComponent {
  private readonly router = inject(Router);
  private readonly url = toSignal(this.router.events.pipe(filter((event) => event instanceof NavigationEnd), map((event) => event.urlAfterRedirects)), { initialValue: this.router.url });
  readonly drawerOpen = signal(false);
  readonly isCockpit = computed(() => this.url().startsWith('/space/'));
  readonly context = computed<CockpitContext>(() => this.url().includes('/tournaments/') ? 'tournament' : this.url().includes('/events/') ? 'happening' : 'space');
  readonly menuItems = computed(() => {
    const url = this.url(); const space = url.split('/').slice(0, 4).join('/'); const eventID = url.match(/\/events\/([^/]+)/)?.[1];
    const items = [{ label: 'Dashboard', url: `${space}/events`, active: !eventID }, { label: 'Happenings', url: `${space}/events`, active: url.endsWith('/events') }];
    if (eventID && eventID !== 'new') items.push({ label: 'Overview', url: `${space}/events/${eventID}`, active: this.context() === 'happening' }, { label: 'Guests & RSVP', url: `${space}/events/${eventID}/responses`, active: url.includes('/responses') }, { label: 'Edit happening', url: `${space}/events/${eventID}/edit`, active: url.includes('/edit') });
    if (this.context() === 'tournament') items.push({ label: 'Entries & bracket', url, active: true });
    return items;
  });
  openDrawer(opener: HTMLElement): void { this.drawerOpen.set(true); queueMicrotask(() => document.querySelector<HTMLElement>('.cockpit-menu a')?.focus()); this.opener = opener; }
  private opener?: HTMLElement;
  closeDrawer(): void { if (this.drawerOpen()) { this.drawerOpen.set(false); queueMicrotask(() => this.opener?.focus()); } }
  @HostListener('document:keydown.escape') onEscape(): void { this.closeDrawer(); }
}
