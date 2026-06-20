import { IEventusEventDbo } from './eventus-event';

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

    const withList: IEventusEventDbo = { ...dbo, bringAlongListID: 'list1' };
    expect(withList.bringAlongListID).toBe('list1');
  });
});
