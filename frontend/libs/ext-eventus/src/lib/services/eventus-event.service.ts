import { Injectable, Injector, inject } from '@angular/core';
import { Firestore as AngularFirestore } from '@angular/fire/firestore';
import { SneatApiService } from '@sneat/api';
import { IIdAndBriefAndDbo } from '@sneat/core';
import {
  IHappeningBrief,
  IHappeningDbo,
} from '@sneat/extension-calendarius-core';
import { ModuleSpaceItemService } from '@sneat/space-services';
import { Observable, combineLatest, map } from 'rxjs';
import {
  IEventusEventBrief,
  IEventusEventDbo,
  IEventusEventListItem,
  selectEventListItems,
} from '../models/eventus-event';

/**
 * Firestore-direct access to the eventus hosting overlays in a space — the
 * standard Sneat pattern (`ModuleSpaceItemService`), the same one
 * `HappeningService` uses. Reads come straight from Firestore (space members,
 * enforced by the shared rules); writes that need server authority go through
 * the backend (`sneatApiService`). This replaces the old bespoke HTTP
 * `EventService`.
 *
 * Each overlay's id equals the happeningID it annotates; to render an events
 * list, join these ids with the happenings (via `HappeningService`).
 */
@Injectable({ providedIn: 'root' })
export class EventusEventService {
  private readonly sneatApiService = inject(SneatApiService);
  private readonly spaceItemService: ModuleSpaceItemService<
    IEventusEventBrief,
    IEventusEventDbo
  >;

  // Happenings live in the Calendarius module; an eventus event IS a single
  // happening, read Firestore-direct via the same shared abstraction.
  private readonly happenings: ModuleSpaceItemService<
    IHappeningBrief,
    IHappeningDbo
  >;

  constructor() {
    const afs = inject(AngularFirestore);
    const injector = inject(Injector);
    this.spaceItemService = new ModuleSpaceItemService<
      IEventusEventBrief,
      IEventusEventDbo
    >(injector, 'eventus', 'events', afs, this.sneatApiService);
    this.happenings = new ModuleSpaceItemService<IHappeningBrief, IHappeningDbo>(
      injector,
      'calendarius',
      'happenings',
      afs,
      this.sneatApiService,
    );
  }

  /**
   * The space's eventus events: single happenings that have an eventus overlay,
   * projected to list rows. Firestore-direct (host/member view).
   */
  watchEvents(spaceID: string): Observable<IEventusEventListItem[]> {
    return combineLatest([
      this.watchEventOverlays(spaceID),
      this.happenings.watchModuleSpaceItems<IHappeningDbo>(spaceID, {
        filter: [{ field: 'type', operator: '==', value: 'single' }],
      }),
    ]).pipe(
      map(([overlays, happenings]) =>
        selectEventListItems(overlays, happenings),
      ),
    );
  }

  /**
   * Watch the eventus hosting overlays of a space (one per hosted event; id =
   * happeningID). Firestore-direct.
   */
  watchEventOverlays(
    spaceID: string,
  ): Observable<IIdAndBriefAndDbo<IEventusEventBrief, IEventusEventDbo>[]> {
    return this.spaceItemService.watchModuleSpaceItems<IEventusEventDbo>(
      spaceID,
    );
  }
}
