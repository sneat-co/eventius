import { buildRsvpRequest } from './rsvp';

describe('buildRsvpRequest', () => {
  it('captures the full set of fields when attending', () => {
    // (AC: rsvp-full-fields-captured) status yes + 2 adults + 1 child +
    // dietary "nut allergy" + comment.
    expect(
      buildRsvpRequest({
        status: 'yes',
        adults: 2,
        children: 1,
        dietary: 'nut allergy',
        comment: 'See you there',
      }),
    ).toEqual({
      status: 'yes',
      adults: 2,
      children: 1,
      dietary: 'nut allergy',
      comment: 'See you there',
    });
  });

  it('zeroes the headcounts when status is "no"', () => {
    // (AC: no-rsvp-zeroes-headcount) headcounts are forced to 0 regardless of
    // what the responder typed.
    expect(
      buildRsvpRequest({
        status: 'no',
        adults: 3,
        children: 2,
        dietary: '',
        comment: '',
      }),
    ).toEqual({ status: 'no', adults: 0, children: 0 });
  });

  it('keeps headcounts for "maybe"', () => {
    expect(
      buildRsvpRequest({
        status: 'maybe',
        adults: 1,
        children: 0,
        dietary: '',
        comment: '',
      }),
    ).toEqual({ status: 'maybe', adults: 1, children: 0 });
  });

  it('carries the trimmed self-identified name for an open-link response', () => {
    // (AC: attribution-by-link-type) the open link records a free-text name.
    expect(
      buildRsvpRequest({
        status: 'yes',
        adults: 1,
        children: 0,
        dietary: '',
        comment: '',
        selfIdentifiedName: '  Alex  ',
        selfIdentifiedFamilyName: ' Smith ',
      }),
    ).toEqual({
      status: 'yes',
      adults: 1,
      children: 0,
      selfIdentifiedName: 'Alex',
      selfIdentifiedFamilyName: 'Smith',
    });
  });

  it('omits self-identified names for a per-invitee response', () => {
    // (AC: attribution-by-link-type) a per-invitee form sends no name.
    const req = buildRsvpRequest({
      status: 'yes',
      adults: 1,
      children: 0,
      dietary: '',
      comment: '',
    });
    expect('selfIdentifiedName' in req).toBe(false);
    expect('selfIdentifiedFamilyName' in req).toBe(false);
  });

  it('drops blank dietary/comment', () => {
    const req = buildRsvpRequest({
      status: 'yes',
      adults: 1,
      children: 0,
      dietary: '   ',
      comment: '',
    });
    expect('dietary' in req).toBe(false);
    expect('comment' in req).toBe(false);
  });
});
