import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { OrganizationService } from '../../core/services/organization.service';
import { ToastService } from '../../core/services/toast.service';
import { Organization } from '../../core/models/organization.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-organization-list',
  standalone: true,
  imports: [CommonModule, FormsModule, ReactiveFormsModule, DatePipe, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Organizations</h1>
        <p>Register, monitor, and manage tenant organizations across ProjectSphere</p>
      </div>
      <button type="button" class="btn btn-primary" (click)="openCreateModal()">
        + Register Organization
      </button>
    </div>

    <div class="card">
      <div class="card-body">
        <div class="toolbar">
          <input
            type="search"
            class="form-control search-input"
            placeholder="Search by name, code, or email..."
            [(ngModel)]="searchTerm"
            (keyup.enter)="loadOrganizations()"
          />
          <select
            class="form-control filter-select"
            [(ngModel)]="statusFilter"
            (change)="loadOrganizations()"
          >
            <option value="">All Statuses</option>
            <option value="ACTIVE">Active</option>
            <option value="INACTIVE">Inactive</option>
          </select>
          <button type="button" class="btn btn-secondary" (click)="loadOrganizations()">
            Search
          </button>
        </div>

        @if (errorMessage()) {
          <div class="alert alert-error">{{ errorMessage() }}</div>
        }

        @if (loading()) {
          <div class="loading-state">
            <span class="spinner"></span>
            <p>Loading organizations...</p>
          </div>
        } @else if (organizations().length === 0) {
          <div class="empty-state">
            <h3>No organizations found</h3>
            <p>Register a new organization or adjust your search and filter criteria.</p>
          </div>
        } @else {
          <div class="table-responsive">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Code</th>
                  <th>Contact Email</th>
                  <th>Status</th>
                  <th>Created</th>
                  <th class="actions-col">Actions</th>
                </tr>
              </thead>
              <tbody>
                @for (org of organizations(); track org.id) {
                  <tr>
                    <td>
                      <strong>{{ org.name }}</strong>
                    </td>
                    <td>
                      <code>{{ org.code }}</code>
                    </td>
                    <td>{{ org.contact_email }}</td>
                    <td>
                      <app-status-badge [status]="org.status" />
                    </td>
                    <td>{{ org.created_at | date: 'mediumDate' }}</td>
                    <td class="actions-cell">
                      <button
                        type="button"
                        class="btn btn-secondary btn-sm"
                        (click)="openDetailsModal(org)"
                      >
                        Details
                      </button>
                      <button
                        type="button"
                        class="btn btn-secondary btn-sm"
                        (click)="openEditModal(org)"
                      >
                        Edit
                      </button>
                      <button
                        type="button"
                        class="btn btn-sm"
                        [class.btn-danger]="org.status === 'ACTIVE'"
                        [class.btn-success]="org.status === 'INACTIVE'"
                        [disabled]="togglingId() === org.id"
                        (click)="toggleStatus(org)"
                      >
                        {{ org.status === 'ACTIVE' ? 'Deactivate' : 'Activate' }}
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

    <!-- Create / Edit Modal -->
    @if (formModalOpen()) {
      <div class="modal-backdrop" (click)="closeFormModal()">
        <div class="modal-dialog" (click)="$event.stopPropagation()">
          <div class="modal-header">
            <h3>{{ editingOrg() ? 'Edit Organization' : 'Register Organization' }}</h3>
            <button type="button" class="btn btn-secondary btn-sm" (click)="closeFormModal()">
              Close
            </button>
          </div>
          <form [formGroup]="orgForm" (ngSubmit)="submitForm()">
            <div class="modal-body">
              @if (modalError()) {
                <div class="alert alert-error">{{ modalError() }}</div>
              }

              <div class="form-group">
                <label class="form-label" for="orgName">Organization Name *</label>
                <input
                  id="orgName"
                  type="text"
                  class="form-control"
                  formControlName="name"
                  placeholder="Acme Corporation"
                />
                @if (orgForm.controls.name.invalid && orgForm.controls.name.touched) {
                  <span class="form-error">Name is required (2-150 characters).</span>
                }
              </div>

              <div class="form-group">
                <label class="form-label" for="orgEmail">Contact Email *</label>
                <input
                  id="orgEmail"
                  type="email"
                  class="form-control"
                  formControlName="contact_email"
                  placeholder="contact@acme.com"
                />
                @if (
                  orgForm.controls.contact_email.invalid && orgForm.controls.contact_email.touched
                ) {
                  <span class="form-error">Valid contact email is required.</span>
                }
              </div>

              <div class="form-group">
                <label class="form-label" for="orgPhone">Contact Phone</label>
                <input
                  id="orgPhone"
                  type="text"
                  class="form-control"
                  formControlName="contact_phone"
                  placeholder="+1-555-0100"
                />
              </div>

              <div class="form-group">
                <label class="form-label" for="orgAddress">Address</label>
                <textarea
                  id="orgAddress"
                  rows="3"
                  class="form-control"
                  formControlName="address"
                  placeholder="100 Main St, Suite 400"
                ></textarea>
              </div>
            </div>
            <div class="modal-footer">
              <button type="button" class="btn btn-secondary" (click)="closeFormModal()">
                Cancel
              </button>
              <button type="submit" class="btn btn-primary" [disabled]="saving()">
                {{ saving() ? 'Saving...' : editingOrg() ? 'Save Changes' : 'Register' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    }

    <!-- Details Modal -->
    @if (selectedOrg(); as org) {
      <div class="modal-backdrop" (click)="selectedOrg.set(null)">
        <div class="modal-dialog" (click)="$event.stopPropagation()">
          <div class="modal-header">
            <h3>Organization Details</h3>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              (click)="selectedOrg.set(null)"
            >
              Close
            </button>
          </div>
          <div class="modal-body">
            <div class="detail-list">
              <div><span class="detail-label">ID</span><code>{{ org.id }}</code></div>
              <div><span class="detail-label">Name</span><strong>{{ org.name }}</strong></div>
              <div><span class="detail-label">Code</span><code>{{ org.code }}</code></div>
              <div><span class="detail-label">Contact Email</span><span>{{ org.contact_email }}</span></div>
              <div><span class="detail-label">Phone</span><span>{{ org.contact_phone || '—' }}</span></div>
              <div><span class="detail-label">Address</span><span>{{ org.address || '—' }}</span></div>
              <div>
                <span class="detail-label">Status</span>
                <app-status-badge [status]="org.status" />
              </div>
              <div>
                <span class="detail-label">Created</span>
                <span>{{ org.created_at | date: 'medium' }}</span>
              </div>
              <div>
                <span class="detail-label">Updated</span>
                <span>{{ org.updated_at | date: 'medium' }}</span>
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
export class OrganizationListComponent implements OnInit {
  private readonly orgService = inject(OrganizationService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly organizations = signal<Organization[]>([]);
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly togglingId = signal<string | null>(null);
  readonly errorMessage = signal<string | null>(null);
  readonly modalError = signal<string | null>(null);

  readonly formModalOpen = signal(false);
  readonly editingOrg = signal<Organization | null>(null);
  readonly selectedOrg = signal<Organization | null>(null);

  searchTerm = '';
  statusFilter = '';

  readonly orgForm = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    contact_email: ['', [Validators.required, Validators.email, Validators.maxLength(255)]],
    contact_phone: ['', [Validators.maxLength(32)]],
    address: ['', [Validators.maxLength(500)]],
  });

  ngOnInit(): void {
    this.loadOrganizations();
  }

  loadOrganizations(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    this.orgService.listOrganizations(this.searchTerm, this.statusFilter).subscribe({
      next: (res) => {
        this.organizations.set(res.data ?? []);
        this.loading.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        this.errorMessage.set(this.extractError(err, 'Failed to load organizations.'));
      },
    });
  }

  openCreateModal(): void {
    this.editingOrg.set(null);
    this.modalError.set(null);
    this.orgForm.reset({ name: '', contact_email: '', contact_phone: '', address: '' });
    this.formModalOpen.set(true);
  }

  openEditModal(org: Organization): void {
    this.editingOrg.set(org);
    this.modalError.set(null);
    this.orgForm.reset({
      name: org.name,
      contact_email: org.contact_email,
      contact_phone: org.contact_phone ?? '',
      address: org.address ?? '',
    });
    this.formModalOpen.set(true);
  }

  openDetailsModal(org: Organization): void {
    this.selectedOrg.set(org);
  }

  closeFormModal(): void {
    this.formModalOpen.set(false);
  }

  submitForm(): void {
    if (this.orgForm.invalid) {
      this.orgForm.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.modalError.set(null);
    const payload = this.orgForm.getRawValue();
    const editing = this.editingOrg();

    const request$ = editing
      ? this.orgService.updateOrganization(editing.id, payload)
      : this.orgService.createOrganization(payload);

    request$.subscribe({
      next: () => {
        this.saving.set(false);
        this.formModalOpen.set(false);
        this.toastService.success(
          editing ? 'Organization updated successfully.' : 'Organization registered successfully.',
        );
        this.loadOrganizations();
      },
      error: (err: HttpErrorResponse) => {
        this.saving.set(false);
        this.modalError.set(this.extractError(err, 'Failed to save organization.'));
      },
    });
  }

  toggleStatus(org: Organization): void {
    const nextStatus = org.status === 'ACTIVE' ? 'INACTIVE' : 'ACTIVE';
    this.togglingId.set(org.id);

    this.orgService.updateOrganizationStatus(org.id, nextStatus).subscribe({
      next: () => {
        this.togglingId.set(null);
        this.toastService.success(`Organization ${nextStatus.toLowerCase()}.`);
        this.loadOrganizations();
      },
      error: (err: HttpErrorResponse) => {
        this.togglingId.set(null);
        this.toastService.error(this.extractError(err, 'Failed to update organization status.'));
      },
    });
  }

  private extractError(err: HttpErrorResponse, fallback: string): string {
    const body = err.error as ApiErrorResponse | undefined;
    return body?.error?.message ?? fallback;
  }
}
