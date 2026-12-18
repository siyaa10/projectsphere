import { Component, input } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-status-badge',
  standalone: true,
  imports: [CommonModule],
  template: `
    <span class="badge" [ngClass]="badgeClass()">
      <span class="dot"></span>
      {{ label() }}
    </span>
  `,
  styles: [
    `
      .badge {
        display: inline-flex;
        align-items: center;
        gap: 0.35rem;
        padding: 0.22rem 0.6rem;
        border-radius: 9999px;
        font-size: 0.74rem;
        font-weight: 600;
        letter-spacing: 0.02em;
      }

      .dot {
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background-color: currentColor;
      }

      .badge-active {
        background-color: var(--success-bg);
        color: var(--success-text);
      }

      .badge-inactive {
        background-color: var(--danger-bg);
        color: var(--danger-text);
      }

      .badge-role {
        background-color: var(--brand-primary-light);
        color: var(--brand-primary);
      }
    `,
  ],
})
export class StatusBadgeComponent {
  readonly status = input.required<string>();
  readonly variant = input<'status' | 'role'>('status');

  badgeClass(): string {
    if (this.variant() === 'role') return 'badge-role';
    return this.status() === 'ACTIVE' ? 'badge-active' : 'badge-inactive';
  }

  label(): string {
    return this.status().replace(/_/g, ' ');
  }
}
