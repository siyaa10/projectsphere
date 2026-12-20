import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { ProjectService } from '../../core/services/project.service';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { Project, ProjectPriority, ProjectStatus } from '../../core/models/project.model';
import { Employee } from '../../core/models/user.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { ConfirmDialogComponent } from '../../shared/components/confirm-dialog.component';

@Component({
  selector: 'app-project-list',
  standalone: true,
  imports: [
    CommonModule,
    FormsModule,
    ReactiveFormsModule,
    RouterLink,
    DatePipe,
    StatusBadgeComponent,
    ConfirmDialogComponent,
  ],
  template: `
    <div class="page-header">
      <div>
        <h1>Projects</h1>
        <p>Plan, prioritize, and track projects across your organization</p>
      </div>
      @if (canManage()) {
        <button type="button" class="btn btn-primary" (click)="openCreateModal()">
          + New Project
        </button>
      }
    </div>

    <div class="card">
      <div class="card-body">
        <div class="toolbar">
          <input
            type="search"
            class="form-control search-input"
            placeholder="Search projects..."
            [(ngModel)]="searchTerm"
            (keyup.enter)="onFilterChange()"
          />
          <select class="form-control filter-select" [(ngModel)]="statusFilter" (change)="onFilterChange()">
            <option value="">All Statuses</option>
            <option value="PLANNING">Planning</option>
            <option value="ACTIVE">Active</option>
            <option value="ON_HOLD">On Hold</option>
            <option value="COMPLETED">Completed</option>
            <option value="ARCHIVED">Archived</option>
          </select>
          <select class="form-control filter-select" [(ngModel)]="priorityFilter" (change)="onFilterChange()">
            <option value="">All Priorities</option>
            <option value="LOW">Low</option>
            <option value="MEDIUM">Medium</option>
            <option value="HIGH">High</option>
            <option value="CRITICAL">Critical</option>
          </select>
          <select class="form-control filter-select" [(ngModel)]="sortBy" (change)="onFilterChange()">
            <option value="created_at">Sort: Newest</option>
            <option value="name">Sort: Name</option>
            <option value="priority">Sort: Priority</option>
            <option value="end_date">Sort: End Date</option>
          </select>
          <button type="button" class="btn btn-secondary" (click)="onFilterChange()">Apply</button>
        </div>

        @if (errorMessage()) {
          <div class="alert alert-error">{{ errorMessage() }}</div>
        }

        @if (loading()) {
          <div class="loading-state">
            <span class="spinner"></span>
            <p>Loading projects...</p>
          </div>
        } @else if (projects().length === 0) {
          <div class="empty-state">
            <h3>No projects found</h3>
            <p>Create a project or adjust your search and filters.</p>
          </div>
        } @else {
          <div class="table-responsive">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Project Name</th>
                  <th>Manager</th>
                  <th>Priority</th>
                  <th>Status</th>
                  <th>Timeline</th>
                  <th>Members / Tasks</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                @for (proj of projects(); track proj.id) {
                  <tr>
                    <td>
                      <a [routerLink]="['/projects', proj.id]"><strong>{{ proj.name }}</strong></a>
                    </td>
                    <td>{{ proj.manager_name || 'Unassigned' }}</td>
                    <td><app-status-badge [status]="proj.priority" variant="role" /></td>
                    <td><app-status-badge [status]="proj.status" variant="role" /></td>
                    <td>
                      {{ proj.start_date ? (proj.start_date | date: 'shortDate') : '—' }}
                      &rarr;
                      {{ proj.end_date ? (proj.end_date | date: 'shortDate') : '—' }}
                    </td>
                    <td>{{ proj.member_count }} members &middot; {{ proj.task_count }} tasks</td>
                    <td class="actions-cell">
                      <a [routerLink]="['/projects', proj.id]" class="btn btn-secondary btn-sm">Open</a>
                      @if (canManage()) {
                        <button type="button" class="btn btn-secondary btn-sm" (click)="openEditModal(proj)">Edit</button>
                        <button type="button" class="btn btn-danger btn-sm" (click)="deleteProject(proj)">Delete</button>
                      }
                    </td>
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

    @if (modalOpen()) {
      <div class="modal-backdrop" (click)="modalOpen.set(false)">
        <div class="modal-dialog" (click)="$event.stopPropagation()">
          <div class="modal-header">
            <h3>{{ editingProject() ? 'Edit Project' : 'Create Project' }}</h3>
            <button type="button" class="btn btn-secondary btn-sm" (click)="modalOpen.set(false)">Close</button>
          </div>
          <form [formGroup]="projectForm" (ngSubmit)="submitForm()">
            <div class="modal-body">
              @if (modalError()) {
                <div class="alert alert-error">{{ modalError() }}</div>
              }

              <div class="form-group">
                <label class="form-label" for="projName">Project Name *</label>
                <input id="projName" type="text" class="form-control" formControlName="name" />
                @if (projectForm.controls.name.invalid && projectForm.controls.name.touched) {
                  <span class="form-error">Project name is required (2-150 characters).</span>
                }
              </div>

              <div class="form-group">
                <label class="form-label" for="projDesc">Description</label>
                <textarea id="projDesc" rows="3" class="form-control" formControlName="description"></textarea>
              </div>

              <div class="two-col">
                <div class="form-group">
                  <label class="form-label" for="projStart">Start Date</label>
                  <input id="projStart" type="date" class="form-control" formControlName="start_date" />
                </div>
                <div class="form-group">
                  <label class="form-label" for="projEnd">End Date</label>
                  <input id="projEnd" type="date" class="form-control" formControlName="end_date" />
                </div>
              </div>

              <div class="two-col">
                <div class="form-group">
                  <label class="form-label" for="projPriority">Priority</label>
                  <select id="projPriority" class="form-control" formControlName="priority">
                    <option value="LOW">Low</option>
                    <option value="MEDIUM">Medium</option>
                    <option value="HIGH">High</option>
                    <option value="CRITICAL">Critical</option>
                  </select>
                </div>
                <div class="form-group">
                  <label class="form-label" for="projStatus">Status</label>
                  <select id="projStatus" class="form-control" formControlName="status">
                    <option value="PLANNING">Planning</option>
                    <option value="ACTIVE">Active</option>
                    <option value="ON_HOLD">On Hold</option>
                    <option value="COMPLETED">Completed</option>
                    <option value="ARCHIVED">Archived</option>
                  </select>
                </div>
              </div>

              <div class="form-group">
                <label class="form-label" for="projMgr">Project Manager</label>
                <select id="projMgr" class="form-control" formControlName="manager_id">
                  <option value="">Unassigned</option>
                  @for (mgr of managers(); track mgr.id) {
                    <option [value]="mgr.id">{{ mgr.full_name }} ({{ mgr.role }})</option>
                  }
                </select>
              </div>
            </div>
            <div class="modal-footer">
              <button type="button" class="btn btn-secondary" (click)="modalOpen.set(false)">Cancel</button>
              <button type="submit" class="btn btn-primary" [disabled]="saving()">
                {{ saving() ? 'Saving...' : editingProject() ? 'Save Changes' : 'Create Project' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    }

    <app-confirm-dialog
      [open]="!!confirmDeleteTarget()"
      title="Delete Project"
      [message]="'Are you sure you want to delete project ' + (confirmDeleteTarget()?.name || '') + '? This action cannot be undone.'"
      confirmLabel="Delete Project"
      (confirmed)="confirmDelete()"
      (cancelled)="confirmDeleteTarget.set(null)"
    />
  `,
  styles: [
    `
      .actions-cell { display: flex; gap: 0.4rem; flex-wrap: wrap; }
      .two-col { display: grid; grid-template-columns: 1fr 1fr; gap: 0.75rem; }
      .pagination-bar {
        display: flex; justify-content: space-between; align-items: center;
        margin-top: 1rem; padding-top: 1rem; border-top: 1px solid var(--border-color);
        font-size: 0.85rem; color: var(--text-secondary);
      }
      .pagination-btns { display: flex; gap: 0.5rem; }
    `,
  ],
})
export class ProjectListComponent implements OnInit {
  private readonly projectService = inject(ProjectService);
  private readonly authService = inject(AuthService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly projects = signal<Project[]>([]);
  readonly managers = signal<Employee[]>([]);
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly errorMessage = signal<string | null>(null);
  readonly modalError = signal<string | null>(null);
  readonly modalOpen = signal(false);
  readonly editingProject = signal<Project | null>(null);
  readonly confirmDeleteTarget = signal<Project | null>(null);

  readonly page = signal(1);
  readonly total = signal(0);
  readonly totalPages = signal(1);

  searchTerm = '';
  statusFilter = '';
  priorityFilter = '';
  sortBy = 'created_at';

  readonly canManage = computed(() => {
    const role = this.authService.userRole();
    return role === 'ORGANIZATION_ADMIN' || role === 'PROJECT_MANAGER';
  });

  readonly projectForm = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    description: ['', [Validators.maxLength(2000)]],
    start_date: [''],
    end_date: [''],
    priority: ['MEDIUM' as ProjectPriority, [Validators.required]],
    status: ['PLANNING' as ProjectStatus, [Validators.required]],
    manager_id: [''],
  });

  ngOnInit(): void {
    this.loadProjects();
    if (this.canManage()) {
      this.projectService.getCandidateEmployees().subscribe({
        next: (res) => {
          const eligible = (res.data ?? []).filter(
            (u) => u.role === 'PROJECT_MANAGER' || u.role === 'ORGANIZATION_ADMIN',
          );
          this.managers.set(eligible);
        },
        error: () => {},
      });
    }
  }

  onFilterChange(): void {
    this.page.set(1);
    this.loadProjects();
  }

  goToPage(nextPage: number): void {
    this.page.set(nextPage);
    this.loadProjects();
  }

  loadProjects(): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.projectService
      .listProjects({
        search: this.searchTerm,
        status: this.statusFilter,
        priority: this.priorityFilter,
        sort_by: this.sortBy,
        page: this.page(),
        page_size: 10,
      })
      .subscribe({
        next: (res) => {
          this.projects.set(res.data.items);
          this.total.set(res.data.total);
          this.totalPages.set(res.data.total_pages);
          this.loading.set(false);
        },
        error: (err: HttpErrorResponse) => {
          this.loading.set(false);
          const body = err.error as ApiErrorResponse | undefined;
          this.errorMessage.set(body?.error?.message ?? 'Failed to load projects.');
        },
      });
  }

  openCreateModal(): void {
    this.editingProject.set(null);
    this.modalError.set(null);
    this.projectForm.reset({
      name: '',
      description: '',
      start_date: '',
      end_date: '',
      priority: 'MEDIUM',
      status: 'PLANNING',
      manager_id: '',
    });
    this.modalOpen.set(true);
  }

  openEditModal(proj: Project): void {
    this.editingProject.set(proj);
    this.modalError.set(null);
    this.projectForm.reset({
      name: proj.name,
      description: proj.description ?? '',
      start_date: proj.start_date ? proj.start_date.slice(0, 10) : '',
      end_date: proj.end_date ? proj.end_date.slice(0, 10) : '',
      priority: proj.priority,
      status: proj.status,
      manager_id: proj.manager_id ?? '',
    });
    this.modalOpen.set(true);
  }

  submitForm(): void {
    if (this.projectForm.invalid) {
      this.projectForm.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.modalError.set(null);
    const raw = this.projectForm.getRawValue();
    const payload = {
      name: raw.name,
      description: raw.description,
      start_date: raw.start_date ? new Date(raw.start_date).toISOString() : null,
      end_date: raw.end_date ? new Date(raw.end_date).toISOString() : null,
      priority: raw.priority,
      status: raw.status,
      manager_id: raw.manager_id ? raw.manager_id : null,
    };

    const editing = this.editingProject();
    const req$ = editing
      ? this.projectService.updateProject(editing.id, payload)
      : this.projectService.createProject(payload);

    req$.subscribe({
      next: () => {
        this.saving.set(false);
        this.modalOpen.set(false);
        this.toastService.success(editing ? 'Project updated.' : 'Project created.');
        this.loadProjects();
      },
      error: (err: HttpErrorResponse) => {
        this.saving.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.modalError.set(body?.error?.message ?? 'Failed to save project.');
      },
    });
  }

  deleteProject(proj: Project): void {
    this.confirmDeleteTarget.set(proj);
  }

  confirmDelete(): void {
    const proj = this.confirmDeleteTarget();
    if (!proj) return;
    this.confirmDeleteTarget.set(null);
    this.projectService.deleteProject(proj.id).subscribe({
      next: () => {
        this.toastService.success('Project deleted.');
        this.loadProjects();
      },
      error: (err: HttpErrorResponse) => {
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to delete project.');
      },
    });
  }
}
