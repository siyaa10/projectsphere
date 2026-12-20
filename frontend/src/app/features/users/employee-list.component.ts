import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { UserService } from '../../core/services/user.service';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { Employee } from '../../core/models/user.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-employee-list',
  standalone: true,
  imports: [CommonModule, FormsModule, ReactiveFormsModule, DatePipe, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Employees</h1>
        <p>Manage team members, project managers, and account access within your organization</p>
      </div>
      <button type="button" class="btn btn-primary" (click)="openCreateModal()">
        + Add Employee
      </button>
    </div>

    <div class="card">
      <div class="card-body">
        <div class="toolbar">
          <input
            type="search"
            class="form-control search-input"
            placeholder="Search by name or email..."
            [(ngModel)]="searchTerm"
            (keyup.enter)="loadEmployees()"
          />
          <select
            class="form-control filter-select"
            [(ngModel)]="roleFilter"
            (change)="loadEmployees()"
          >
            <option value="">All Roles</option>
            <option value="ORGANIZATION_ADMIN">Organization Admin</option>
            <option value="PROJECT_MANAGER">Project Manager</option>
            <option value="TEAM_MEMBER">Team Member</option>
          </select>
          <select
            class="form-control filter-select"
            [(ngModel)]="statusFilter"
            (change)="loadEmployees()"
          >
            <option value="">All Statuses</option>
            <option value="ACTIVE">Active</option>
            <option value="INACTIVE">Inactive</option>
          </select>
          <button type="button" class="btn btn-secondary" (click)="loadEmployees()">Search</button>
          <button type="button" class="btn btn-ghost" (click)="clearFilters()">Clear</button>
        </div>

        @if (errorMessage()) {
          <div class="alert alert-error">{{ errorMessage() }}</div>
        }

        @if (loading()) {
          <div class="loading-state">
            <span class="spinner"></span>
            <p>Loading employees...</p>
          </div>
        } @else if (employees().length === 0) {
          <div class="empty-state">
            <h3>No employees found</h3>
            <p>Add an employee or adjust your search and filter criteria.</p>
          </div>
        } @else {
          <div class="table-responsive">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Full Name</th>
                  <th>Email</th>
                  <th>Role</th>
                  <th>Status</th>
                  <th>Joined</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                @for (emp of employees(); track emp.id) {
                  <tr>
                    <td>
                      <strong>{{ emp.full_name }}</strong>
                    </td>
                    <td>{{ emp.email }}</td>
                    <td>
                      <app-status-badge [status]="emp.role" variant="role" />
                    </td>
                    <td>
                      <app-status-badge [status]="emp.status" />
                    </td>
                    <td>{{ emp.created_at | date: 'mediumDate' }}</td>
                    <td class="actions-cell">
                      <button
                        type="button"
                        class="btn btn-secondary btn-sm"
                        (click)="selectedEmployee.set(emp)"
                      >
                        Details
                      </button>
                      @if (emp.role !== 'ORGANIZATION_ADMIN') {
                        <button
                          type="button"
                          class="btn btn-secondary btn-sm"
                          (click)="openEditModal(emp)"
                        >
                          Edit
                        </button>
                      }
                      <button
                        type="button"
                        class="btn btn-sm"
                        [class.btn-danger]="emp.status === 'ACTIVE'"
                        [class.btn-success]="emp.status === 'INACTIVE'"
                        [disabled]="togglingId() === emp.id || emp.id === currentUserId()"
                        (click)="toggleStatus(emp)"
                      >
                        {{ emp.status === 'ACTIVE' ? 'Deactivate' : 'Activate' }}
                      </button>
                    </td>
                  </tr>
                }
              </tbody>
            </table>
          </div>
        }
      </div>
    </div>

    <!-- Add / Edit Employee Modal -->
    @if (formModalOpen()) {
      <div class="modal-backdrop" (click)="closeFormModal()">
        <div class="modal-dialog" (click)="$event.stopPropagation()">
          <div class="modal-header">
            <h3>{{ editingEmployee() ? 'Edit Employee' : 'Add Employee' }}</h3>
            <button type="button" class="btn btn-secondary btn-sm" (click)="closeFormModal()">
              Close
            </button>
          </div>
          <form [formGroup]="userForm" (ngSubmit)="submitForm()">
            <div class="modal-body">
              @if (modalError()) {
                <div class="alert alert-error">{{ modalError() }}</div>
              }

              <div class="form-group">
                <label class="form-label" for="empName">Full Name *</label>
                <input
                  id="empName"
                  type="text"
                  class="form-control"
                  formControlName="full_name"
                  placeholder="Jordan Taylor"
                />
                @if (userForm.controls.full_name.invalid && userForm.controls.full_name.touched) {
                  <span class="form-error">Full name is required (2-150 characters).</span>
                }
              </div>

              <div class="form-group">
                <label class="form-label" for="empEmail">Work Email *</label>
                <input
                  id="empEmail"
                  type="email"
                  class="form-control"
                  formControlName="email"
                  placeholder="jordan@company.com"
                />
                @if (userForm.controls.email.invalid && userForm.controls.email.touched) {
                  <span class="form-error">Valid email is required.</span>
                }
              </div>

              @if (!editingEmployee()) {
                <div class="form-group">
                  <label class="form-label" for="empPassword">Initial Password *</label>
                  <input
                    id="empPassword"
                    type="password"
                    class="form-control"
                    formControlName="password"
                    placeholder="Minimum 8 characters"
                  />
                  @if (userForm.controls.password.invalid && userForm.controls.password.touched) {
                    <span class="form-error">Password must be at least 8 characters.</span>
                  }
                </div>
              }

              <div class="form-group">
                <label class="form-label" for="empRole">Role *</label>
                <select id="empRole" class="form-control" formControlName="role">
                  <option value="TEAM_MEMBER">Team Member</option>
                  <option value="PROJECT_MANAGER">Project Manager</option>
                </select>
              </div>
            </div>
            <div class="modal-footer">
              <button type="button" class="btn btn-secondary" (click)="closeFormModal()">
                Cancel
              </button>
              <button type="submit" class="btn btn-primary" [disabled]="saving()">
                {{ saving() ? 'Saving...' : editingEmployee() ? 'Save Changes' : 'Create Employee' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    }

    <!-- Employee Details Modal -->
    @if (selectedEmployee(); as emp) {
      <div class="modal-backdrop" (click)="selectedEmployee.set(null)">
        <div class="modal-dialog" (click)="$event.stopPropagation()">
          <div class="modal-header">
            <h3>Employee Details</h3>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              (click)="selectedEmployee.set(null)"
            >
              Close
            </button>
          </div>
          <div class="modal-body">
            <div class="detail-list">
              <div><span class="detail-label">ID</span><code>{{ emp.id }}</code></div>
              <div><span class="detail-label">Full Name</span><strong>{{ emp.full_name }}</strong></div>
              <div><span class="detail-label">Email</span><span>{{ emp.email }}</span></div>
              <div>
                <span class="detail-label">Role</span>
                <app-status-badge [status]="emp.role" variant="role" />
              </div>
              <div>
                <span class="detail-label">Status</span>
                <app-status-badge [status]="emp.status" />
              </div>
              <div>
                <span class="detail-label">Created</span>
                <span>{{ emp.created_at | date: 'medium' }}</span>
              </div>
              <div>
                <span class="detail-label">Updated</span>
                <span>{{ emp.updated_at | date: 'medium' }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    }
  `,
  styles: [
    `
      .actions-cell {
        display: flex;
        gap: 0.4rem;
        flex-wrap: wrap;
      }

      .detail-list {
        display: flex;
        flex-direction: column;
        gap: 0.85rem;

        > div {
          display: flex;
          justify-content: space-between;
          align-items: center;
          gap: 1rem;
          padding-bottom: 0.5rem;
          border-bottom: 1px solid var(--border-color);
        }
      }

      .detail-label {
        font-size: 0.8rem;
        color: var(--text-muted);
        font-weight: 500;
      }
    `,
  ],
})
export class EmployeeListComponent implements OnInit {
  private readonly userService = inject(UserService);
  private readonly authService = inject(AuthService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly employees = signal<Employee[]>([]);
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly togglingId = signal<string | null>(null);
  readonly errorMessage = signal<string | null>(null);
  readonly modalError = signal<string | null>(null);

  readonly formModalOpen = signal(false);
  readonly editingEmployee = signal<Employee | null>(null);
  readonly selectedEmployee = signal<Employee | null>(null);

  searchTerm = '';
  roleFilter = '';
  statusFilter = '';

  readonly userForm = this.fb.nonNullable.group({
    full_name: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    email: ['', [Validators.required, Validators.email, Validators.maxLength(255)]],
    password: ['', [Validators.required, Validators.minLength(8), Validators.maxLength(72)]],
    role: ['TEAM_MEMBER' as 'PROJECT_MANAGER' | 'TEAM_MEMBER', [Validators.required]],
  });

  currentUserId(): string | null {
    return this.authService.currentUser()?.id ?? null;
  }

  ngOnInit(): void {
    this.loadEmployees();
  }

  loadEmployees(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    this.userService.listEmployees(this.searchTerm, this.roleFilter, this.statusFilter).subscribe({
      next: (res) => {
        this.employees.set(res.data ?? []);
        this.loading.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        this.errorMessage.set(this.extractError(err, 'Failed to load employees.'));
      },
    });
  }

  clearFilters(): void {
    this.searchTerm = '';
    this.roleFilter = '';
    this.statusFilter = '';
    this.loadEmployees();
  }

  openCreateModal(): void {
    this.editingEmployee.set(null);
    this.modalError.set(null);
    this.userForm.controls.password.setValidators([
      Validators.required,
      Validators.minLength(8),
      Validators.maxLength(72),
    ]);
    this.userForm.controls.password.updateValueAndValidity();
    this.userForm.reset({
      full_name: '',
      email: '',
      password: '',
      role: 'TEAM_MEMBER',
    });
    this.formModalOpen.set(true);
  }

  openEditModal(emp: Employee): void {
    this.editingEmployee.set(emp);
    this.modalError.set(null);
    this.userForm.controls.password.clearValidators();
    this.userForm.controls.password.updateValueAndValidity();
    const role = emp.role === 'PROJECT_MANAGER' ? 'PROJECT_MANAGER' : 'TEAM_MEMBER';
    this.userForm.reset({
      full_name: emp.full_name,
      email: emp.email,
      password: '',
      role,
    });
    this.formModalOpen.set(true);
  }

  closeFormModal(): void {
    this.formModalOpen.set(false);
  }

  submitForm(): void {
    if (this.userForm.invalid) {
      this.userForm.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.modalError.set(null);
    const val = this.userForm.getRawValue();
    const editing = this.editingEmployee();

    const request$ = editing
      ? this.userService.updateEmployee(editing.id, {
          full_name: val.full_name,
          email: val.email,
          role: val.role,
        })
      : this.userService.createEmployee(val);

    request$.subscribe({
      next: () => {
        this.saving.set(false);
        this.formModalOpen.set(false);
        this.toastService.success(
          editing ? 'Employee updated successfully.' : 'Employee created successfully.',
        );
        this.loadEmployees();
      },
      error: (err: HttpErrorResponse) => {
        this.saving.set(false);
        this.modalError.set(this.extractError(err, 'Failed to save employee.'));
      },
    });
  }

  toggleStatus(emp: Employee): void {
    const nextStatus = emp.status === 'ACTIVE' ? 'INACTIVE' : 'ACTIVE';
    this.togglingId.set(emp.id);

    this.userService.updateEmployeeStatus(emp.id, nextStatus).subscribe({
      next: () => {
        this.togglingId.set(null);
        this.toastService.success(`Employee ${nextStatus.toLowerCase()}.`);
        this.loadEmployees();
      },
      error: (err: HttpErrorResponse) => {
        this.togglingId.set(null);
        this.toastService.error(this.extractError(err, 'Failed to update employee status.'));
      },
    });
  }

  private extractError(err: HttpErrorResponse, fallback: string): string {
    const body = err.error as ApiErrorResponse | undefined;
    return body?.error?.message ?? fallback;
  }
}
