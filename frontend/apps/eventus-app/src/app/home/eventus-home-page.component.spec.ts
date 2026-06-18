import { TestBed } from '@angular/core/testing';
import { EventusHomePageComponent } from './eventus-home-page.component';

describe('EventusHomePageComponent', () => {
  beforeEach(() =>
    TestBed.configureTestingModule({
      imports: [EventusHomePageComponent],
    }),
  );

  it('creates the home page', () => {
    const fixture = TestBed.createComponent(EventusHomePageComponent);
    expect(fixture.componentInstance).toBeTruthy();
  });

  it('renders the Eventus title', () => {
    const fixture = TestBed.createComponent(EventusHomePageComponent);
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    expect(host.textContent).toContain('Eventus');
  });
});
