import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { IRsvpLink } from '../models/rsvp-link';
import { EVENTUS_API_BASE_URL } from './event.service';
import { LinkService } from './link.service';

const inviteeLink: IRsvpLink = {
  token: 'tok-inv',
  url: 'https://eventus.sneat.app/r/tok-inv',
  kind: 'invitee',
};

const openLink: IRsvpLink = {
  token: 'tok-open',
  url: 'https://eventus.sneat.app/r/tok-open',
  kind: 'open',
};

describe('LinkService', () => {
  let service: LinkService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: EVENTUS_API_BASE_URL, useValue: '' },
      ],
    });
    service = TestBed.inject(LinkService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('POSTs to issue an invitee link', () => {
    service
      .issueInviteeLink('space1', 'evt1', 'inv1')
      .subscribe((link) => expect(link).toEqual(inviteeLink));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/invitations/inv1/link',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({});
    req.flush(inviteeLink);
  });

  it('POSTs to issue the open event link', () => {
    service
      .issueOpenLink('space1', 'evt1')
      .subscribe((link) => expect(link).toEqual(openLink));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/open-link',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({});
    req.flush(openLink);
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
    const svc = TestBed.inject(LinkService);
    const mock = TestBed.inject(HttpTestingController);
    svc.issueOpenLink('space1', 'evt1').subscribe();
    mock
      .expectOne('https://api.example/api4eventus/spaces/space1/events/evt1/open-link')
      .flush(openLink);
    mock.verify();
  });
});
