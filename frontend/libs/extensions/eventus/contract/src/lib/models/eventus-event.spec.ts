import { IIdAndBriefAndDbo } from '@sneat/core';
import {
  IHappeningBrief,
  IHappeningDbo,
} from '@sneat/extension-calendarius-contract';
import {
  IEventusEventBrief,
  IEventusEventDbo,
  selectEventListItems,
} from './eventus-event';

describe('IEventusEventDbo', () => {
  it('carries spaceIDs + created audit, with bringAlongListID optional', () => {
    const dbo: IEventusEventDbo = {
      spaceIDs: ['sp1'],
      createdAt: { seconds: 1, nanoseconds: 0 },
      createdBy: 'u1',
    };
    expect(dbo.spaceIDs?.[0]).toBe('sp1');
    expect(dbo.createdBy).toBe('u1');
    expect(dbo.bringAlongListID).toBeUndefined();
  });
});

describe('selectEventListItems', () => {
  const overlay = (
    id: string,
  ): IIdAndBriefAndDbo<IEventusEventBrief, IEventusEventDbo> => ({
    id,
    brief: {},
    dbo: { spaceIDs: ['sp1'], createdAt: { seconds: 1, nanoseconds: 0 }, createdBy: 'u1' },
  });
  const happening = (
    id: string,
    title: string,
    dbo?: Partial<IHappeningDbo>,
  ): IIdAndBriefAndDbo<IHappeningBrief, IHappeningDbo> => {
    const base = {
      type: 'single' as const,
      status: 'active' as const,
      kind: 'appointment' as const,
      title,
    };
    return { id, brief: base, dbo: { ...base, ...dbo } };
  };

  it('keeps only happenings that have an overlay (the event marker)', () => {
    const items = selectEventListItems(
      [overlay('h1'), overlay('h3')],
      [happening('h1', 'Party'), happening('h2', 'Dentist'), happening('h3', 'BBQ')],
    );
    expect(items.map((i) => i.id)).toEqual(['h1', 'h3']);
    expect(items.map((i) => i.title)).toEqual(['Party', 'BBQ']);
  });

  it('derives start from dtStarts when present', () => {
    const [item] = selectEventListItems(
      [overlay('h1')],
      [happening('h1', 'Party', { dtStarts: Date.UTC(2026, 0, 2, 10, 0) } as Partial<IHappeningDbo>)],
    );
    expect(item.start).toBe('2026-01-02T10:00:00.000Z');
  });

  it('falls back to the slot start date/time', () => {
    const [item] = selectEventListItems(
      [overlay('h1')],
      [happening('h1', 'Party', { slots: { s1: { repeats: 'once', start: { date: '2026-01-02', time: '10:00' } } } })],
    );
    expect(item.start).toBe('2026-01-02 10:00');
  });

  it('returns [] when no happenings have overlays', () => {
    expect(selectEventListItems([], [happening('h1', 'Party')])).toEqual([]);
  });
});
