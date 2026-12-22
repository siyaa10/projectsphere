import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { DashboardService } from '../../core/services/dashboard.service';
import { DashboardResponse } from '../../core/models/dashboard.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { ChartSegment, DonutChartComponent } from '../../shared/components/donut-chart.component';
import { BarChartComponent } from '../../shared/components/bar-chart.component';
import { TrendChartComponent } from '../../shared/components/trend-chart.component';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [
    CommonModule,
    RouterLink,
    DatePipe,
    StatusBadgeComponent,
    DonutChartComponent,
    BarChartComponent,
    TrendChartComponent,
  ],
  template: `
    <div class="page-header">
      <div>
        <h1>Dashboard</h1>
        <p>Real-time operational analytics computed from live database records</p>
      </div>
    </div>

    @if (loading()) {
      <div class="kpi-grid">
        @for (s of [1, 2, 3, 4]; track s) {
          <div class="kpi-card card skeleton-card">
            <div class="skeleton-line short"></div>
            <div class="skeleton-line tall"></div>
          </div>
        }
      </div>
      <div class="card card-body loading-state">
        <span class="spinner"></span>
        <p>Loading dashboard analytics...</p>
      </div>
    } @else if (errorMessage()) {
      <div class="alert alert-error">{{ errorMessage() }}</div>
    } @else if (data(); as d) {
      <!-- SUPER ADMIN DASHBOARD -->
      @if (d.super_admin; as sa) {
        <div class="kpi-grid">
          <div class="kpi-card card">
            <div class="kpi-top">
              <span class="kpi-label">Total Organizations</span>
              <span class="kpi-icon brand" aria-hidden="true">&#9635;</span>
            </div>
            <strong class="kpi-value">{{ sa.total_organizations }}</strong>
            <span class="kpi-sub">Registered platform tenants</span>
          </div>
          <div class="kpi-card card accent-success">
            <div class="kpi-top">
              <span class="kpi-label">Active Organizations</span>
              <span class="kpi-icon success" aria-hidden="true">&#10003;</span>
            </div>
            <strong class="kpi-value success">{{ sa.active_organizations }}</strong>
            <span class="kpi-sub">Enabled workspaces</span>
          </div>
          <div class="kpi-card card accent-danger">
            <div class="kpi-top">
              <span class="kpi-label">Inactive Organizations</span>
              <span class="kpi-icon danger" aria-hidden="true">&#9888;</span>
            </div>
            <strong class="kpi-value danger">{{ sa.inactive_organizations }}</strong>
            <span class="kpi-sub">Suspended or deactivated</span>
          </div>
        </div>

        <div class="dash-grid charts-row">
          <div class="card">
            <div class="card-header">
              <h3>Organization Status Distribution</h3>
              <a routerLink="/organizations" class="btn btn-secondary btn-sm">Manage Orgs</a>
            </div>
            <div class="card-body">
              <app-donut-chart
                [segments]="superOrgStatusSegments()"
                centerLabel="Orgs"
                emptyMessage="No organizations registered yet."
                ariaLabel="Organization status distribution"
              />
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Organization Registration Trend</h3>
            </div>
            <div class="card-body">
              <app-trend-chart
                [points]="sa.registration_trend || []"
                emptyMessage="No organization registration history yet."
              />
            </div>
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
            <div class="kpi-top">
              <span class="kpi-label">Total Employees</span>
              <span class="kpi-icon brand" aria-hidden="true">&#9786;</span>
            </div>
            <strong class="kpi-value">{{ oa.total_employees }}</strong>
            <span class="kpi-sub">{{ oa.active_employees }} active / {{ oa.inactive_employees }} inactive</span>
          </div>
          <div class="kpi-card card">
            <div class="kpi-top">
              <span class="kpi-label">Total Projects</span>
              <span class="kpi-icon info" aria-hidden="true">&#9733;</span>
            </div>
            <strong class="kpi-value">{{ oa.total_projects }}</strong>
            <span class="kpi-sub">{{ oa.active_projects }} active projects</span>
          </div>
          <div class="kpi-card card accent-success">
            <div class="kpi-top">
              <span class="kpi-label">Tasks &amp; Completion</span>
              <span class="kpi-icon success" aria-hidden="true">&#10003;</span>
            </div>
            <strong class="kpi-value success">{{ oa.completed_tasks }} / {{ oa.total_tasks }}</strong>
            <span class="kpi-sub">{{ oa.pending_tasks }} pending</span>
          </div>
          <div class="kpi-card card accent-danger">
            <div class="kpi-top">
              <span class="kpi-label">Overdue Tasks</span>
              <span class="kpi-icon danger" aria-hidden="true">&#9888;</span>
            </div>
            <strong class="kpi-value danger">{{ oa.overdue_tasks }}</strong>
            <span class="kpi-sub">Requires attention</span>
          </div>
        </div>

        <div class="dash-grid charts-row">
          <div class="card">
            <div class="card-header">
              <h3>Task Status Distribution</h3>
              <a routerLink="/tasks" class="btn btn-secondary btn-sm">All Tasks</a>
            </div>
            <div class="card-body">
              <app-donut-chart
                [segments]="orgTaskStatusSegments()"
                centerLabel="Tasks"
                emptyMessage="No tasks created in this organization yet."
              />
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Project Status Distribution</h3>
              <a routerLink="/projects" class="btn btn-secondary btn-sm">View Projects</a>
            </div>
            <div class="card-body">
              <app-bar-chart
                [items]="orgProjectStatusSegments()"
                emptyMessage="No projects created in this organization yet."
              />
            </div>
          </div>
        </div>

        <div class="dash-grid">
          <div class="card">
            <div class="card-header">
              <h3>Project Completion Progress</h3>
              <a routerLink="/projects" class="btn btn-secondary btn-sm">All Projects</a>
            </div>
            <div class="card-body">
              @if (!oa.project_progress || oa.project_progress.length === 0) {
                <p class="empty-inline">No projects available yet.</p>
              } @else {
                <div class="list-stack">
                  @for (p of oa.project_progress; track p.id) {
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
            <div class="kpi-top">
              <span class="kpi-label">Managed Projects</span>
              <span class="kpi-icon brand" aria-hidden="true">&#9733;</span>
            </div>
            <strong class="kpi-value">{{ pm.managed_projects_count }}</strong>
            <span class="kpi-sub">{{ pm.active_projects_count }} active</span>
          </div>
          <div class="kpi-card card">
            <div class="kpi-top">
              <span class="kpi-label">Total / Assigned Tasks</span>
              <span class="kpi-icon info" aria-hidden="true">&#9776;</span>
            </div>
            <strong class="kpi-value">{{ pm.total_tasks }}</strong>
            <span class="kpi-sub">{{ pm.assigned_tasks }} assigned</span>
          </div>
          <div class="kpi-card card accent-success">
            <div class="kpi-top">
              <span class="kpi-label">Completed / Pending</span>
              <span class="kpi-icon success" aria-hidden="true">&#10003;</span>
            </div>
            <strong class="kpi-value success">{{ pm.completed_tasks }}</strong>
            <span class="kpi-sub">{{ pm.pending_tasks }} pending</span>
          </div>
          <div class="kpi-card card accent-danger">
            <div class="kpi-top">
              <span class="kpi-label">Overdue Tasks</span>
              <span class="kpi-icon danger" aria-hidden="true">&#9888;</span>
            </div>
            <strong class="kpi-value danger">{{ pm.overdue_tasks }}</strong>
            <span class="kpi-sub">Past due date</span>
          </div>
        </div>

        <div class="dash-grid charts-row">
          <div class="card">
            <div class="card-header">
              <h3>Task Status Distribution</h3>
              <a routerLink="/tasks" class="btn btn-secondary btn-sm">All Tasks</a>
            </div>
            <div class="card-body">
              <app-donut-chart
                [segments]="pmTaskStatusSegments()"
                centerLabel="Tasks"
                emptyMessage="No tasks in your managed projects yet."
              />
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Task Priority Breakdown</h3>
            </div>
            <div class="card-body">
              <app-bar-chart
                [items]="pmTaskPrioritySegments()"
                emptyMessage="No task priority data available yet."
              />
            </div>
          </div>
        </div>

        <div class="dash-grid charts-row">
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
              <h3>Upcoming Deadlines (Next 7 Days)</h3>
              <a routerLink="/tasks" class="btn btn-secondary btn-sm">View Tasks</a>
            </div>
            <div class="card-body">
              @if (!pm.upcoming_tasks || pm.upcoming_tasks.length === 0) {
                <p class="empty-inline">No upcoming deadlines in the next 7 days.</p>
              } @else {
                <div class="list-stack">
                  @for (t of pm.upcoming_tasks; track t.id) {
                    <div class="list-row">
                      <div>
                        <a [routerLink]="['/tasks', t.id]"><strong>{{ t.title }}</strong></a>
                        <div class="muted">
                          {{ t.project_name }} &middot; {{ t.assignee_name || 'Unassigned' }}
                        </div>
                      </div>
                      <div class="deadline-meta">
                        <app-status-badge [status]="t.priority" variant="role" />
                        <span class="muted" [class.overdue-text]="t.is_overdue">
                          {{ t.due_date | date: 'mediumDate' }}
                        </span>
                      </div>
                    </div>
                  }
                </div>
              }
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header">
            <h3>Recent Project Activity</h3>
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
      }

      <!-- TEAM MEMBER DASHBOARD -->
      @if (d.team_member; as tm) {
        <div class="kpi-grid">
          <div class="kpi-card card">
            <div class="kpi-top">
              <span class="kpi-label">My Total Tasks</span>
              <span class="kpi-icon brand" aria-hidden="true">&#9776;</span>
            </div>
            <strong class="kpi-value">{{ tm.my_tasks_total }}</strong>
            <span class="kpi-sub">{{ tm.completion_percent }}% personal completion</span>
          </div>
          <div class="kpi-card card">
            <div class="kpi-top">
              <span class="kpi-label">In Progress</span>
              <span class="kpi-icon info" aria-hidden="true">&#9654;</span>
            </div>
            <strong class="kpi-value">{{ tm.in_progress_tasks }}</strong>
            <span class="kpi-sub">{{ tm.pending_tasks }} pending total</span>
          </div>
          <div class="kpi-card card accent-success">
            <div class="kpi-top">
              <span class="kpi-label">Completed Tasks</span>
              <span class="kpi-icon success" aria-hidden="true">&#10003;</span>
            </div>
            <strong class="kpi-value success">{{ tm.completed_tasks }}</strong>
            <span class="kpi-sub">Finished tasks</span>
          </div>
          <div class="kpi-card card">
            <div class="kpi-top">
              <span class="kpi-label">Due Soon (48h)</span>
              <span class="kpi-icon info" aria-hidden="true">&#9201;</span>
            </div>
            <strong class="kpi-value">{{ tm.due_soon_tasks }}</strong>
            <span class="kpi-sub">Due within next 48 hours</span>
          </div>
          <div class="kpi-card card accent-danger">
            <div class="kpi-top">
              <span class="kpi-label">Overdue Tasks</span>
              <span class="kpi-icon danger" aria-hidden="true">&#9888;</span>
            </div>
            <strong class="kpi-value danger">{{ tm.overdue_tasks }}</strong>
            <span class="kpi-sub">Past due date</span>
          </div>
        </div>

        <div class="card completion-banner">
          <div class="card-body">
            <div class="progress-top">
              <strong>Personal Task Completion Progress</strong>
              <span class="muted">{{ tm.completed_tasks }} of {{ tm.my_tasks_total }} tasks completed ({{ tm.completion_percent }}%)</span>
            </div>
            <div class="progress-bar">
              <div class="progress-fill" [style.width.%]="tm.completion_percent"></div>
            </div>
          </div>
        </div>

        <div class="dash-grid charts-row">
          <div class="card">
            <div class="card-header">
              <h3>My Task Status Distribution</h3>
              <a routerLink="/my-tasks" class="btn btn-secondary btn-sm">My Tasks</a>
            </div>
            <div class="card-body">
              <app-donut-chart
                [segments]="tmTaskStatusSegments()"
                centerLabel="Tasks"
                emptyMessage="No tasks assigned to you yet."
              />
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>My Task Priority Breakdown</h3>
            </div>
            <div class="card-body">
              <app-bar-chart
                [items]="tmTaskPrioritySegments()"
                emptyMessage="No assigned tasks to categorize."
              />
            </div>
          </div>
        </div>

        <div class="dash-grid">
          <div class="card">
            <div class="card-header">
              <h3>My Assigned Tasks &amp; Deadlines</h3>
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
                        <div class="muted" [class.overdue-text]="t.is_overdue">
                          {{ t.project_name }} &middot; Due {{ t.due_date ? (t.due_date | date: 'mediumDate') : 'No due date' }}
                        </div>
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
        grid-template-columns: repeat(auto-fit, minmax(215px, 1fr));
        gap: 1rem;
        margin-bottom: 1.5rem;
      }

      .kpi-card {
        padding: 1.25rem 1.35rem;
        display: flex;
        flex-direction: column;
        gap: 0.35rem;
        border-top: 3px solid var(--brand-primary);

        &.accent-success {
          border-top-color: #059669;
        }
        &.accent-danger {
          border-top-color: #dc2626;
        }
      }

      .kpi-top {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 0.5rem;
      }

      .kpi-icon {
        width: 28px;
        height: 28px;
        border-radius: 7px;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        font-size: 0.85rem;
        font-weight: 700;

        &.brand {
          background: var(--brand-primary-light);
          color: var(--brand-primary);
        }
        &.success {
          background: var(--success-bg);
          color: var(--success-text);
        }
        &.danger {
          background: var(--danger-bg);
          color: var(--danger-text);
        }
        &.info {
          background: var(--info-bg);
          color: var(--info-text);
        }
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

      .completion-banner {
        margin-bottom: 1.5rem;
      }

      .dash-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(360px, 1fr));
        gap: 1.25rem;
      }

      .charts-row {
        margin-bottom: 1.5rem;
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

      .deadline-meta {
        display: flex;
        flex-direction: column;
        align-items: flex-end;
        gap: 0.25rem;
        flex-shrink: 0;
      }

      .overdue-text {
        color: var(--danger-text);
        font-weight: 600;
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
        margin-bottom: 0.35rem;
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
        transition: width 0.25s ease;
      }

      .skeleton-card {
        min-height: 110px;
        justify-content: center;
      }

      .skeleton-line {
        border-radius: 6px;
        background: var(--bg-subtle);
        &.short {
          height: 12px;
          width: 55%;
        }
        &.tall {
          height: 28px;
          width: 40%;
          margin-top: 0.5rem;
        }
      }

      @media (max-width: 640px) {
        .dash-grid {
          grid-template-columns: 1fr;
        }
      }
    `,
  ],
})
export class DashboardComponent implements OnInit {
  private readonly dashboardService = inject(DashboardService);

  readonly data = signal<DashboardResponse | null>(null);
  readonly loading = signal(false);
  readonly errorMessage = signal<string | null>(null);

  readonly superOrgStatusSegments = computed<ChartSegment[]>(() => {
    const sa = this.data()?.super_admin;
    if (!sa) return [];
    return [
      { label: 'Active', value: sa.active_organizations, color: '#059669' },
      { label: 'Inactive', value: sa.inactive_organizations, color: '#dc2626' },
    ];
  });

  readonly orgTaskStatusSegments = computed<ChartSegment[]>(() =>
    this.mapTaskStatusSegments(this.data()?.org_admin?.task_status_summary),
  );

  readonly orgProjectStatusSegments = computed<ChartSegment[]>(() =>
    this.mapProjectStatusSegments(this.data()?.org_admin?.project_status_summary),
  );

  readonly pmTaskStatusSegments = computed<ChartSegment[]>(() =>
    this.mapTaskStatusSegments(this.data()?.project_manager?.task_status_summary),
  );

  readonly pmTaskPrioritySegments = computed<ChartSegment[]>(() =>
    this.mapTaskPrioritySegments(this.data()?.project_manager?.task_priority_summary),
  );

  readonly tmTaskStatusSegments = computed<ChartSegment[]>(() =>
    this.mapTaskStatusSegments(this.data()?.team_member?.task_status_summary),
  );

  readonly tmTaskPrioritySegments = computed<ChartSegment[]>(() =>
    this.mapTaskPrioritySegments(this.data()?.team_member?.task_priority_summary),
  );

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

  private mapTaskStatusSegments(summary?: Record<string, number>): ChartSegment[] {
    if (!summary) return [];
    return [
      { label: 'To Do', value: summary['TODO'] ?? 0, color: '#64748b' },
      { label: 'In Progress', value: summary['IN_PROGRESS'] ?? 0, color: '#2563eb' },
      { label: 'In Review', value: summary['IN_REVIEW'] ?? 0, color: '#d97706' },
      { label: 'Completed', value: summary['COMPLETED'] ?? 0, color: '#059669' },
    ];
  }

  private mapProjectStatusSegments(summary?: Record<string, number>): ChartSegment[] {
    if (!summary) return [];
    return [
      { label: 'Planning', value: summary['PLANNING'] ?? 0, color: '#64748b' },
      { label: 'Active', value: summary['ACTIVE'] ?? 0, color: '#4f46e5' },
      { label: 'On Hold', value: summary['ON_HOLD'] ?? 0, color: '#d97706' },
      { label: 'Completed', value: summary['COMPLETED'] ?? 0, color: '#059669' },
      { label: 'Archived', value: summary['ARCHIVED'] ?? 0, color: '#94a3b8' },
    ];
  }

  private mapTaskPrioritySegments(summary?: Record<string, number>): ChartSegment[] {
    if (!summary) return [];
    return [
      { label: 'Low', value: summary['LOW'] ?? 0, color: '#64748b' },
      { label: 'Medium', value: summary['MEDIUM'] ?? 0, color: '#2563eb' },
      { label: 'High', value: summary['HIGH'] ?? 0, color: '#d97706' },
      { label: 'Critical', value: summary['CRITICAL'] ?? 0, color: '#dc2626' },
    ];
  }
}
