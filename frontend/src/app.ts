import { HttpClient } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';

@Component({
  selector: 'app-root',
  template: `
    <h1>Discount calculator</h1>
    <input #a type="number" aria-label="Price" placeholder="Price">
    <input #b type="number" aria-label="Discount percent" placeholder="Discount %">
    <button (click)="apply(a.value, b.value)">Apply</button>
    <p>{{ message() }}</p>
  `,
})
export class App {
  private http = inject(HttpClient);
  message = signal('');

  apply(price: string, percent: string) {
    this.http
      .get<{ discount: number; final: number }>('/discount', { params: { price, percent } })
      .subscribe({
        next: (r) => this.message.set(`You save ${r.discount}. Final price: ${r.final}`),
        error: (e) => this.message.set(e.error?.error ?? 'Something went wrong'),
      });
  }
}
