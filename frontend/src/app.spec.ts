import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { App } from './app';

describe('App', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
  });

  // Creates the component and fakes the backend
  function setup() {
    const fixture = TestBed.createComponent(App);
    return { app: fixture.componentInstance, http: TestBed.inject(HttpTestingController) };
  }

  it('shows the result', () => {
    const { app, http } = setup();
    app.apply('500', '10');
    http.expectOne('/discount?price=500&percent=10').flush({ discount: 50, final: 450 });
    expect(app.message()).toBe('You save 50. Final price: 450');
  });

  it('shows the error for bad input', () => {
    const { app, http } = setup();
    app.apply('', '10');
    http.expectOne('/discount?price=&percent=10').flush(
      { error: 'price and percent must be numbers' },
      { status: 400, statusText: 'Bad Request' },
    );
    expect(app.message()).toBe('price and percent must be numbers');
  });
});
