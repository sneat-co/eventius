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
