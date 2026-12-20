import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { TaskService } from '../../core/services/task.service';
import { ProjectService } from '../../core/services/project.service';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { TaskItem, TaskStatus } from '../../core/models/task.model';
import { Project, ProjectMember, ProjectPriority } from '../../core/models/project.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { ConfirmDialogComponent } from '../../shared/components/confirm-dialog.component';

@Component({
  selector: 'app-task-list',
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
        <h1>{{ mineOnly() ? 'My Tasks' : 'Tasks' }}</h1>
        <p>{{ mineOnly() ? 'Tasks assigned directly to you' : 'Create, assign, and monitor project tasks' }}</p>
      </div>
      @if (canManage() && !mineOnly()) {
        <button type="button" class="btn btn-primary" (click)="openCreateModal()">+ New Task</button>
      }
    </div>

    <div class="card">
      <div class="card-body">
        <div class="toolbar">
          <input
            type="search"
            class="form-control search-input"
            placeholder="Search tasks..."
            [(ngModel)]="searchTerm"
            (keyup.enter)="onFilterChange()"
          />
          <select class="form-control filter-select" [(ngModel)]="statusFilter" (change)="onFilterChange()">
            <option value="">All Statuses</option>
            <option value="TODO">To Do</option>
            <option value="IN_PROGRESS">In Progress</option>
            <option value="IN_REVIEW">In Review</option>
            <option value="COMPLETED">Completed</option>
          </select>
          <select class="form-control filter-select" [(ngModel)]="priorityFilter" (change)="onFilterChange()">
            <option value="">All Priorities</option>
            <option value="LOW">Low</option>
            <option value="MEDIUM">Medium</option>
            <option value="HIGH">High</option>
            <option value="CRITICAL">Critical</option>
          </select>
          <label class="overdue-check">
            <input type="checkbox" [(ngModel)]="overdueOnly" (change)="onFilterChange()" />
            Overdue only
          </label>
          <button type="button" class="btn btn-secondary" (click)="onFilterChange()">Apply</button>
        </div>

        @if (errorMessage()) {
          <div class="alert alert-error">{{ errorMessage() }}</div>
        }

        @if (loading()) {
          <div class="loading-state">
            <span class="spinner"></span>
            <p>Loading tasks...</p>
          </div>
        } @else if (tasks().length === 0) {
          <div class="empty-state">
            <h3>No tasks found</h3>
            <p>Adjust your filters or create a new task.</p>
          </div>
        } @else {
          <div class="table-responsive">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Title</th>
                  <th>Project</th>
                  <th>Assignee</th>
                  <th>Priority</th>
                  <th>Status</th>
                  <th>Due Date</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                @for (t of tasks(); track t.id) {
                  <tr>
                    <td>
                      <a [routerLink]="['/tasks', t.id]"><strong>{{ t.title }}</strong></a>
                      @if (t.is_overdue) {
                        <span class="overdue-tag">OVERDUE</span>
                      }
                    </td>
                    <td>{{ t.project_name || '—' }}</td>
                    <td>{{ t.assignee_name || 'Unassigned' }}</td>
                    <td><app-status-badge [status]="t.priority" variant="role" /></td>
                    <td>
                      <select
                        class="form-control status-inline"
                        [ngModel]="t.status"
                        (ngModelChange)="changeStatus(t, $event)"
                      >
                        <option value="TODO">TODO</option>
                        <option value="IN_PROGRESS">IN PROGRESS</option>
                        <option value="IN_REVIEW">IN REVIEW</option>
                        <option value="COMPLETED">COMPLETED</option>
                      </select>
                    </td>
                    <td>{{ t.due_date ? (t.due_date | date: 'mediumDate') : '—' }}</td>
                    <td class="actions-cell">
                      <a [routerLink]="['/tasks', t.id]" class="btn btn-secondary btn-sm">Open</a>
                      @if (canManage()) {
                        <button type="button" class="btn btn-secondary btn-sm" (click)="openEditModal(t)">Edit</button>
                        <button type="button" class="btn btn-danger btn-sm" (click)="deleteTask(t)">Delete</button>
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
            <h3>{{ editingTask() ? 'Edit Task' : 'Create Task' }}</h3>
            <button type="button" class="btn btn-secondary btn-sm" (click)="modalOpen.set(false)">Close</button>
          </div>
          <form [formGroup]="taskForm" (ngSubmit)="submitForm()">
            <div class="modal-body">
              @if (modalError()) {
                <div class="alert alert-error">{{ modalError() }}</div>
              }

              @if (!editingTask()) {
                <div class="form-group">
                  <label class="form-label" for="taskProject">Project *</label>
                  <select id="taskProject" class="form-control" formControlName="project_id" (change)="onProjectSelected()">
                    <option value="">Select project...</option>
                    @for (p of projects(); track p.id) {
                      <option [value]="p.id">{{ p.name }}</option>
                    }
                  </select>
                </div>
              }

              <div class="form-group">
                <label class="form-label" for="taskTitle">Title *</label>
                <input id="taskTitle" type="text" class="form-control" formControlName="title" />
              </div>

              <div class="form-group">
                <label class="form-label" for="taskDesc">Description</label>
                <textarea id="taskDesc" rows="3" class="form-control" formControlName="description"></textarea>
              </div>

              <div class="two-col">
                <div class="form-group">
                  <label class="form-label" for="taskPriority">Priority</label>
                  <select id="taskPriority" class="form-control" formControlName="priority">
                    <option value="LOW">Low</option>
                    <option value="MEDIUM">Medium</option>
                    <option value="HIGH">High</option>
                    <option value="CRITICAL">Critical</option>
                  </select>
                </div>
                <div class="form-group">
                  <label class="form-label" for="taskStatus">Status</label>
                  <select id="taskStatus" class="form-control" formControlName="status">
                    <option value="TODO">To Do</option>
                    <option value="IN_PROGRESS">In Progress</option>
                    <option value="IN_REVIEW">In Review</option>
                    <option value="COMPLETED">Completed</option>
                  </select>
                </div>
              </div>

              <div class="two-col">
                <div class="form-group">
                  <label class="form-label" for="taskAssignee">Assignee (Project Member)</label>
                  <select id="taskAssignee" class="form-control" formControlName="assignee_id">
                    <option value="">Unassigned</option>
                    @for (m of projectMembers(); track m.user_id) {
                      <option [value]="m.user_id">{{ m.full_name }}</option>
                    }
                  </select>
                </div>
                <div class="form-group">
                  <label class="form-label" for="taskDue">Due Date</label>
                  <input id="taskDue" type="date" class="form-control" formControlName="due_date" />
                </div>
              </div>
            </div>
            <div class="modal-footer">
              <button type="button" class="btn btn-secondary" (click)="modalOpen.set(false)">Cancel</button>
              <button type="submit" class="btn btn-primary" [disabled]="saving()">
                {{ saving() ? 'Saving...' : editingTask() ? 'Save Changes' : 'Create Task' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    }

    <app-confirm-dialog
      [open]="!!confirmDeleteTarget()"
      title="Delete Task"
      [message]="'Are you sure you want to delete task ' + (confirmDeleteTarget()?.title || '') + '?'"
      confirmLabel="Delete Task"
      (confirmed)="confirmDelete()"
      (cancelled)="confirmDeleteTarget.set(null)"
    />
  `,
  styles: [
    `
      .actions-cell { display: flex; gap: 0.4rem; flex-wrap: wrap; }
      .two-col { display: grid; grid-template-columns: 1fr 1fr; gap: 0.75rem; }
      .overdue-check { display: inline-flex; align-items: center; gap: 0.4rem; font-size: 0.85rem; color: var(--text-secondary); }
      .overdue-tag {
        display: inline-block; margin-left: 0.4rem; padding: 0.1rem 0.4rem;
        border-radius: 4px; font-size: 0.68rem; font-weight: 700;
        background: var(--danger-bg); color: var(--danger-text);
      }
      .status-inline { width: auto; padding: 0.3rem 0.5rem; font-size: 0.78rem; }
      .pagination-bar {
        display: flex; justify-content: space-between; align-items: center;
        margin-top: 1rem; padding-top: 1rem; border-top: 1px solid var(--border-color);
        font-size: 0.85rem; color: var(--text-secondary);
      }
      .pagination-btns { display: flex; gap: 0.5rem; }
    `,
  ],
})
export class TaskListComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly taskService = inject(TaskService);
  private readonly projectService = inject(ProjectService);
  private readonly authService = inject(AuthService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly mineOnly = signal(false);
  readonly tasks = signal<TaskItem[]>([]);
  readonly projects = signal<Project[]>([]);
  readonly projectMembers = signal<ProjectMember[]>([]);
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly errorMessage = signal<string | null>(null);
  readonly modalError = signal<string | null>(null);
  readonly modalOpen = signal(false);
  readonly editingTask = signal<TaskItem | null>(null);
  readonly confirmDeleteTarget = signal<TaskItem | null>(null);

  readonly page = signal(1);
  readonly total = signal(0);
  readonly totalPages = signal(1);

  searchTerm = '';
  statusFilter = '';
  priorityFilter = '';
  overdueOnly = false;

  readonly canManage = computed(() => {
    const role = this.authService.userRole();
    return role === 'ORGANIZATION_ADMIN' || role === 'PROJECT_MANAGER';
  });

  readonly taskForm = this.fb.nonNullable.group({
    project_id: ['', [Validators.required]],
    title: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(200)]],
    description: ['', [Validators.maxLength(4000)]],
    assignee_id: [''],
    priority: ['MEDIUM' as ProjectPriority, [Validators.required]],
    status: ['TODO' as TaskStatus, [Validators.required]],
    due_date: [''],
  });

  ngOnInit(): void {
    this.mineOnly.set(Boolean(this.route.snapshot.data['mineOnly']));
    this.loadTasks();
    if (this.canManage()) {
      this.projectService.listProjects({ page_size: 100 }).subscribe({
        next: (res) => this.projects.set(res.data.items),
        error: () => {},
      });
    }
  }

  onFilterChange(): void {
    this.page.set(1);
    this.loadTasks();
  }

  goToPage(nextPage: number): void {
    this.page.set(nextPage);
    this.loadTasks();
  }

  loadTasks(): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.taskService
      .listTasks(
        {
          search: this.searchTerm,
          status: this.statusFilter,
          priority: this.priorityFilter,
          overdue: this.overdueOnly,
          page: this.page(),
          page_size: 10,
        },
        this.mineOnly(),
      )
      .subscribe({
        next: (res) => {
          this.tasks.set(res.data.items);
          this.total.set(res.data.total);
          this.totalPages.set(res.data.total_pages);
          this.loading.set(false);
        },
        error: (err: HttpErrorResponse) => {
          this.loading.set(false);
          const body = err.error as ApiErrorResponse | undefined;
          this.errorMessage.set(body?.error?.message ?? 'Failed to load tasks.');
        },
      });
  }

  onProjectSelected(): void {
    const pid = this.taskForm.controls.project_id.value;
    if (!pid) {
      this.projectMembers.set([]);
      return;
    }
    this.projectService.listMembers(pid).subscribe({
      next: (res) => this.projectMembers.set(res.data ?? []),
      error: () => this.projectMembers.set([]),
    });
  }

  openCreateModal(): void {
    this.editingTask.set(null);
    this.modalError.set(null);
    this.projectMembers.set([]);
    this.taskForm.reset({
      project_id: '',
      title: '',
      description: '',
      assignee_id: '',
      priority: 'MEDIUM',
      status: 'TODO',
      due_date: '',
    });
    this.modalOpen.set(true);
  }

  openEditModal(t: TaskItem): void {
    this.editingTask.set(t);
    this.modalError.set(null);
    this.taskForm.reset({
      project_id: t.project_id,
      title: t.title,
      description: t.description ?? '',
      assignee_id: t.assignee_id ?? '',
      priority: t.priority,
      status: t.status,
      due_date: t.due_date ? t.due_date.slice(0, 10) : '',
    });
    this.onProjectSelected();
    this.modalOpen.set(true);
  }

  submitForm(): void {
    if (this.taskForm.invalid) {
      this.taskForm.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.modalError.set(null);
    const raw = this.taskForm.getRawValue();
    const editing = this.editingTask();

    const req$ = editing
      ? this.taskService.updateTask(editing.id, {
          title: raw.title,
          description: raw.description,
          assignee_id: raw.assignee_id ? raw.assignee_id : null,
          priority: raw.priority,
          status: raw.status,
          due_date: raw.due_date ? new Date(raw.due_date).toISOString() : null,
        })
      : this.taskService.createTask({
          project_id: raw.project_id,
          title: raw.title,
          description: raw.description,
          assignee_id: raw.assignee_id ? raw.assignee_id : null,
          priority: raw.priority,
          status: raw.status,
          due_date: raw.due_date ? new Date(raw.due_date).toISOString() : null,
        });

    req$.subscribe({
      next: () => {
        this.saving.set(false);
        this.modalOpen.set(false);
        this.toastService.success(editing ? 'Task updated.' : 'Task created.');
        this.loadTasks();
      },
      error: (err: HttpErrorResponse) => {
        this.saving.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.modalError.set(body?.error?.message ?? 'Failed to save task.');
      },
    });
  }

  changeStatus(t: TaskItem, status: TaskStatus): void {
    this.taskService.updateTaskStatus(t.id, status).subscribe({
      next: () => {
        this.toastService.success('Task status updated.');
        this.loadTasks();
      },
      error: (err: HttpErrorResponse) => {
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to update status.');
      },
    });
  }

  deleteTask(t: TaskItem): void {
    this.confirmDeleteTarget.set(t);
  }

  confirmDelete(): void {
    const t = this.confirmDeleteTarget();
    if (!t) return;
    this.confirmDeleteTarget.set(null);
    this.taskService.deleteTask(t.id).subscribe({
      next: () => {
        this.toastService.success('Task deleted.');
        this.loadTasks();
      },
      error: (err: HttpErrorResponse) => {
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to delete task.');
      },
    });
  }
}
