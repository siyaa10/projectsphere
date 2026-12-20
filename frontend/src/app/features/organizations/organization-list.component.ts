import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { OrganizationService } from '../../core/services/organization.service';
import { ToastService } from '../../core/services/toast.service';
import {
  Organization,
  OrganizationRegistrationResponse,
} from '../../core/models/organization.model';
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
        <p>Register tenant organizations, provision initial admins, and manage platform access</p>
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
            placeholder="Search by name, code, or contact email..."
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
                  <th>Organization</th>
                  <th>Code</th>
                  <th>Contact Email</th>
                  <th>Status</th>
                  <th>Registered</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                @for (org of organizations(); track org.id) {
                  <tr>
                    <td>
                      <strong>{{ org.name }}</strong>
                      @if (org.contact_phone) {
                        <div class="sub-cell">{{ org.contact_phone }}</div>
                      }
                    </td>
                    <td><code>{{ org.code }}</code></td>
                    <td>{{ org.contact_email }}</td>
                    <td><app-status-badge [status]="org.status" /></td>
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
            <h3>{{ editingOrg() ? 'Edit Organization' : 'Register Organization & Initial Admin' }}</h3>
            <button type="button" class="btn btn-secondary btn-sm" (click)="closeFormModal()">
              Close
            </button>
          </div>
          <form [formGroup]="orgForm" (ngSubmit)="submitForm()">
            <div class="modal-body">
              @if (modalError()) {
                <div class="alert alert-error">{{ modalError() }}</div>
              }

              <div class="form-section-title">Organization Details</div>

              <div class="form-group">
                <label class="form-label" for="orgName">Organization Name *</label>
                <input
                  id="orgName"
                  type="text"
                  class="form-control"
                  [class.is-invalid]="orgForm.controls.name.invalid && orgForm.controls.name.touched"
                  formControlName="name"
                  placeholder="Acme Corporation"
                />
                @if (orgForm.controls.name.invalid && orgForm.controls.name.touched) {
                  <span class="form-error">Organization name is required (2-150 characters).</span>
                }
              </div>

              <div class="two-col">
                <div class="form-group">
                  <label class="form-label" for="orgEmail">Organization Contact Email *</label>
                  <input
                    id="orgEmail"
                    type="email"
                    class="form-control"
                    [class.is-invalid]="
                      orgForm.controls.contact_email.invalid &&
                      orgForm.controls.contact_email.touched
                    "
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
              </div>

              <div class="form-group">
                <label class="form-label" for="orgAddress">Business Address</label>
                <textarea
                  id="orgAddress"
                  rows="2"
                  class="form-control"
                  formControlName="address"
                  placeholder="100 Main St, Suite 400"
                ></textarea>
              </div>

              @if (!editingOrg()) {
                <div class="form-section-title">Initial Organization Administrator</div>
                <p class="form-hint admin-hint">
                  An isolated ORGANIZATION_ADMIN account and 24-hour onboarding invitation will be
                  provisioned transactionally.
                </p>

                <div class="two-col">
                  <div class="form-group">
                    <label class="form-label" for="adminFullName">Admin Full Name *</label>
                    <input
                      id="adminFullName"
                      type="text"
                      class="form-control"
                      [class.is-invalid]="
                        orgForm.controls.admin_full_name.invalid &&
                        orgForm.controls.admin_full_name.touched
                      "
                      formControlName="admin_full_name"
                      placeholder="Elena Vance"
                    />
                    @if (
                      orgForm.controls.admin_full_name.invalid &&
                      orgForm.controls.admin_full_name.touched
                    ) {
                      <span class="form-error">Admin full name is required.</span>
                    }
                  </div>

                  <div class="form-group">
                    <label class="form-label" for="adminEmail">Admin Login Email *</label>
                    <input
                      id="adminEmail"
                      type="email"
                      class="form-control"
                      [class.is-invalid]="
                        orgForm.controls.admin_email.invalid &&
                        orgForm.controls.admin_email.touched
                      "
                      formControlName="admin_email"
                      placeholder="elena@acme.com"
                    />
                    @if (
                      orgForm.controls.admin_email.invalid && orgForm.controls.admin_email.touched
                    ) {
                      <span class="form-error">Valid admin login email is required.</span>
                    }
                  </div>
                </div>
              }
            </div>
            <div class="modal-footer">
              <button type="button" class="btn btn-secondary" (click)="closeFormModal()">
                Cancel
              </button>
              <button type="submit" class="btn btn-primary" [disabled]="saving()">
                {{
                  saving()
                    ? 'Provisioning...'
                    : editingOrg()
                      ? 'Save Changes'
                      : 'Register & Invite Admin'
                }}
              </button>
            </div>
          </form>
        </div>
      </div>
    }

    <!-- Onboarding Provisioned Result Modal -->
    @if (provisionedResult(); as reg) {
      <div class="modal-backdrop" (click)="closeProvisionedModal()">
        <div class="modal-dialog" (click)="$event.stopPropagation()">
          <div class="modal-header">
            <div class="modal-title-row">
              <span class="success-icon" aria-hidden="true">&#10003;</span>
              <h3>Organization Admin Invitation Created</h3>
            </div>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              (click)="closeProvisionedModal()"
            >
              Close
            </button>
          </div>
          <div class="modal-body">
            <div class="alert alert-success">
              <strong>The invitation for the administrator has been successfully generated.</strong>
              <div class="invite-subtext">
                Organization <strong>{{ reg.name }}</strong> (<code>{{ reg.code }}</code>) is now
                registered.
              </div>
            </div>

            <div class="detail-list">
              <div>
                <span class="detail-label">Administrator</span>
                <strong>{{ reg.onboarding.admin_full_name }}</strong>
              </div>
              <div>
                <span class="detail-label">Login Email</span>
                <span>{{ reg.onboarding.admin_email }}</span>
              </div>
              <div>
                <span class="detail-label">Account Status</span>
                <app-status-badge [status]="reg.onboarding.admin_status" />
              </div>
            </div>

            <div class="expiry-banner">
              This invitation expires in 24 hours ({{ reg.onboarding.expires_at | date: 'medium' }}).
            </div>

            @if (reg.onboarding.dev_invitation_path) {
              <div class="dev-link-box">
                <label class="form-label">
                  Share this secure invitation link with the administrator to complete account setup.
                </label>
                <div class="link-row">
                  <input
                    type="text"
                    readonly
                    class="form-control"
                    [value]="buildFullInviteUrl(reg.onboarding.dev_invitation_path)"
                  />
                  <button
                    type="button"
                    class="btn btn-primary"
                    (click)="copyInviteUrl(reg.onboarding.dev_invitation_path)"
                  >
                    Copy Invitation Link
                  </button>
                </div>
                @if (copiedInvite()) {
                  <span class="copied-confirm" role="status">Invitation link copied.</span>
                }
                <a
                  [href]="reg.onboarding.dev_invitation_path"
                  target="_blank"
                  class="btn btn-secondary btn-sm open-invite-btn"
                >
                  Open Password Setup Page
                </a>
              </div>
            }
          </div>
          <div class="modal-footer">
            <button
              type="button"
              class="btn btn-primary"
              (click)="closeProvisionedModal()"
            >
              Done
            </button>
          </div>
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
      .sub-cell {
        font-size: 0.78rem;
        color: var(--text-muted);
      }

      .actions-cell {
        display: flex;
        gap: 0.4rem;
        flex-wrap: wrap;
      }

      .two-col {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 0.75rem;
      }

      .admin-hint {
        margin-bottom: 0.85rem;
      }

      .detail-list {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        margin-bottom: 1rem;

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

      .invite-subtext {
        margin-top: 0.25rem;
        font-size: 0.84rem;
      }

      .modal-title-row {
        display: flex;
        align-items: center;
        gap: 0.6rem;
      }

      .success-icon {
        width: 24px;
        height: 24px;
        border-radius: 9999px;
        background: var(--success-bg);
        color: var(--success-text);
        border: 1px solid var(--success-border);
        display: inline-flex;
        align-items: center;
        justify-content: center;
        font-weight: 700;
        font-size: 0.85rem;
      }

      .expiry-banner {
        font-size: 0.84rem;
        color: var(--warning-text);
        background: var(--warning-bg);
        border: 1px solid var(--warning-border);
        border-radius: var(--radius-sm);
        padding: 0.6rem 0.85rem;
        margin-bottom: 1rem;
        font-weight: 500;
      }

      .copied-confirm {
        font-size: 0.8rem;
        color: var(--success-text);
        font-weight: 600;
      }

      .dev-link-box {
        background: var(--bg-subtle);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        padding: 0.9rem;
        display: flex;
        flex-direction: column;
        gap: 0.6rem;
      }

      .link-row {
        display: flex;
        gap: 0.5rem;
      }

      .open-invite-btn {
        align-self: flex-start;
      }

      @media (max-width: 600px) {
        .two-col {
          grid-template-columns: 1fr;
        }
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
  readonly provisionedResult = signal<OrganizationRegistrationResponse | null>(null);
  readonly copiedInvite = signal(false);

  searchTerm = '';
  statusFilter = '';

  readonly orgForm = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    contact_email: ['', [Validators.required, Validators.email, Validators.maxLength(255)]],
    contact_phone: ['', [Validators.maxLength(32)]],
    address: ['', [Validators.maxLength(500)]],
    admin_full_name: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    admin_email: ['', [Validators.required, Validators.email, Validators.maxLength(255)]],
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
    this.orgForm.controls.admin_full_name.setValidators([
      Validators.required,
      Validators.minLength(2),
      Validators.maxLength(150),
    ]);
    this.orgForm.controls.admin_email.setValidators([
      Validators.required,
      Validators.email,
      Validators.maxLength(255),
    ]);
    this.orgForm.controls.admin_full_name.updateValueAndValidity();
    this.orgForm.controls.admin_email.updateValueAndValidity();
    this.orgForm.reset({
      name: '',
      contact_email: '',
      contact_phone: '',
      address: '',
      admin_full_name: '',
      admin_email: '',
    });
    this.formModalOpen.set(true);
  }

  openEditModal(org: Organization): void {
    this.editingOrg.set(org);
    this.modalError.set(null);
    this.orgForm.controls.admin_full_name.clearValidators();
    this.orgForm.controls.admin_email.clearValidators();
    this.orgForm.controls.admin_full_name.updateValueAndValidity();
    this.orgForm.controls.admin_email.updateValueAndValidity();
    this.orgForm.reset({
      name: org.name,
      contact_email: org.contact_email,
      contact_phone: org.contact_phone ?? '',
      address: org.address ?? '',
      admin_full_name: '',
      admin_email: '',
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
    const val = this.orgForm.getRawValue();
    const editing = this.editingOrg();

    if (editing) {
      this.orgService
        .updateOrganization(editing.id, {
          name: val.name,
          contact_email: val.contact_email,
          contact_phone: val.contact_phone,
          address: val.address,
        })
        .subscribe({
          next: () => {
            this.saving.set(false);
            this.formModalOpen.set(false);
            this.toastService.success('Organization updated successfully.');
            this.loadOrganizations();
          },
          error: (err: HttpErrorResponse) => {
            this.saving.set(false);
            this.modalError.set(this.extractError(err, 'Failed to update organization.'));
          },
        });
      return;
    }

    this.orgService.createOrganization(val).subscribe({
      next: (res) => {
        this.saving.set(false);
        this.formModalOpen.set(false);
        this.copiedInvite.set(false);
        this.toastService.success('Organization registered and administrator invitation created.');
        this.provisionedResult.set(res.data);
        this.loadOrganizations();
      },
      error: (err: HttpErrorResponse) => {
        this.saving.set(false);
        this.modalError.set(this.extractError(err, 'Failed to register organization.'));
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

  buildFullInviteUrl(path: string): string {
    if (typeof window !== 'undefined') {
      return window.location.origin + path;
    }
    return path;
  }

  closeProvisionedModal(): void {
    this.provisionedResult.set(null);
    this.copiedInvite.set(false);
  }

  copyInviteUrl(path: string): void {
    const fullUrl = this.buildFullInviteUrl(path);
    if (typeof navigator !== 'undefined' && navigator.clipboard) {
      void navigator.clipboard.writeText(fullUrl);
      this.copiedInvite.set(true);
      this.toastService.success('Invitation link copied.');
    }
  }

  private extractError(err: HttpErrorResponse, fallback: string): string {
    const body = err.error as ApiErrorResponse | undefined;
    return body?.error?.message ?? fallback;
  }
}
