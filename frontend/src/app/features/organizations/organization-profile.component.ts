import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { OrganizationService } from '../../core/services/organization.service';
import { ToastService } from '../../core/services/toast.service';
import { Organization } from '../../core/models/organization.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-organization-profile',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, DatePipe, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Organization Profile</h1>
        <p>View and update your organization's contact and profile information</p>
      </div>
    </div>

    @if (loading()) {
      <div class="card card-body loading-state">
        <span class="spinner"></span>
        <p>Loading organization profile...</p>
      </div>
    } @else if (errorMessage()) {
      <div class="alert alert-error">{{ errorMessage() }}</div>
    } @else if (organization(); as org) {
      <div class="profile-grid">
        <div class="card">
          <div class="card-header">
            <h3>Organization Metadata</h3>
            <app-status-badge [status]="org.status" />
          </div>
          <div class="card-body meta-list">
            <div><span class="meta-label">Organization Code</span><code>{{ org.code }}</code></div>
            <div><span class="meta-label">Created</span><span>{{ org.created_at | date: 'medium' }}</span></div>
            <div><span class="meta-label">Last Updated</span><span>{{ org.updated_at | date: 'medium' }}</span></div>
          </div>
        </div>

        <div class="card">
          <div class="card-header">
            <h3>Editable Details</h3>
          </div>
          <form [formGroup]="profileForm" (ngSubmit)="onSave()">
            <div class="card-body">
              @if (formError()) {
                <div class="alert alert-error">{{ formError() }}</div>
              }

              <div class="form-group">
                <label class="form-label" for="myOrgName">Organization Name *</label>
                <input id="myOrgName" type="text" class="form-control" formControlName="name" />
                @if (profileForm.controls.name.invalid && profileForm.controls.name.touched) {
                  <span class="form-error">Name is required (2-150 characters).</span>
                }
              </div>

              <div class="form-group">
                <label class="form-label" for="myOrgEmail">Contact Email *</label>
                <input
                  id="myOrgEmail"
                  type="email"
                  class="form-control"
                  formControlName="contact_email"
                />
                @if (
                  profileForm.controls.contact_email.invalid &&
                  profileForm.controls.contact_email.touched
                ) {
                  <span class="form-error">Valid contact email is required.</span>
                }
              </div>

              <div class="form-group">
                <label class="form-label" for="myOrgPhone">Contact Phone</label>
                <input
                  id="myOrgPhone"
                  type="text"
                  class="form-control"
                  formControlName="contact_phone"
                />
              </div>

              <div class="form-group">
                <label class="form-label" for="myOrgAddress">Address</label>
                <textarea
                  id="myOrgAddress"
                  rows="3"
                  class="form-control"
                  formControlName="address"
                ></textarea>
              </div>

              <button type="submit" class="btn btn-primary" [disabled]="saving()">
                {{ saving() ? 'Saving...' : 'Save Organization Profile' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    }
  `,
  styles: [
    `
      .profile-grid {
        display: grid;
        grid-template-columns: 320px 1fr;
        gap: 1.5rem;
        align-items: start;
      }

      .meta-list {
        display: flex;
        flex-direction: column;
        gap: 1rem;

        > div {
          display: flex;
          flex-direction: column;
          gap: 0.25rem;
        }
      }

      .meta-label {
        font-size: 0.78rem;
        color: var(--text-muted);
        text-transform: uppercase;
        letter-spacing: 0.04em;
      }

      @media (max-width: 900px) {
        .profile-grid {
          grid-template-columns: 1fr;
        }
      }
    `,
  ],
})
export class OrganizationProfileComponent implements OnInit {
  private readonly orgService = inject(OrganizationService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly organization = signal<Organization | null>(null);
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly errorMessage = signal<string | null>(null);
  readonly formError = signal<string | null>(null);

  readonly profileForm = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.minLength(2), Validators.maxLength(150)]],
    contact_email: ['', [Validators.required, Validators.email, Validators.maxLength(255)]],
    contact_phone: ['', [Validators.maxLength(32)]],
    address: ['', [Validators.maxLength(500)]],
  });

  ngOnInit(): void {
    this.loadProfile();
  }

  loadProfile(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    this.orgService.getMyOrganization().subscribe({
      next: (res) => {
        this.organization.set(res.data);
        this.profileForm.reset({
          name: res.data.name,
          contact_email: res.data.contact_email,
          contact_phone: res.data.contact_phone ?? '',
          address: res.data.address ?? '',
        });
        this.loading.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(body?.error?.message ?? 'Failed to load organization profile.');
      },
    });
  }

  onSave(): void {
    if (this.profileForm.invalid) {
      this.profileForm.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.formError.set(null);

    this.orgService.updateMyOrganization(this.profileForm.getRawValue()).subscribe({
      next: (res) => {
        this.saving.set(false);
        this.organization.set(res.data);
        this.toastService.success('Organization profile updated.');
      },
      error: (err: HttpErrorResponse) => {
        this.saving.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.formError.set(body?.error?.message ?? 'Failed to update organization profile.');
      },
    });
  }
}
