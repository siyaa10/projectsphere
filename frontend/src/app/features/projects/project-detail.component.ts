import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { ProjectService } from '../../core/services/project.service';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { Project, ProjectMember } from '../../core/models/project.model';
import { Employee } from '../../core/models/user.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { ConfirmDialogComponent } from '../../shared/components/confirm-dialog.component';

@Component({
  selector: 'app-project-detail',
  standalone: true,
  imports: [CommonModule, RouterLink, ReactiveFormsModule, DatePipe, StatusBadgeComponent, ConfirmDialogComponent],
  template: `
    <div class="page-header">
      <div>
        <a routerLink="/projects" class="back-link">&larr; Back to Projects</a>
        <h1>{{ project()?.name || 'Project Details' }}</h1>
      </div>
      <a routerLink="/tasks" class="btn btn-secondary">View All Tasks</a>
    </div>

    @if (loading()) {
      <div class="card card-body loading-state">
        <span class="spinner"></span>
        <p>Loading project details...</p>
      </div>
    } @else if (errorMessage()) {
      <div class="alert alert-error">{{ errorMessage() }}</div>
    } @else if (project(); as p) {
      <div class="detail-grid">
        <div class="card">
          <div class="card-header">
            <h3>Project Overview</h3>
            <div class="badges">
              <app-status-badge [status]="p.priority" variant="role" />
              <app-status-badge [status]="p.status" variant="role" />
            </div>
          </div>
          <div class="card-body">
            <p class="desc">{{ p.description || 'No description provided.' }}</p>
            <div class="meta-grid">
              <div><span class="label">Manager</span><strong>{{ p.manager_name || 'Unassigned' }}</strong></div>
              <div><span class="label">Start Date</span><span>{{ p.start_date ? (p.start_date | date: 'mediumDate') : '—' }}</span></div>
              <div><span class="label">End Date</span><span>{{ p.end_date ? (p.end_date | date: 'mediumDate') : '—' }}</span></div>
              <div><span class="label">Tasks</span><span>{{ p.task_count }}</span></div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header">
            <h3>Project Members ({{ members().length }})</h3>
          </div>
          <div class="card-body">
            @if (canManage()) {
              <form class="add-member-form" [formGroup]="memberForm" (ngSubmit)="addMember()">
                <select class="form-control" formControlName="user_id">
                  <option value="">Select employee to add...</option>
                  @for (emp of candidates(); track emp.id) {
                    <option [value]="emp.id">{{ emp.full_name }} ({{ emp.role }})</option>
                  }
                </select>
                <select class="form-control role-select" formControlName="project_role">
                  <option value="MEMBER">Member</option>
                  <option value="MANAGER">Manager</option>
                </select>
                <button type="submit" class="btn btn-primary" [disabled]="addingMember()">
                  {{ addingMember() ? 'Adding...' : 'Add' }}
                </button>
              </form>
            }

            @if (members().length === 0) {
              <div class="empty-state">No members assigned to this project yet.</div>
            } @else {
              <div class="member-list">
                @for (m of members(); track m.id) {
                  <div class="member-row">
                    <div>
                      <strong>{{ m.full_name }}</strong>
                      <div class="muted">{{ m.email }} &middot; {{ m.user_role }}</div>
                    </div>
                    <div class="member-actions">
                      <app-status-badge [status]="m.project_role" variant="role" />
                      @if (canManage()) {
                        <button
                          type="button"
                          class="btn btn-danger btn-sm"
                          [disabled]="removingMemberId() === m.user_id"
                          (click)="removeMember(m)"
                        >
                          {{ removingMemberId() === m.user_id ? 'Removing...' : 'Remove' }}
                        </button>
                      }
                    </div>
                  </div>
                }
              </div>
            }
          </div>
        </div>
      </div>
    }

    <app-confirm-dialog
      [open]="!!confirmRemoveTarget()"
      title="Remove Project Member?"
      [message]="'Are you sure you want to remove ' + (confirmRemoveTarget()?.full_name || 'this member') + ' from this project? They will lose access to project resources and assigned tasks.'"
      confirmLabel="Remove Member"
      (confirmed)="confirmRemoveMember()"
      (cancelled)="confirmRemoveTarget.set(null)"
    />
  `,
  styles: [
    `
      .back-link { font-size: 0.85rem; color: var(--brand-primary); text-decoration: none; display: inline-block; margin-bottom: 0.35rem; }
      .badges { display: flex; gap: 0.4rem; }
      .detail-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 1.5rem; align-items: start; }
      .desc { color: var(--text-secondary); margin-bottom: 1.25rem; }
      .meta-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; > div { display: flex; flex-direction: column; gap: 0.2rem; } }
      .label { font-size: 0.76rem; color: var(--text-muted); text-transform: uppercase; }
      .add-member-form { display: flex; gap: 0.5rem; margin-bottom: 1.25rem; flex-wrap: wrap; }
      .add-member-form select:first-child { flex: 1 1 200px; }
      .role-select { width: auto; }
      .member-list { display: flex; flex-direction: column; gap: 0.75rem; }
      .member-row { display: flex; justify-content: space-between; align-items: center; gap: 0.75rem; padding-bottom: 0.65rem; border-bottom: 1px solid var(--border-color); }
      .member-actions { display: flex; align-items: center; gap: 0.5rem; }
      .muted { font-size: 0.8rem; color: var(--text-muted); }
      @media (max-width: 960px) { .detail-grid { grid-template-columns: 1fr; } }
    `,
  ],
})
export class ProjectDetailComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly projectService = inject(ProjectService);
  private readonly authService = inject(AuthService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly project = signal<Project | null>(null);
  readonly members = signal<ProjectMember[]>([]);
  readonly candidates = signal<Employee[]>([]);
  readonly loading = signal(false);
  readonly addingMember = signal(false);
  readonly removingMemberId = signal<string | null>(null);
  readonly confirmRemoveTarget = signal<ProjectMember | null>(null);
  readonly errorMessage = signal<string | null>(null);

  private projectId = '';

  readonly canManage = computed(() => {
    const role = this.authService.userRole();
    return role === 'ORGANIZATION_ADMIN' || role === 'PROJECT_MANAGER';
  });

  readonly memberForm = this.fb.nonNullable.group({
    user_id: ['', [Validators.required]],
    project_role: ['MEMBER' as 'MANAGER' | 'MEMBER', [Validators.required]],
  });

  ngOnInit(): void {
    this.projectId = this.route.snapshot.paramMap.get('id') ?? '';
    this.loadData();
    if (this.canManage()) {
      this.projectService.getCandidateEmployees().subscribe({
        next: (res) => this.candidates.set(res.data ?? []),
        error: () => {},
      });
    }
  }

  loadData(): void {
    this.loading.set(true);
    this.projectService.getProject(this.projectId).subscribe({
      next: (res) => {
        this.project.set(res.data);
        this.loading.set(false);
        this.loadMembers();
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(body?.error?.message ?? 'Failed to load project.');
      },
    });
  }

  loadMembers(): void {
    this.projectService.listMembers(this.projectId).subscribe({
      next: (res) => this.members.set(res.data ?? []),
      error: () => {},
    });
  }

  addMember(): void {
    if (this.memberForm.invalid) return;
    this.addingMember.set(true);
    this.projectService.addMember(this.projectId, this.memberForm.getRawValue()).subscribe({
      next: () => {
        this.addingMember.set(false);
        this.memberForm.reset({ user_id: '', project_role: 'MEMBER' });
        this.toastService.success('Member added to project.');
        this.loadMembers();
      },
      error: (err: HttpErrorResponse) => {
        this.addingMember.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to add member.');
      },
    });
  }

  removeMember(m: ProjectMember): void {
    this.confirmRemoveTarget.set(m);
  }

  confirmRemoveMember(): void {
    const m = this.confirmRemoveTarget();
    if (!m || this.removingMemberId()) return;

    this.confirmRemoveTarget.set(null);
    this.removingMemberId.set(m.user_id);

    this.projectService.removeMember(this.projectId, m.user_id).subscribe({
      next: () => {
        this.removingMemberId.set(null);
        this.toastService.success(`${m.full_name} was removed from the project.`);
        this.loadMembers();
      },
      error: (err: HttpErrorResponse) => {
        this.removingMemberId.set(null);
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to remove member.');
      },
    });
  }
}
