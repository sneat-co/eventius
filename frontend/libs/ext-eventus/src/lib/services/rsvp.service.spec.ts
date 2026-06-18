import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { IRsvp, IRsvpContext, ISubmitRsvpRequest } from '../models/rsvp';
import { EVENTUS_API_BASE_URL } from './event.service';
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
        { provide: EVENTUS_API_BASE_URL, useValue: '' },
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

    const req = httpMock.expectOne('/api4eventus/rsvp/tok-open');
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

    const req = httpMock.expectOne('/api4eventus/rsvp/tok-open');
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual(body);
    req.flush(rsvp);
  });

  it('prefixes the configured base URL', () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: EVENTUS_API_BASE_URL, useValue: 'https://api.example' },
      ],
    });
    const svc = TestBed.inject(RsvpService);
    const mock = TestBed.inject(HttpTestingController);
    svc.resolveToken('tok-open').subscribe();
    mock.expectOne('https://api.example/api4eventus/rsvp/tok-open').flush(context);
    mock.verify();
  });
});
