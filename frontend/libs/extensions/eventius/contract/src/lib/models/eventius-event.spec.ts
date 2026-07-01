import { IIdAndBriefAndDbo } from '@sneat/core';
import {
  IHappeningBrief,
  IHappeningDbo,
} from '@sneat/extension-calendarius-contract';
import { selectEventListItems } from './eventius-event';

describe('selectEventListItems', () => {
  const happening = (
    id: string,
    title: string,
    kind: 'event' | 'appointment',
    dbo?: Partial<IHappeningDbo>,
  ): IIdAndBriefAndDbo<IHappeningBrief, IHappeningDbo> => {
    const base = {
      type: 'single' as const,
      status: 'active' as const,
      kind,
      title,
    };
    return { id, brief: base, dbo: { ...base, ...dbo } };
  };

  it('keeps only happenings of kind "event"', () => {
    const items = selectEventListItems([
      happening('h1', 'Party', 'event'),
      happening('h2', 'Dentist', 'appointment'),
      happening('h3', 'BBQ', 'event'),
    ]);
    expect(items.map((i) => i.id)).toEqual(['h1', 'h3']);
    expect(items.map((i) => i.title)).toEqual(['Party', 'BBQ']);
  });

  it('derives start from dtStarts when present', () => {
    const [item] = selectEventListItems([
      happening('h1', 'Party', 'event', {
        dtStarts: Date.UTC(2026, 0, 2, 10, 0),
      } as Partial<IHappeningDbo>),
    ]);
    expect(item.start).toBe('2026-01-02T10:00:00.000Z');
  });

  it('falls back to the slot start date/time', () => {
    const [item] = selectEventListItems([
      happening('h1', 'Party', 'event', {
        slots: {
          s1: { repeats: 'once', start: { date: '2026-01-02', time: '10:00' } },
        },
      }),
    ]);
    expect(item.start).toBe('2026-01-02 10:00');
  });

  it('returns [] when no happenings are events', () => {
    expect(
      selectEventListItems([happening('h1', 'Dentist', 'appointment')]),
    ).toEqual([]);
  });
});
