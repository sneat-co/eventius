import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { IBringAlongSlot } from '../models/bring-along';
import { BringAlongService } from './bring-along.service';
import { EVENTUS_API_BASE_URL } from './event.service';

const openSlot: IBringAlongSlot = {
  id: 'slot1',
  label: 'Drinks',
  createdAt: '2026-06-18T00:00:00Z',
};

const claimedSlot: IBringAlongSlot = {
  ...openSlot,
  claimedBy: { ref: 'fam1', label: 'Smith Family' },
};

describe('BringAlongService', () => {
  let service: BringAlongService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: EVENTUS_API_BASE_URL, useValue: '' },
      ],
    });
    service = TestBed.inject(BringAlongService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('POSTs a slot definition', () => {
    service
      .defineSlot('space1', 'evt1', { label: 'Drinks' })
      .subscribe((slot) => expect(slot).toEqual(openSlot));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/slots',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ label: 'Drinks' });
    req.flush(openSlot, { status: 201, statusText: 'Created' });
  });

  it('GETs the event slots', () => {
    service
      .listSlots('space1', 'evt1')
      .subscribe((list) => expect(list).toEqual([openSlot]));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/slots',
    );
    expect(req.request.method).toBe('GET');
    req.flush([openSlot]);
  });

  it('POSTs a claim with ref and label', () => {
    service
      .claimSlot('space1', 'evt1', 'slot1', {
        ref: 'fam1',
        label: 'Smith Family',
      })
      .subscribe((slot) => expect(slot).toEqual(claimedSlot));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/slots/slot1/claim',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ ref: 'fam1', label: 'Smith Family' });
    req.flush(claimedSlot);
  });

  it('surfaces a 409 when the slot is already claimed', () => {
    let status: number | undefined;
    let nexted = false;
    service
      .claimSlot('space1', 'evt1', 'slot1', { ref: 'fam2', label: 'Brown Family' })
      .subscribe({
        next: () => (nexted = true),
        error: (err: { status: number }) => (status = err.status),
      });

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/slots/slot1/claim',
    );
    expect(req.request.method).toBe('POST');
    req.flush(
      { message: 'Slot already claimed' },
      { status: 409, statusText: 'Conflict' },
    );
    expect(nexted).toBe(false);
    expect(status).toBe(409);
  });

  it('POSTs a release with the claiming ref', () => {
    service
      .releaseSlot('space1', 'evt1', 'slot1', { ref: 'fam1' })
      .subscribe((slot) => expect(slot).toEqual(openSlot));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/slots/slot1/release',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ ref: 'fam1' });
    req.flush(openSlot);
  });
});
