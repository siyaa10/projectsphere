import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ToastService } from '../../core/services/toast.service';

@Component({
  selector: 'app-toast-container',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="toast-stack" aria-live="polite">
      @for (toast of toastService.toasts(); track toast.id) {
        <div class="toast" [ngClass]="'toast-' + toast.type">
          <span>{{ toast.text }}</span>
          <button
            type="button"
            class="toast-close"
            (click)="toastService.dismiss(toast.id)"
            aria-label="Dismiss"
          >
            &times;
          </button>
        </div>
      }
    </div>
  `,
  styles: [
    `
      .toast-stack {
        position: fixed;
        top: 1rem;
        right: 1rem;
        z-index: 2000;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
        max-width: 380px;
        pointer-events: none;
      }

      .toast {
        pointer-events: auto;
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 0.75rem;
        padding: 0.75rem 1rem;
        border-radius: var(--radius-sm);
        box-shadow: var(--shadow-md);
        font-size: 0.85rem;
        font-weight: 500;
        border: 1px solid transparent;
      }

      .toast-success {
        background: var(--success-bg);
        color: var(--success-text);
        border-color: var(--success-border);
      }

      .toast-error {
        background: var(--danger-bg);
        color: var(--danger-text);
        border-color: var(--danger-border);
      }

      .toast-info {
        background: var(--info-bg);
        color: var(--info-text);
        border-color: var(--info-border);
      }

      .toast-close {
        background: none;
        border: none;
        color: inherit;
        font-size: 1.15rem;
        cursor: pointer;
        line-height: 1;
      }
    `,
  ],
})
export class ToastContainerComponent {
  readonly toastService = inject(ToastService);
}
