import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { NotificationService } from '../../core/services/notification.service';
import { ToastService } from '../../core/services/toast.service';
import { NotificationItem } from '../../core/models/notification.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';

@Component({
  selector: 'app-notification-list',
  standalone: true,
  imports: [CommonModule, FormsModule, DatePipe],
  template: `
    <div class="page-header">
      <div>
        <h1>Notifications</h1>
        <p>Stay informed on task assignments, status updates, and project changes</p>
      </div>
      <button type="button" class="btn btn-secondary" (click)="markAllRead()">
        Mark All as Read
      </button>
    </div>

    <div class="card">
      <div class="card-body">
        <div class="toolbar">
          <select class="form-control filter-select" [(ngModel)]="filterMode" (change)="onFilterChange()">
            <option value="all">All Notifications</option>
            <option value="unread">Unread Only</option>
          </select>
        </div>

        @if (errorMessage()) {
          <div class="alert alert-error">{{ errorMessage() }}</div>
        }

        @if (loading()) {
          <div class="loading-state">
            <span class="spinner"></span>
            <p>Loading notifications...</p>
          </div>
        } @else if (notifications().length === 0) {
          <div class="empty-state">
            <h3>You're all caught up</h3>
            <p>No notifications match your current filter.</p>
          </div>
        } @else {
          <div class="notif-list">
            @for (n of notifications(); track n.id) {
              <div class="notif-row" [class.unread]="!n.is_read">
                <div>
                  <div class="notif-title">
                    <strong>{{ n.title }}</strong>
                    <span class="type-pill">{{ n.type }}</span>
                  </div>
                  <p class="notif-msg">{{ n.message }}</p>
                  <span class="muted">{{ n.created_at | date: 'medium' }}</span>
                </div>
                @if (!n.is_read) {
                  <button type="button" class="btn btn-secondary btn-sm" (click)="markRead(n)">
                    Mark Read
                  </button>
                }
              </div>
            }
          </div>

          <div class="pagination-bar">
            <span>Page {{ page() }} of {{ totalPages() || 1 }} ({{ total() }} total)</span>
            <div class="pagination-btns">
              <button type="button" class="btn btn-secondary btn-sm" [disabled]="page() <= 1" (click)="goToPage(page() - 1)">Previous</button>
              <button type="button" class="btn btn-secondary btn-sm" [disabled]="page() >= totalPages()" (click)="goToPage(page() + 1)">Next</button>
            </div>
          </div>
        }
      </div>
    </div>
  `,
  styles: [
    `
      .notif-list { display: flex; flex-direction: column; gap: 0.75rem; }
      .notif-row {
        display: flex; justify-content: space-between; align-items: center; gap: 1rem;
        padding: 1rem; border: 1px solid var(--border-color); border-radius: var(--radius-sm);
        &.unread { background: var(--brand-primary-light); border-color: #c7d2fe; }
      }
      .notif-title { display: flex; align-items: center; gap: 0.5rem; margin-bottom: 0.25rem; }
      .type-pill { font-size: 0.7rem; padding: 0.1rem 0.45rem; border-radius: 9999px; background: var(--bg-subtle); color: var(--text-secondary); }
      .notif-msg { color: var(--text-secondary); margin-bottom: 0.25rem; }
      .muted { font-size: 0.78rem; color: var(--text-muted); }
      .pagination-bar {
        display: flex; justify-content: space-between; align-items: center;
        margin-top: 1rem; padding-top: 1rem; border-top: 1px solid var(--border-color);
        font-size: 0.85rem; color: var(--text-secondary);
      }
      .pagination-btns { display: flex; gap: 0.5rem; }
    `,
  ],
})
export class NotificationListComponent implements OnInit {
  private readonly notifService = inject(NotificationService);
  private readonly toastService = inject(ToastService);

  readonly notifications = signal<NotificationItem[]>([]);
  readonly loading = signal(false);
  readonly errorMessage = signal<string | null>(null);
  readonly page = signal(1);
  readonly total = signal(0);
  readonly totalPages = signal(1);

  filterMode: 'all' | 'unread' = 'all';

  ngOnInit(): void {
    this.loadNotifications();
  }

  onFilterChange(): void {
    this.page.set(1);
    this.loadNotifications();
  }

  goToPage(p: number): void {
    this.page.set(p);
    this.loadNotifications();
  }

  loadNotifications(): void {
    this.loading.set(true);
    const unreadOnly = this.filterMode === 'unread' ? true : undefined;
    this.notifService.listNotifications(unreadOnly, this.page(), 15).subscribe({
      next: (res) => {
        this.notifications.set(res.data.items);
        this.total.set(res.data.total);
        this.totalPages.set(res.data.total_pages);
        this.loading.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(body?.error?.message ?? 'Failed to load notifications.');
      },
    });
  }

  markRead(n: NotificationItem): void {
    this.notifService.markAsRead(n.id).subscribe({
      next: () => this.loadNotifications(),
      error: () => this.toastService.error('Failed to mark notification as read.'),
    });
  }

  markAllRead(): void {
    this.notifService.markAllAsRead().subscribe({
      next: () => {
        this.toastService.success('All notifications marked as read.');
        this.loadNotifications();
      },
      error: () => this.toastService.error('Failed to mark notifications as read.'),
    });
  }
}
