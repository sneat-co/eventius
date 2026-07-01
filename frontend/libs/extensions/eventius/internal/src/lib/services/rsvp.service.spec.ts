import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import {
  EVENTIUS_API_BASE_URL,
  IRsvp,
  IRsvpContext,
  ISubmitRsvpRequest,
} from '@sneat/extension-eventius-contract';
import { RsvpService } from './rsvp.service';

const context: IRsvpContext = {
  eventTitle: "Sophie's 10th Birthday",
  eventStart: '2026-07-01T15:00:00Z',
  eventLocation: 'The park',
  open: true,
  kind: 'open',
};

const rsvp: IRsvp = {
  id: 'rsvp1',
  status: 'yes',
  adults: 2,
  children: 1,
  dietary: 'nut allergy',
  comment: 'Looking forward to it',
  viaAccount: false,
  submittedAt: '2026-06-18T10:00:00Z',
};

describe('RsvpService', () => {
  let service: RsvpService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: EVENTIUS_API_BASE_URL, useValue: '' },
      ],
    });
    service = TestBed.inject(RsvpService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('GETs the public RSVP context for a token', () => {
    service
      .resolveToken('tok-open')
      .subscribe((ctx) => expect(ctx).toEqual(context));

    const req = httpMock.expectOne('/api4eventius/rsvp/tok-open');
    expect(req.request.method).toBe('GET');
    req.flush(context);
  });

  it('POSTs the full RSVP body and returns the saved RSVP', () => {
    const body: ISubmitRsvpRequest = {
      status: 'yes',
      adults: 2,
      children: 1,
      dietary: 'nut allergy',
      comment: 'Looking forward to it',
    };

    service
      .submitRsvp('tok-open', body)
      .subscribe((saved) => expect(saved).toEqual(rsvp));

    const req = httpMock.expectOne('/api4eventius/rsvp/tok-open');
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual(body);
    req.flush(rsvp);
  });

  it('PUTs an update keyed by rsvp id and returns the saved RSVP', () => {
    // (AC: rsvp-can-be-changed) an open-link responder changes their response.
    const body: ISubmitRsvpRequest = {
      status: 'maybe',
      adults: 1,
      children: 0,
      selfIdentifiedName: 'Alex',
    };

    service
      .updateRsvp('tok-open', 'rsvp1', body)
      .subscribe((saved) => expect(saved).toEqual(rsvp));

    const req = httpMock.expectOne('/api4eventius/rsvp/tok-open/rsvp1');
    expect(req.request.method).toBe('PUT');
    expect(req.request.body).toEqual(body);
    req.flush(rsvp);
  });

  it('GETs the event RSVPs for the host view', () => {
    // (AC: attribution-by-link-type) host lists all responses.
    service
      .listRsvps('space1', 'event1')
      .subscribe((list) => expect(list).toEqual([rsvp]));

    const req = httpMock.expectOne(
      '/api4eventius/spaces/space1/events/event1/rsvps',
    );
    expect(req.request.method).toBe('GET');
    req.flush([rsvp]);
  });

  it('prefixes the configured base URL', () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: EVENTIUS_API_BASE_URL, useValue: 'https://api.example' },
      ],
    });
    const svc = TestBed.inject(RsvpService);
    const mock = TestBed.inject(HttpTestingController);
    svc.resolveToken('tok-open').subscribe();
    mock.expectOne('https://api.example/api4eventius/rsvp/tok-open').flush(context);
    mock.verify();
  });
});
