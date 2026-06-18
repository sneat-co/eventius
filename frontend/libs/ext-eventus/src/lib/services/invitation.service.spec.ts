import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { IInvitation } from '../models/invitation';
import { EVENTUS_API_BASE_URL } from './event.service';
import { InvitationService } from './invitation.service';

const sampleInvitation: IInvitation = {
  id: 'inv1',
  inviteeType: 'family',
  familySpaceID: 'fam1',
  createdAt: '2026-06-18T00:00:00Z',
};

describe('InvitationService', () => {
  let service: InvitationService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: EVENTUS_API_BASE_URL, useValue: '' },
      ],
    });
    service = TestBed.inject(InvitationService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('POSTs a family invitee by id only', () => {
    service
      .addInvitee('space1', 'evt1', {
        inviteeType: 'family',
        familySpaceID: 'fam1',
      })
      .subscribe((inv) => expect(inv).toEqual(sampleInvitation));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/invitations',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({
      inviteeType: 'family',
      familySpaceID: 'fam1',
    });
    req.flush(sampleInvitation);
  });

  it('POSTs a person invitee by contact id', () => {
    service
      .addInvitee('space1', 'evt1', {
        inviteeType: 'person',
        contactID: 'person1',
      })
      .subscribe();

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/invitations',
    );
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({
      inviteeType: 'person',
      contactID: 'person1',
    });
    req.flush({ ...sampleInvitation, inviteeType: 'person', contactID: 'person1' });
  });

  it('GETs the event invitations', () => {
    service
      .listInvitations('space1', 'evt1')
      .subscribe((list) => expect(list).toEqual([sampleInvitation]));

    const req = httpMock.expectOne(
      '/api4eventus/spaces/space1/events/evt1/invitations',
    );
    expect(req.request.method).toBe('GET');
    req.flush([sampleInvitation]);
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
    const svc = TestBed.inject(InvitationService);
    const mock = TestBed.inject(HttpTestingController);
    svc.listInvitations('space1', 'evt1').subscribe();
    mock
      .expectOne(
        'https://api.example/api4eventus/spaces/space1/events/evt1/invitations',
      )
      .flush([]);
    mock.verify();
  });
});
