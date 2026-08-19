import {
  CLUB_NIGHT_DRAFT_STORAGE_KEY,
  ClubNightDraft,
  ClubNightDraftStorage,
  clearClubNightDraft,
  clubNightPublishErrors,
  loadClubNightDraft,
  newClubNightDraft,
  saveClubNightDraft,
} from './club-night-draft';

class MemoryStorage implements ClubNightDraftStorage {
  readonly values = new Map<string, string>();
  getItem(key: string) {
    return this.values.get(key) ?? null;
  }
  setItem(key: string, value: string) {
    this.values.set(key, value);
  }
  removeItem(key: string) {
    this.values.delete(key);
  }
}

const completeDraft = (): ClubNightDraft => ({
  ...newClubNightDraft('night:request-1', '2026-08-14T20:00:00.000Z'),
  groupName: 'Harbour Games Club',
  title: 'Thursday club night',
  start: '2026-08-20T19:00:00.000Z',
  location: 'Harbour Hall',
  description: 'Bring a favourite game.',
  durationMinutes: 180,
  capacity: 40,
});

describe('club-night draft', () => {
  it('round-trips the signed-out fields and resumable publish progress', () => {
    const storage = new MemoryStorage();
    const draft: ClubNightDraft = {
      ...completeDraft(),
      progress: {
        spaceID: 'club-space',
        spaceType: 'team',
        eventID: 'event-1',
        openRsvpUrl: 'https://eventius.app/r/open-token',
      },
    };

    saveClubNightDraft(storage, draft);
    expect(loadClubNightDraft(storage)).toEqual(draft);
  });

  it('fails closed on corrupt, oversized and inconsistent stored state', () => {
    const storage = new MemoryStorage();
    storage.setItem(CLUB_NIGHT_DRAFT_STORAGE_KEY, '{not-json');
    expect(loadClubNightDraft(storage)).toBeUndefined();

    storage.setItem(
      CLUB_NIGHT_DRAFT_STORAGE_KEY,
      JSON.stringify({ ...completeDraft(), title: 'x'.repeat(101) }),
    );
    expect(loadClubNightDraft(storage)).toBeUndefined();

    storage.setItem(
      CLUB_NIGHT_DRAFT_STORAGE_KEY,
      JSON.stringify({
        ...completeDraft(),
        progress: {
          spaceID: 'club-space',
          spaceType: 'team',
          openRsvpUrl: 'https://eventius.app/r/orphan',
        },
      }),
    );
    expect(loadClubNightDraft(storage)).toBeUndefined();
  });

  it('separates draft persistence from publish validation', () => {
    const storage = new MemoryStorage();
    const empty = newClubNightDraft(
      'night:request-2',
      '2026-08-14T20:00:00.000Z',
    );
    saveClubNightDraft(storage, empty);

    expect(loadClubNightDraft(storage)).toEqual(empty);
    expect(clubNightPublishErrors(empty)).toEqual([
      'Organising group is required.',
      'Event title is required.',
      'Choose a valid date and time.',
      'Location is required.',
    ]);
    expect(clubNightPublishErrors(completeDraft())).toEqual([]);
  });

  it('clears only the club-night draft key after a durable handoff', () => {
    const storage = new MemoryStorage();
    storage.setItem('another-key', 'keep');
    saveClubNightDraft(storage, completeDraft());

    clearClubNightDraft(storage);

    expect(loadClubNightDraft(storage)).toBeUndefined();
    expect(storage.getItem('another-key')).toBe('keep');
  });
});
