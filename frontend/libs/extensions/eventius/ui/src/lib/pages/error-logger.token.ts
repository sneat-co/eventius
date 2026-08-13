import { InjectionToken } from '@angular/core';
import { ErrorLogger, IErrorLogger } from '@sneat/core';

/**
 * The standard Sneat ErrorLogger token, re-typed for this app's Angular.
 * @sneat/core is compiled against an older @angular/core, so its
 * InjectionToken class identity fails inject()'s overloads here even though
 * the RUNTIME token is the same object (same seam as the `as SneatApp` cast
 * in main.ts). Remove when the @sneat/* family is rebuilt on this Angular.
 */
export const ERROR_LOGGER = ErrorLogger as unknown as InjectionToken<IErrorLogger>;
