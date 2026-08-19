export const CLUB_NIGHT_DRAFT_STORAGE_KEY =
  'eventius.weekly-club-night.draft.v1';

const encoder = new TextEncoder();

export interface ClubNightDraftProgress {
  readonly spaceID: string;
  readonly spaceType: string;
  readonly eventID?: string;
  readonly openRsvpUrl?: string;
}

export interface ClubNightDraft {
  readonly schemaVersion: 1;
  readonly requestID: string;
  readonly groupName: string;
  readonly title: string;
  readonly start: string;
  readonly location: string;
  readonly description: string;
  readonly durationMinutes: number;
  readonly capacity?: number;
  readonly progress?: ClubNightDraftProgress;
  readonly updatedAt: string;
}

export interface ClubNightDraftStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
}

export function newClubNightDraft(
  requestID: string,
  updatedAt = new Date().toISOString(),
): ClubNightDraft {
  return {
    schemaVersion: 1,
    requestID,
    groupName: '',
    title: '',
    start: '',
    location: '',
    description: '',
    durationMinutes: 60,
    updatedAt,
  };
}

export function loadClubNightDraft(
  storage: ClubNightDraftStorage,
): ClubNightDraft | undefined {
  const serialized = storage.getItem(CLUB_NIGHT_DRAFT_STORAGE_KEY);
  if (!serialized) return undefined;
  try {
    const value: unknown = JSON.parse(serialized);
    return isClubNightDraft(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

export function saveClubNightDraft(
  storage: ClubNightDraftStorage,
  draft: ClubNightDraft,
): void {
  if (!isClubNightDraft(draft)) throw new Error('Invalid club-night draft');
  storage.setItem(CLUB_NIGHT_DRAFT_STORAGE_KEY, JSON.stringify(draft));
}

export function clearClubNightDraft(storage: ClubNightDraftStorage): void {
  storage.removeItem(CLUB_NIGHT_DRAFT_STORAGE_KEY);
}

export function clubNightPublishErrors(draft: ClubNightDraft): readonly string[] {
  const errors: string[] = [];
  if (!draft.groupName.trim()) errors.push('Organising group is required.');
  if (!draft.title.trim()) errors.push('Event title is required.');
  if (!draft.start || Number.isNaN(Date.parse(draft.start))) {
    errors.push('Choose a valid date and time.');
  }
  if (!draft.location.trim()) errors.push('Location is required.');
  if (!Number.isInteger(draft.durationMinutes) || draft.durationMinutes < 1) {
    errors.push('Duration must be a positive number of minutes.');
  }
  if (
    draft.capacity !== undefined &&
    (!Number.isSafeInteger(draft.capacity) || draft.capacity < 1)
  ) {
    errors.push('Capacity must be a positive whole number.');
  }
  return errors;
}

export function isClubNightDraft(value: unknown): value is ClubNightDraft {
  if (!value || typeof value !== 'object') return false;
  const draft = value as Partial<ClubNightDraft>;
  if (
    draft.schemaVersion !== 1 ||
    !boundedID(draft.requestID, 128) ||
    !boundedText(draft.groupName, 100) ||
    !boundedText(draft.title, 100) ||
    !boundedText(draft.start, 128) ||
    !boundedText(draft.location, 200) ||
    !boundedText(draft.description, 5000) ||
    !Number.isInteger(draft.durationMinutes) ||
    (draft.durationMinutes ?? 0) < 1 ||
    (draft.durationMinutes ?? 0) > 7 * 24 * 60 ||
    (draft.capacity !== undefined &&
      (!Number.isSafeInteger(draft.capacity) || draft.capacity < 1)) ||
    typeof draft.updatedAt !== 'string' ||
    Number.isNaN(Date.parse(draft.updatedAt))
  ) {
    return false;
  }
  return draft.progress === undefined || isDraftProgress(draft.progress);
}

function isDraftProgress(value: ClubNightDraftProgress): boolean {
  if (
    !value ||
    !boundedID(value.spaceID, 200) ||
    !boundedID(value.spaceType, 64) ||
    (value.eventID !== undefined && !boundedID(value.eventID, 200)) ||
    (value.openRsvpUrl !== undefined && !safeWebUrl(value.openRsvpUrl))
  ) {
    return false;
  }
  return value.openRsvpUrl === undefined || value.eventID !== undefined;
}

function boundedText(value: unknown, maxBytes: number): value is string {
  return typeof value === 'string' && encoder.encode(value).length <= maxBytes;
}

function boundedID(value: unknown, maxBytes: number): value is string {
  return (
    boundedText(value, maxBytes) &&
    value.length > 0 &&
    /^[A-Za-z0-9._:-]+$/.test(value)
  );
}

function safeWebUrl(value: string): boolean {
  if (!boundedText(value, 2048)) return false;
  try {
    const url = new URL(value);
    return url.protocol === 'https:' || url.protocol === 'http:';
  } catch {
    return false;
  }
}
