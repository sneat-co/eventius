import { Injectable, Injector, inject } from '@angular/core';
import { Firestore as AngularFirestore } from '@angular/fire/firestore';
import { SneatApiService } from '@sneat/api';
import { IIdAndBriefAndDbo } from '@sneat/core';
import { ModuleSpaceItemService } from '@sneat/space-services';
import { Observable } from 'rxjs';
import { IEventusEventBrief, IEventusEventDbo } from '../models/eventus-event';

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

  constructor() {
    const afs = inject(AngularFirestore);
    this.spaceItemService = new ModuleSpaceItemService<
      IEventusEventBrief,
      IEventusEventDbo
    >(inject(Injector), 'eventus', 'events', afs, this.sneatApiService);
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
