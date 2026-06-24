import { InjectionToken } from '@angular/core';

/**
 * Base URL the Eventus API is served from (without a trailing slash), e.g.
 * `https://api.sneat.app`. Defaults to '' so requests are relative to the
 * app origin (`/api4eventus/...`). The app shell can override it.
 */
export const EVENTUS_API_BASE_URL = new InjectionToken<string>(
  'EVENTUS_API_BASE_URL',
  { providedIn: 'root', factory: () => '' },
);
