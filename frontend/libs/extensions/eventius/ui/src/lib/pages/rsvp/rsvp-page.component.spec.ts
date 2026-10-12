import { HttpErrorResponse } from '@angular/common/http';
import { getRsvpResolveErrorMessage } from './rsvp-page.component';

describe('getRsvpResolveErrorMessage', () => {
  it('shows the invalid-link message for a missing RSVP token', () => {
    const error = new HttpErrorResponse({
      status: 404,
      error: { code: 'not_found', message: 'link not found' },
    });

    expect(getRsvpResolveErrorMessage(error)).toBe(
      'This RSVP link is invalid.',
    );
  });

  it('preserves backend messages for other resolve failures', () => {
    const error = new HttpErrorResponse({
      status: 503,
      error: { code: 'unavailable', message: 'service unavailable' },
    });

    expect(getRsvpResolveErrorMessage(error)).toBe('service unavailable');
  });
});
