import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { IEvent } from '../models/event';
import { EVENTUS_API_BASE_URL, EventService } from './event.service';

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
        { provide: EVENTUS_API_BASE_URL, useValue: '' },
      ],
    });
    service = TestBed.inject(EventService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('POSTs to create an event', () => {
    service.createEvent('space1', {
      title: "Sophie's 10th Birthday",
      start: '2026-07-01T15:00:00Z',
      location: '123 Main St',
    }).subscribe((event) => expect(event).toEqual(sampleEvent));

    const req = httpMock.expectOne('/api4eventus/spaces/space1/events');
    expect(req.request.method).toBe('POST');
    expect(req.request.body.title).toBe("Sophie's 10th Birthday");
    req.flush(sampleEvent);
  });

  it('GETs the list of events', () => {
    service.listEvents('space1').subscribe((events) =>
      expect(events).toEqual([sampleEvent]),
    );

    const req = httpMock.expectOne('/api4eventus/spaces/space1/events');
    expect(req.request.method).toBe('GET');
    req.flush([sampleEvent]);
  });

  it('GETs a single event', () => {
    service.getEvent('space1', 'evt1').subscribe((event) =>
      expect(event).toEqual(sampleEvent),
    );

    const req = httpMock.expectOne('/api4eventus/spaces/space1/events/evt1');
    expect(req.request.method).toBe('GET');
    req.flush(sampleEvent);
  });

  it('PUTs an update', () => {
    service
      .updateEvent('space1', 'evt1', { start: '2026-08-01T15:00:00Z' })
      .subscribe();

    const req = httpMock.expectOne('/api4eventus/spaces/space1/events/evt1');
    expect(req.request.method).toBe('PUT');
    expect(req.request.body.start).toBe('2026-08-01T15:00:00Z');
    req.flush({ ...sampleEvent, start: '2026-08-01T15:00:00Z' });
  });

  it('POSTs to cancel', () => {
    service.cancelEvent('space1', 'evt1').subscribe((event) =>
      expect(event.status).toBe('cancelled'),
    );

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/cancel',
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
        { provide: EVENTUS_API_BASE_URL, useValue: 'https://api.example' },
      ],
    });
    const svc = TestBed.inject(EventService);
    const mock = TestBed.inject(HttpTestingController);
    svc.getEvent('space1', 'evt1').subscribe();
    mock
      .expectOne('https://api.example/api4eventus/spaces/space1/events/evt1')
      .flush(sampleEvent);
    mock.verify();
  });
});
