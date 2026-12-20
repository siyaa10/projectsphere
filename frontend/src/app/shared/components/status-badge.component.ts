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
        padding: 0.22rem 0.62rem;
        border-radius: 9999px;
        font-size: 0.72rem;
        font-weight: 600;
        letter-spacing: 0.02em;
        white-space: nowrap;
        border: 1px solid transparent;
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
        border-color: var(--success-border);
      }

      .badge-inactive {
        background-color: var(--danger-bg);
        color: var(--danger-text);
        border-color: var(--danger-border);
      }

      .badge-warning {
        background-color: var(--warning-bg);
        color: var(--warning-text);
        border-color: var(--warning-border);
      }

      .badge-info {
        background-color: var(--info-bg);
        color: var(--info-text);
        border-color: var(--info-border);
      }

      .badge-neutral {
        background-color: var(--bg-subtle);
        color: var(--text-secondary);
        border-color: var(--border-color);
      }

      .badge-role {
        background-color: var(--brand-primary-light);
        color: var(--brand-primary);
        border-color: var(--brand-primary-border);
      }
    `,
  ],
})
export class StatusBadgeComponent {
  readonly status = input.required<string>();
  readonly variant = input<'status' | 'role'>('status');

  badgeClass(): string {
    const val = this.status().toUpperCase();
    if (val === 'ACTIVE' || val === 'COMPLETED') return 'badge-active';
    if (val === 'INACTIVE' || val === 'CRITICAL') return 'badge-inactive';
    if (val === 'HIGH' || val === 'ON_HOLD' || val === 'IN_REVIEW') return 'badge-warning';
    if (val === 'IN_PROGRESS' || val === 'MEDIUM') return 'badge-info';
    if (val === 'TODO' || val === 'PLANNING' || val === 'LOW' || val === 'ARCHIVED') {
      return 'badge-neutral';
    }
    return this.variant() === 'role' ? 'badge-role' : 'badge-neutral';
  }

  label(): string {
    return this.status().replace(/_/g, ' ');
  }
}
