import { Component, input, output } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-confirm-dialog',
  standalone: true,
  imports: [CommonModule],
  template: `
    @if (open()) {
      <div class="modal-backdrop" (click)="cancelled.emit()">
        <div class="modal-dialog confirm-dialog" (click)="$event.stopPropagation()">
          <div class="modal-header">
            <h3>{{ title() }}</h3>
          </div>
          <div class="modal-body">
            <p class="confirm-msg">{{ message() }}</p>
          </div>
          <div class="modal-footer">
            <button type="button" class="btn btn-secondary" (click)="cancelled.emit()">
              Cancel
            </button>
            <button
              type="button"
              class="btn"
              [class.btn-danger]="destructive()"
              [class.btn-primary]="!destructive()"
              (click)="confirmed.emit()"
            >
              {{ confirmLabel() }}
            </button>
          </div>
        </div>
      </div>
    }
  `,
  styles: [
    `
      .confirm-dialog {
        max-width: 420px;
      }
      .confirm-msg {
        color: var(--text-secondary);
        font-size: 0.92rem;
      }
    `,
  ],
})
export class ConfirmDialogComponent {
  readonly open = input.required<boolean>();
  readonly title = input<string>('Confirm Action');
  readonly message = input.required<string>();
  readonly confirmLabel = input<string>('Confirm');
  readonly destructive = input<boolean>(true);

  readonly confirmed = output<void>();
  readonly cancelled = output<void>();
}
