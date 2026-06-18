import { extractErrorMessage } from './api-error';

describe('extractErrorMessage', () => {
  it('reads the IApiError message from an HttpErrorResponse body', () => {
    expect(
      extractErrorMessage(
        { error: { code: 'forbidden', message: 'Nope' } },
        'fallback',
      ),
    ).toBe('Nope');
  });

  it('falls back when there is no error body', () => {
    expect(extractErrorMessage({}, 'fallback')).toBe('fallback');
  });
});
