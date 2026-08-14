import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { BaseAppComponent } from '@sneat/app';
import { CockpitShellComponent } from './cockpit/cockpit-shell.component';

// Extends BaseAppComponent for the shared app lifecycle (redirect sign-in
// completion, title strategy, analytics and current-space clearing. The shell
// owns navigation presentation only: public/auth routes get no private menu,
// while Space routes receive the responsive cockpit context menu.
@Component({
  selector: 'eventius-root',
  template: `
    <eventius-cockpit-shell><router-outlet /></eventius-cockpit-shell>
  `,
  imports: [
    CockpitShellComponent,
    RouterOutlet,
  ],
})
export class App extends BaseAppComponent {}
