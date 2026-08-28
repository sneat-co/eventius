import { IRsvpLink } from '@sneat/extension-eventius-contract';
import { ShareLinksPageComponent } from './share-links-page.component';

describe('ShareLinksPageComponent', () => {
  it('renders an RSVP URL as an SVG QR data URL', () => {
    const link: IRsvpLink = {
      token: 'tok-open',
      url: 'https://eventius.sneat.app/r/tok-open',
      kind: 'open',
    };
    const component = Object.create(ShareLinksPageComponent.prototype) as {
      render(link: IRsvpLink): { qr: string };
    };

    const rendered = component.render(link);

    expect(rendered.qr).toMatch(/^data:image\/svg\+xml;charset=utf-8,/);
    expect(decodeURIComponent(rendered.qr)).toContain('<svg');
  });
});
