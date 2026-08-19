import { Component } from '@angular/core';
import { Card } from 'primeng/card';
import { UserRequiredFieldsService } from '@sneat/auth-ui';
import { SpacesCardComponent } from '@sneat/space-components';
import { SpaceService } from '@sneat/space-services';

// Authenticated landing page for eventius.app. Reuses the shared
// SpacesCardComponent to list the user's spaces inside PrimeNG page chrome.
@Component({
  selector: 'eventius-home-page',
  imports: [
    Card,
    SpacesCardComponent,
  ],
  // SpaceService and UserRequiredFieldsService are @Injectable() (not
  // providedIn:'root' before @sneat 0.9.1). The embedded SpacesCard -> SpacesList
  // chain needs both, so this root-level landing page provides them.
  providers: [SpaceService, UserRequiredFieldsService],
  template: `
    <section class="chooser" aria-labelledby="chooser-title">
      <header><p class="eyebrow">Game room cockpit</p><h1 id="chooser-title">Choose a workspace</h1><p>Select the business or club whose events you want to run.</p></header>
      <p-card><sneat-spaces-card /></p-card>
    </section>
  `,
  styles: `.chooser{margin:0 auto;max-width:70rem;padding:clamp(1rem,4vw,3rem)}header{margin-bottom:1.5rem}h1{font-size:clamp(1.8rem,4vw,3rem);margin:.2rem 0}.eyebrow{color:var(--p-primary-color);font-weight:700;text-transform:uppercase}`,
})
export class EventiusHomePageComponent {}
