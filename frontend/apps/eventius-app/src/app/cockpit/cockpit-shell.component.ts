import { Component, ElementRef, computed, inject, signal, viewChild } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { toSignal } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink } from '@angular/router';
import { ButtonDirective } from 'primeng/button';
import { Drawer } from 'primeng/drawer';
import { filter, map } from 'rxjs';

interface MenuItem { key: string; label: string; url?: string; comingSoon?: boolean }
interface MenuGroup { label: string; items: MenuItem[] }

@Component({
  selector: 'eventius-cockpit-shell',
  imports: [ButtonDirective, Drawer, NgTemplateOutlet, RouterLink],
  template: `
    @if (isCockpit()) {
      <div class="cockpit-layout">
        <button pButton #drawerToggle class="drawer-toggle" type="button" aria-label="Open cockpit navigation"
          [attr.aria-expanded]="drawerOpen()" aria-controls="cockpit-mobile-navigation"
          (click)="openDrawer(drawerToggle)">Menu</button>
        <aside class="cockpit-menu desktop-menu" aria-label="Cockpit navigation">
          <ng-container [ngTemplateOutlet]="navigation" />
        </aside>
        <p-drawer id="cockpit-mobile-navigation" header="Cockpit navigation" ariaCloseLabel="Close cockpit navigation"
          [visible]="drawerOpen()" (visibleChange)="drawerOpen.set($event)" (onShow)="focusDrawerFirst()"
          (onHide)="restoreDrawerFocus()" [modal]="true" [dismissible]="true" [closeOnEscape]="true" [blockScroll]="true">
          <nav aria-label="Cockpit navigation">
            @for (group of menuGroups(); track group.label) {
              <h2>{{ group.label }}</h2>
              @for (item of group.items; track item.key) {
                @if (item.url) {
                  <a #drawerFirstLink [routerLink]="item.url" [attr.aria-current]="item.key === activeKey() ? 'page' : null"
                    (click)="drawerOpen.set(false)">{{ item.label }}</a>
                } @else {
                  <span class="disabled-item" aria-disabled="true">{{ item.label }} <small>Coming soon</small></span>
                }
              }
            }
          </nav>
        </p-drawer>
        <main id="main" class="cockpit-content"><ng-content /></main>
      </div>
    } @else {
      <main id="main" class="public-content"><ng-content /></main>
    }
    <ng-template #navigation>
      <div class="brand"><a routerLink="/app">Eventius</a><span>Game room cockpit</span></div>
      <nav aria-label="Cockpit navigation">
        @for (group of menuGroups(); track group.label) {
          <h2>{{ group.label }}</h2>
          @for (item of group.items; track item.key) {
            @if (item.url) {
              <a [routerLink]="item.url" [attr.aria-current]="item.key === activeKey() ? 'page' : null">{{ item.label }}</a>
            } @else {
              <span class="disabled-item" aria-disabled="true">{{ item.label }} <small>Coming soon</small></span>
            }
          }
        }
      </nav>
    </ng-template>
  `,
  styles: `
    :host { display:block; min-height:100dvh; color:var(--p-text-color); }
    .cockpit-layout { display:grid; grid-template-columns:17.5rem minmax(0,1fr); min-height:100dvh; background:var(--p-surface-50); }
    .cockpit-menu { background:var(--p-primary-950); color:var(--p-primary-50); padding:1.5rem 1rem; }
    .brand { display:grid; gap:.2rem; padding:.25rem .65rem 1.25rem; }
    .brand a { color:inherit; font-size:1.25rem; font-weight:750; text-decoration:none; }
    .brand span, small { color:var(--p-primary-200); font-size:.75rem; }
    nav { display:grid; gap:.18rem; } nav h2 { color:var(--p-primary-200); font-size:.7rem; letter-spacing:.08em; margin:1rem .7rem .3rem; text-transform:uppercase; }
    nav a, .disabled-item { border-radius:var(--p-border-radius-md); display:block; padding:.68rem .75rem; }
    nav a { color:inherit; text-decoration:none; } nav a:hover, nav a:focus-visible, nav a[aria-current='page'] { background:var(--p-primary-700); color:white; outline:none; }
    .disabled-item { cursor:not-allowed; opacity:.62; } .disabled-item small { float:right; }
    .cockpit-content,.public-content { min-width:0; } .drawer-toggle { display:none; position:relative; z-index:2; }
    p-drawer nav { color:var(--p-text-color); }
    @media (max-width:700px) { .cockpit-layout { display:block; } .desktop-menu { display:none; } .drawer-toggle { display:inline-block; margin:.75rem; } }
  `,
})
export class CockpitShellComponent {
  private readonly router = inject(Router);
  private readonly drawerFirstLink = viewChild<ElementRef<HTMLAnchorElement>>('drawerFirstLink');
  private opener?: HTMLElement;
  private readonly url = toSignal(this.router.events.pipe(filter((event) => event instanceof NavigationEnd), map((event) => event.urlAfterRedirects)), { initialValue: this.router.url });
  readonly drawerOpen = signal(false);
  readonly isCockpit = computed(() => this.url().startsWith('/space/'));
  readonly activeKey = computed(() => {
    const url = this.url();
    if (/\/responses(?:\/|$)/.test(url)) return 'responses';
    if (/\/invitees(?:\/|$)/.test(url)) return 'guests';
    if (/\/share-links(?:\/|$)/.test(url)) return 'share';
    if (/\/bring-along(?:\/|$)/.test(url)) return 'bring-along';
    if (/\/edit(?:\/|$)/.test(url)) return 'edit';
    if (/\/tournaments\//.test(url)) return 'tournament';
    if (/\/events\/[^/]+\/?$/.test(url)) return 'overview';
    if (/\/events\/?$/.test(url)) return 'happenings';
    return '';
  });
  readonly menuGroups = computed<MenuGroup[]>(() => {
    const url = this.url();
    const space = url.split('/').slice(0, 4).join('/');
    const eventID = url.match(/\/events\/([^/]+)/)?.[1];
    const groups: MenuGroup[] = [{ label:'Space', items:[
      { key:'dashboard', label:'Dashboard', comingSoon:true },
      { key:'happenings', label:'Happenings', url:`${space}/events` },
      { key:'calendar', label:'Calendar', comingSoon:true },
    ] }];
    if (eventID && eventID !== 'new') groups.push({ label:'Happening', items:[
      { key:'overview', label:'Overview', url:`${space}/events/${eventID}` },
      { key:'edit', label:'Edit', url:`${space}/events/${eventID}/edit` },
      { key:'prices', label:'Prices', comingSoon:true },
      { key:'responses', label:'RSVP & responses', url:`${space}/events/${eventID}/responses` },
      { key:'guests', label:'Guests', url:`${space}/events/${eventID}/invitees` },
      { key:'share', label:'Invitations & sharing', url:`${space}/events/${eventID}/share-links` },
      { key:'bring-along', label:'Bring along', url:`${space}/events/${eventID}/bring-along` },
      { key:'booking', label:'Booking & payment', comingSoon:true },
      { key:'tournaments', label:'Tournaments', comingSoon:true },
    ] });
    if (url.includes('/tournaments/')) groups.push({ label:'Tournament', items:[
      { key:'entries', label:'Entries', comingSoon:true }, { key:'tournament', label:'Bracket', comingSoon:true }, { key:'results', label:'Results', comingSoon:true },
    ] });
    return groups;
  });
  openDrawer(opener: HTMLElement): void { this.opener = opener; this.drawerOpen.set(true); }
  focusDrawerFirst(): void { queueMicrotask(() => this.drawerFirstLink()?.nativeElement.focus()); }
  restoreDrawerFocus(): void { queueMicrotask(() => this.opener?.focus()); }
}
