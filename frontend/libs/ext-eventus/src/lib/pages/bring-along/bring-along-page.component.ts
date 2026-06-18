import { Component, OnInit, computed, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonBackButton,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonInput,
  IonItem,
  IonLabel,
  IonList,
  IonListHeader,
  IonNote,
  IonSpinner,
  IonText,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { IBringAlongSlot } from '../../models/bring-along';
import { extractErrorMessage } from '../../services/api-error';
import { BringAlongService } from '../../services/bring-along.service';
import { EVENTUS_CURRENT_CLAIMANT } from '../../services/claimant';

// Bring-along screen for an event: the host defines slots (label + optional
// note); each slot shows as OPEN (with Claim) or CLAIMED ("{label} — {claimant}",
// with Release when the current claimant owns it). A 409 on claim shows a
// friendly message and refreshes the list.
// (AC: host-defines-slots, claim-prevents-duplicates)
@Component({
  selector: 'eventus-bring-along-page',
  templateUrl: './bring-along-page.component.html',
  imports: [
    FormsModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonBackButton,
    IonButton,
    IonContent,
    IonList,
    IonListHeader,
    IonItem,
    IonLabel,
    IonInput,
    IonNote,
    IonText,
    IonSpinner,
  ],
})
export class BringAlongPageComponent implements OnInit {
  private readonly bringAlongService = inject(BringAlongService);
  private readonly claimant = inject(EVENTUS_CURRENT_CLAIMANT);

  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected readonly slots = signal<IBringAlongSlot[]>([]);
  protected readonly loading = signal(true);
  protected readonly submitting = signal(false);
  protected readonly error = signal<string | undefined>(undefined);

  protected newLabel = '';
  protected newNote = '';

  /** The identity used for claim/release, shown in the header for clarity. */
  protected readonly claimantLabel = computed(() => this.claimant.label);

  ngOnInit(): void {
    this.loadSlots();
  }

  private loadSlots(): void {
    this.loading.set(true);
    this.bringAlongService.listSlots(this.spaceID(), this.eventID()).subscribe({
      next: (slots) => {
        this.slots.set(slots);
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.error.set(extractErrorMessage(err, 'Failed to load slots.'));
      },
    });
  }

  /** Whether the current claimant owns this slot (so they may release it). */
  protected claimedByMe(slot: IBringAlongSlot): boolean {
    return slot.claimedBy?.ref === this.claimant.ref;
  }

  /** Host defines a new slot. (AC: host-defines-slots) */
  protected addSlot(): void {
    const label = this.newLabel.trim();
    if (!label || this.submitting()) {
      return;
    }
    const note = this.newNote.trim();
    this.submitting.set(true);
    this.error.set(undefined);
    this.bringAlongService
      .defineSlot(this.spaceID(), this.eventID(), {
        label,
        ...(note ? { note } : {}),
      })
      .subscribe({
        next: (slot) => {
          this.slots.update((list) => [...list, slot]);
          this.newLabel = '';
          this.newNote = '';
          this.submitting.set(false);
        },
        error: (err: unknown) => {
          this.submitting.set(false);
          this.error.set(extractErrorMessage(err, 'Failed to add slot.'));
        },
      });
  }

  /** Claim an open slot. On 409 show a friendly message and refresh. */
  protected claim(slot: IBringAlongSlot): void {
    if (this.submitting()) {
      return;
    }
    this.submitting.set(true);
    this.error.set(undefined);
    this.bringAlongService
      .claimSlot(this.spaceID(), this.eventID(), slot.id, {
        ref: this.claimant.ref,
        label: this.claimant.label,
      })
      .subscribe({
        next: (updated) => {
          this.replaceSlot(updated);
          this.submitting.set(false);
        },
        error: (err: { status?: number }) => {
          this.submitting.set(false);
          if (err?.status === 409) {
            this.error.set('Already claimed by someone else.');
            this.loadSlots();
          } else {
            this.error.set(extractErrorMessage(err, 'Failed to claim slot.'));
          }
        },
      });
  }

  /** Release a slot the current claimant owns, returning it to open. */
  protected release(slot: IBringAlongSlot): void {
    if (this.submitting()) {
      return;
    }
    this.submitting.set(true);
    this.error.set(undefined);
    this.bringAlongService
      .releaseSlot(this.spaceID(), this.eventID(), slot.id, {
        ref: this.claimant.ref,
      })
      .subscribe({
        next: (updated) => {
          this.replaceSlot(updated);
          this.submitting.set(false);
        },
        error: (err: unknown) => {
          this.submitting.set(false);
          this.error.set(extractErrorMessage(err, 'Failed to release slot.'));
        },
      });
  }

  private replaceSlot(updated: IBringAlongSlot): void {
    this.slots.update((list) =>
      list.map((s) => (s.id === updated.id ? updated : s)),
    );
  }
}
