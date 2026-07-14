import { Injectable, Injector, inject } from '@angular/core';
import { Firestore as AngularFirestore } from '@angular/fire/firestore';
import { SneatApiService } from '@sneat/api';
import {
  IHappeningBrief,
  IHappeningDbo,
} from '@sneat/extension-calendarius-contract';
import {
  EVENT_HAPPENING_KIND,
  ICreateEventRequest,
  ICreateEventResponse,
  IEventiusEventListItem,
  IEventiusEventService,
  selectEventListItems,
} from '@sneat/extension-eventius-contract';
import { ModuleSpaceItemService } from '@sneat/space-services';
import { Observable, map } from 'rxjs';

/**
 * Firestore-direct access to a space's eventius events — the standard Sneat
 * pattern (`ModuleSpaceItemService`), the same one `HappeningService` uses.
 * Reads come straight from Firestore (space members, enforced by the shared
 * rules); writes that need server authority go through the backend
 * (`sneatApiService`). This replaces the old bespoke HTTP `EventService`.
 *
 * An eventius event IS a Calendarius happening of kind `'event'` — there is no
 * separate overlay document — so the list is just the space's happenings
 * narrowed to `kind == 'event'`.
 */
@Injectable({ providedIn: 'root' })
export class EventiusEventService implements IEventiusEventService {
  private readonly sneatApiService = inject(SneatApiService);

  // Happenings live in the Calendarius module; an eventius event IS a single
  // happening, read Firestore-direct via the same shared abstraction.
  private readonly happenings: ModuleSpaceItemService<
    IHappeningBrief,
    IHappeningDbo
  >;

  constructor() {
    const afs = inject(AngularFirestore);
    const injector = inject(Injector);
    this.happenings = new ModuleSpaceItemService<IHappeningBrief, IHappeningDbo>(
      injector,
      'calendarius',
      'happenings',
      afs,
      this.sneatApiService,
    );
  }

  /**
   * The space's eventius events: happenings of kind `'event'`, projected to list
   * rows. Firestore-direct (host/member view).
   */
  watchEvents(spaceID: string): Observable<IEventiusEventListItem[]> {
    return this.happenings
      .watchModuleSpaceItems<IHappeningDbo>(spaceID, {
        filter: [{ field: 'kind', operator: '==', value: EVENT_HAPPENING_KIND }],
      })
      .pipe(map((happenings) => selectEventListItems(happenings)));
  }

  /**
   * Create an event in the space. The write goes through the backend (prod
   * Firestore rules deny client writes); the authenticated SneatApiService
   * attaches the caller's bearer token and targets `/v0/api4eventius/...`. The
   * backend creates the Calendarius happening (kind `'event'`) and returns the
   * new id; the event itself is then read Firestore-direct. (AC: host-creates-event)
   */
  createEvent(
    spaceID: string,
    request: ICreateEventRequest,
  ): Observable<ICreateEventResponse> {
    return this.sneatApiService.post<ICreateEventResponse>(
      `api4eventius/spaces/${encodeURIComponent(spaceID)}/events`,
      request,
    );
  }
}
