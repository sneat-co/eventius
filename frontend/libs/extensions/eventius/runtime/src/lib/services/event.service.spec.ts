import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { EVENTIUS_API_BASE_URL, IEvent } from '@sneat/extension-eventius-contract';
import { EventService } from './event.service';

const sampleEvent: IEvent = {
  id: 'evt1',
  spaceID: 'space1',
  title: "Sophie's 10th Birthday",
  start: '2026-07-01T15:00:00Z',
  location: '123 Main St',
  status: 'active',
  createdAt: '2026-06-18T00:00:00Z',
  updatedAt: '2026-06-18T00:00:00Z',
};

describe('EventService', () => {
  let service: EventService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: EVENTIUS_API_BASE_URL, useValue: '' },
      ],
    });
    service = TestBed.inject(EventService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  // Create moved to EventiusEventService (authenticated SneatApiService, /v0).

  it('GETs the list of events', () => {
    service.listEvents('space1').subscribe((events) =>
      expect(events).toEqual([sampleEvent]),
    );

    const req = httpMock.expectOne('/api4eventius/spaces/space1/events');
    expect(req.request.method).toBe('GET');
    req.flush([sampleEvent]);
  });

  it('GETs a single event', () => {
    service.getEvent('space1', 'evt1').subscribe((event) =>
      expect(event).toEqual(sampleEvent),
    );

    const req = httpMock.expectOne('/api4eventius/spaces/space1/events/evt1');
    expect(req.request.method).toBe('GET');
    req.flush(sampleEvent);
  });

  it('PUTs an update', () => {
    service
      .updateEvent('space1', 'evt1', { start: '2026-08-01T15:00:00Z' })
      .subscribe();

    const req = httpMock.expectOne('/api4eventius/spaces/space1/events/evt1');
    expect(req.request.method).toBe('PUT');
    expect(req.request.body.start).toBe('2026-08-01T15:00:00Z');
    req.flush({ ...sampleEvent, start: '2026-08-01T15:00:00Z' });
  });

  it('POSTs to cancel', () => {
    service.cancelEvent('space1', 'evt1').subscribe((event) =>
      expect(event.status).toBe('cancelled'),
    );

    const req = httpMock.expectOne(
      '/api4eventius/spaces/space1/events/evt1/cancel',
    );
    expect(req.request.method).toBe('POST');
    req.flush({ ...sampleEvent, status: 'cancelled' });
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
    const svc = TestBed.inject(EventService);
    const mock = TestBed.inject(HttpTestingController);
    svc.getEvent('space1', 'evt1').subscribe();
    mock
      .expectOne('https://api.example/api4eventius/spaces/space1/events/evt1')
      .flush(sampleEvent);
    mock.verify();
  });

  it('POSTs to duplicate and returns the new event id', () => {
    // (AC: one-action, clone-forward) one POST, gets back the new event id.
    service
      .duplicateEvent('space1', 'evt1')
      .subscribe((res) => expect(res.id).toBe('evt2'));

    const req = httpMock.expectOne(
      '/api4eventius/spaces/space1/events/evt1/duplicate',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({});
    req.flush({ id: 'evt2' });
  });
});
