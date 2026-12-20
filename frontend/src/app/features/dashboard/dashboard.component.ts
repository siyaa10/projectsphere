import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { DashboardService } from '../../core/services/dashboard.service';
import { DashboardResponse } from '../../core/models/dashboard.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule, RouterLink, DatePipe, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Dashboard</h1>
        <p>Real-time operational overview computed from live database records</p>
      </div>
    </div>

    @if (loading()) {
      <div class="card card-body loading-state">
        <span class="spinner"></span>
        <p>Loading dashboard metrics...</p>
      </div>
    } @else if (errorMessage()) {
      <div class="alert alert-error">{{ errorMessage() }}</div>
    } @else if (data(); as d) {
      <!-- SUPER ADMIN DASHBOARD -->
      @if (d.super_admin; as sa) {
        <div class="kpi-grid">
          <div class="kpi-card card">
            <span class="kpi-label">Total Organizations</span>
            <strong class="kpi-value">{{ sa.total_organizations }}</strong>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Active Organizations</span>
            <strong class="kpi-value success">{{ sa.active_organizations }}</strong>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Inactive Organizations</span>
            <strong class="kpi-value danger">{{ sa.inactive_organizations }}</strong>
          </div>
        </div>

        <div class="dash-grid">
          <div class="card">
            <div class="card-header">
              <h3>Recent Organizations</h3>
              <a routerLink="/organizations" class="btn btn-secondary btn-sm">Manage All</a>
            </div>
            <div class="card-body">
              @if (sa.recent_organizations.length === 0) {
                <p class="empty-inline">No organizations registered yet.</p>
              } @else {
                <div class="list-stack">
                  @for (org of sa.recent_organizations; track org.id) {
                    <div class="list-row">
                      <div>
                        <strong>{{ org.name }}</strong>
                        <div class="muted">{{ org.contact_email }}</div>
                      </div>
                      <app-status-badge [status]="org.status" />
                    </div>
                  }
                </div>
              }
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Platform Activity</h3>
              <a routerLink="/audit-logs" class="btn btn-secondary btn-sm">Audit Logs</a>
            </div>
            <div class="card-body">
              @if (sa.recent_platform_activity.length === 0) {
                <p class="empty-inline">No platform activity recorded yet.</p>
              } @else {
                <div class="list-stack">
                  @for (act of sa.recent_platform_activity; track act.id) {
                    <div class="list-row">
                      <div>
                        <strong>{{ act.action }}</strong>
                        <div class="muted">{{ act.details || act.entity_type }}</div>
                      </div>
                      <span class="muted">{{ act.created_at | date: 'short' }}</span>
                    </div>
                  }
                </div>
              }
            </div>
          </div>
        </div>
      }

      <!-- ORGANIZATION ADMIN DASHBOARD -->
      @if (d.org_admin; as oa) {
        <div class="kpi-grid">
          <div class="kpi-card card">
            <span class="kpi-label">Employees</span>
            <strong class="kpi-value">{{ oa.total_employees }}</strong>
            <span class="kpi-sub">{{ oa.active_employees }} active / {{ oa.inactive_employees }} inactive</span>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Total Projects</span>
            <strong class="kpi-value">{{ oa.total_projects }}</strong>
            <span class="kpi-sub">{{ oa.project_status_summary['ACTIVE'] || 0 }} active</span>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Total Tasks</span>
            <strong class="kpi-value">{{ oa.total_tasks }}</strong>
            <span class="kpi-sub">{{ oa.completed_tasks }} completed / {{ oa.pending_tasks }} pending</span>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Overdue Tasks</span>
            <strong class="kpi-value danger">{{ oa.overdue_tasks }}</strong>
            <span class="kpi-sub">Requires attention</span>
          </div>
        </div>

        <div class="dash-grid">
          <div class="card">
            <div class="card-header">
              <h3>Project Status Breakdown</h3>
              <a routerLink="/projects" class="btn btn-secondary btn-sm">View Projects</a>
            </div>
            <div class="card-body">
              <div class="list-stack">
                @for (entry of objectEntries(oa.project_status_summary); track entry[0]) {
                  <div class="list-row">
                    <span>{{ entry[0].replace('_', ' ') }}</span>
                    <strong>{{ entry[1] }}</strong>
                  </div>
                }
              </div>
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Recent Organization Activity</h3>
              <a routerLink="/audit-logs" class="btn btn-secondary btn-sm">View History</a>
            </div>
            <div class="card-body">
              @if (oa.recent_activity.length === 0) {
                <p class="empty-inline">No organization activity recorded yet.</p>
              } @else {
                <div class="list-stack">
                  @for (act of oa.recent_activity; track act.id) {
                    <div class="list-row">
                      <div>
                        <strong>{{ act.action }}</strong>
                        <div class="muted">{{ act.actor_name || 'System' }} &mdash; {{ act.details }}</div>
                      </div>
                      <span class="muted">{{ act.created_at | date: 'short' }}</span>
                    </div>
                  }
                </div>
              }
            </div>
          </div>
        </div>
      }

      <!-- PROJECT MANAGER DASHBOARD -->
      @if (d.project_manager; as pm) {
        <div class="kpi-grid">
          <div class="kpi-card card">
            <span class="kpi-label">Managed Projects</span>
            <strong class="kpi-value">{{ pm.managed_projects_count }}</strong>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Total Tasks</span>
            <strong class="kpi-value">{{ pm.total_tasks }}</strong>
            <span class="kpi-sub">{{ pm.assigned_tasks }} assigned</span>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Completed / Pending</span>
            <strong class="kpi-value success">{{ pm.completed_tasks }}</strong>
            <span class="kpi-sub">{{ pm.pending_tasks }} pending</span>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Overdue Tasks</span>
            <strong class="kpi-value danger">{{ pm.overdue_tasks }}</strong>
          </div>
        </div>

        <div class="dash-grid">
          <div class="card">
            <div class="card-header">
              <h3>Project Progress</h3>
              <a routerLink="/projects" class="btn btn-secondary btn-sm">All Projects</a>
            </div>
            <div class="card-body">
              @if (pm.managed_projects.length === 0) {
                <p class="empty-inline">No projects assigned yet.</p>
              } @else {
                <div class="list-stack">
                  @for (p of pm.managed_projects; track p.id) {
                    <div class="progress-item">
                      <div class="progress-top">
                        <a [routerLink]="['/projects', p.id]"><strong>{{ p.name }}</strong></a>
                        <span class="muted">{{ p.completed_tasks }}/{{ p.total_tasks }} tasks ({{ p.progress_percent }}%)</span>
                      </div>
                      <div class="progress-bar">
                        <div class="progress-fill" [style.width.%]="p.progress_percent"></div>
                      </div>
                    </div>
                  }
                </div>
              }
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Recent Project Activity</h3>
              <a routerLink="/tasks" class="btn btn-secondary btn-sm">View Tasks</a>
            </div>
            <div class="card-body">
              @if (pm.recent_activity.length === 0) {
                <p class="empty-inline">No recent project activity.</p>
              } @else {
                <div class="list-stack">
                  @for (act of pm.recent_activity; track act.id) {
                    <div class="list-row">
                      <div>
                        <strong>{{ act.action }}</strong>
                        <div class="muted">{{ act.actor_name || 'Member' }} &mdash; {{ act.details }}</div>
                      </div>
                      <span class="muted">{{ act.created_at | date: 'short' }}</span>
                    </div>
                  }
                </div>
              }
            </div>
          </div>
        </div>
      }

      <!-- TEAM MEMBER DASHBOARD -->
      @if (d.team_member; as tm) {
        <div class="kpi-grid">
          <div class="kpi-card card">
            <span class="kpi-label">My Tasks</span>
            <strong class="kpi-value">{{ tm.my_tasks_total }}</strong>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">In Progress</span>
            <strong class="kpi-value">{{ tm.in_progress_tasks }}</strong>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Due Soon (48h)</span>
            <strong class="kpi-value">{{ tm.due_soon_tasks }}</strong>
          </div>
          <div class="kpi-card card">
            <span class="kpi-label">Overdue</span>
            <strong class="kpi-value danger">{{ tm.overdue_tasks }}</strong>
          </div>
        </div>

        <div class="dash-grid">
          <div class="card">
            <div class="card-header">
              <h3>My Assigned Tasks</h3>
              <a routerLink="/my-tasks" class="btn btn-secondary btn-sm">Open My Tasks</a>
            </div>
            <div class="card-body">
              @if (tm.my_tasks.length === 0) {
                <p class="empty-inline">No tasks assigned to you yet.</p>
              } @else {
                <div class="list-stack">
                  @for (t of tm.my_tasks; track t.id) {
                    <div class="list-row">
                      <div>
                        <a [routerLink]="['/tasks', t.id]"><strong>{{ t.title }}</strong></a>
                        <div class="muted">{{ t.project_name }} &middot; Due {{ t.due_date ? (t.due_date | date: 'mediumDate') : 'No due date' }}</div>
                      </div>
                      <app-status-badge [status]="t.status" variant="role" />
                    </div>
                  }
                </div>
              }
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Recent Notifications</h3>
              <a routerLink="/notifications" class="btn btn-secondary btn-sm">All Notifications</a>
            </div>
            <div class="card-body">
              @if (tm.recent_notifications.length === 0) {
                <p class="empty-inline">No notifications yet.</p>
              } @else {
                <div class="list-stack">
                  @for (n of tm.recent_notifications; track n.id) {
                    <div class="list-row">
                      <div>
                        <strong>{{ n.title }}</strong>
                        <div class="muted">{{ n.message }}</div>
                      </div>
                      <span class="muted">{{ n.created_at | date: 'short' }}</span>
                    </div>
                  }
                </div>
              }
            </div>
          </div>
        </div>
      }
    }
  `,
  styles: [
    `
      .kpi-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
        gap: 1rem;
        margin-bottom: 1.5rem;
      }

      .kpi-card {
        padding: 1.25rem 1.35rem;
        display: flex;
        flex-direction: column;
        gap: 0.35rem;
        border-top: 3px solid var(--brand-primary);
      }

      .kpi-label {
        font-size: 0.74rem;
        font-weight: 600;
        text-transform: uppercase;
        letter-spacing: 0.05em;
        color: var(--text-muted);
      }

      .kpi-value {
        font-size: 1.85rem;
        font-weight: 700;
        font-variant-numeric: tabular-nums;
        color: var(--text-primary);
        &.success {
          color: var(--success-text);
        }
        &.danger {
          color: var(--danger-text);
        }
      }

      .kpi-sub {
        font-size: 0.8rem;
        color: var(--text-secondary);
      }

      .dash-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(360px, 1fr));
        gap: 1.25rem;
      }

      .list-stack {
        display: flex;
        flex-direction: column;
        gap: 0.85rem;
      }

      .list-row {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 1rem;
        padding-bottom: 0.7rem;
        border-bottom: 1px solid var(--border-color);
        &:last-child {
          border-bottom: none;
          padding-bottom: 0;
        }
      }

      .muted {
        font-size: 0.8rem;
        color: var(--text-muted);
      }

      .empty-inline {
        color: var(--text-muted);
        text-align: center;
        padding: 1rem 0;
      }

      .progress-item {
        display: flex;
        flex-direction: column;
        gap: 0.4rem;
      }

      .progress-top {
        display: flex;
        justify-content: space-between;
        gap: 0.5rem;
      }

      .progress-bar {
        height: 8px;
        background: var(--bg-subtle);
        border-radius: 9999px;
        overflow: hidden;
      }

      .progress-fill {
        height: 100%;
        background: var(--brand-primary);
        border-radius: 9999px;
      }
    `,
  ],
})
export class DashboardComponent implements OnInit {
  private readonly dashboardService = inject(DashboardService);

  readonly data = signal<DashboardResponse | null>(null);
  readonly loading = signal(false);
  readonly errorMessage = signal<string | null>(null);

  ngOnInit(): void {
    this.loading.set(true);
    this.dashboardService.getDashboard().subscribe({
      next: (res) => {
        this.data.set(res.data);
        this.loading.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(body?.error?.message ?? 'Failed to load dashboard.');
      },
    });
  }

  objectEntries(rec: Record<string, number>): [string, number][] {
    return Object.entries(rec);
  }
}
