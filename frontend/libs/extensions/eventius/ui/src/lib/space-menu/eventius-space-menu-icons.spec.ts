import { EVENTIUS_SPACE_MENU_ICONS } from './eventius-space-menu.component';

describe('retained Ionic island icons', () => {
  it('registers every icon used by the retained legacy menu locally', () => {
    expect(Object.keys(EVENTIUS_SPACE_MENU_ICONS)).toEqual(['listOutline']);
  });
});
