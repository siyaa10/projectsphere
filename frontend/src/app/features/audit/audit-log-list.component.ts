import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { AuditService } from '../../core/services/audit.service';
import { AuditLogItem } from '../../core/models/audit.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-audit-log-list',
  standalone: true,
  imports: [CommonModule, FormsModule, DatePipe, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Audit &amp; Activity History</h1>
        <p>Immutable security and operational event log</p>
      </div>
    </div>

    <div class="card">
      <div class="card-body">
        <div class="toolbar">
          <input
            type="search"
            class="form-control search-input"
            placeholder="Search action or details..."
            [(ngModel)]="searchTerm"
            (keyup.enter)="onFilterChange()"
          />
          <select class="form-control filter-select" [(ngModel)]="entityFilter" (change)="onFilterChange()">
            <option value="">All Entities</option>
            <option value="ORGANIZATION">Organization</option>
            <option value="USER">User / Employee</option>
            <option value="PROJECT">Project</option>
            <option value="TASK">Task</option>
            <option value="TASK_COMMENT">Comment</option>
            <option value="ATTACHMENT">Attachment</option>
          </select>
          <button type="button" class="btn btn-secondary" (click)="onFilterChange()">Apply</button>
        </div>

        @if (errorMessage()) {
          <div class="alert alert-error">{{ errorMessage() }}</div>
        }

        @if (loading()) {
          <div class="loading-state">
            <span class="spinner"></span>
            <p>Loading audit logs...</p>
          </div>
        } @else if (logs().length === 0) {
          <div class="empty-state">
            <h3>No audit events found</h3>
            <p>Activity records will appear here as actions occur.</p>
          </div>
        } @else {
          <div class="table-responsive">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Timestamp</th>
                  <th>Actor</th>
                  <th>Action</th>
                  <th>Entity</th>
                  <th>Details</th>
                </tr>
              </thead>
              <tbody>
                @for (log of logs(); track log.id) {
                  <tr>
                    <td>{{ log.created_at | date: 'medium' }}</td>
                    <td>{{ log.actor_name || log.actor_email || log.actor_id }}</td>
                    <td><app-status-badge [status]="log.action" variant="role" /></td>
                    <td><code>{{ log.entity_type }}</code></td>
                    <td>{{ log.details || '—' }}</td>
                  </tr>
                }
              </tbody>
            </table>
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
      .pagination-bar {
        display: flex; justify-content: space-between; align-items: center;
        margin-top: 1rem; padding-top: 1rem; border-top: 1px solid var(--border-color);
        font-size: 0.85rem; color: var(--text-secondary);
      }
      .pagination-btns { display: flex; gap: 0.5rem; }
    `,
  ],
})
export class AuditLogListComponent implements OnInit {
  private readonly auditService = inject(AuditService);

  readonly logs = signal<AuditLogItem[]>([]);
  readonly loading = signal(false);
  readonly errorMessage = signal<string | null>(null);
  readonly page = signal(1);
  readonly total = signal(0);
  readonly totalPages = signal(1);

  searchTerm = '';
  entityFilter = '';

  ngOnInit(): void {
    this.loadLogs();
  }

  onFilterChange(): void {
    this.page.set(1);
    this.loadLogs();
  }

  goToPage(p: number): void {
    this.page.set(p);
    this.loadLogs();
  }

  loadLogs(): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditService.listLogs(this.searchTerm, this.entityFilter, this.page(), 20).subscribe({
      next: (res) => {
        this.logs.set(res.data.items);
        this.total.set(res.data.total);
        this.totalPages.set(res.data.total_pages);
        this.loading.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(body?.error?.message ?? 'Failed to load audit logs.');
      },
    });
  }
}
