import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import {
  AbstractControl,
  FormBuilder,
  ReactiveFormsModule,
  ValidationErrors,
  Validators,
} from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { InvitationService } from '../../core/services/invitation.service';
import { ToastService } from '../../core/services/toast.service';
import { ValidateInvitationResponse } from '../../core/models/invitation.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';

function passwordMatchValidator(group: AbstractControl): ValidationErrors | null {
  const pw = group.get('password')?.value as string;
  const confirm = group.get('confirmPassword')?.value as string;
  if (pw && confirm && pw !== confirm) {
    return { passwordMismatch: true };
  }
  return null;
}

@Component({
  selector: 'app-accept-invitation',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterLink, DatePipe],
  template: `
    <div class="onboarding-page">
      <div class="onboarding-card card">
        <div class="brand-header">
          <div class="brand-mark">PS</div>
          <h1>Organization Admin Setup</h1>
          <p>Complete your ProjectSphere account activation</p>
        </div>

        @if (validating()) {
          <div class="loading-state">
            <span class="spinner"></span>
            <p>Validating your invitation link...</p>
          </div>
        } @else if (validationError()) {
          <div class="alert alert-error" role="alert">
            <strong>Invitation Unavailable</strong>
            <p>{{ validationError() }}</p>
          </div>
          <div class="center-actions">
            <a routerLink="/login" class="btn btn-primary">Go to Sign In</a>
          </div>
        } @else if (activated()) {
          <div class="alert alert-success" role="status">
            <strong>Account Activated</strong>
            <p>Your password has been set. Redirecting you to the sign-in page...</p>
          </div>
          <div class="center-actions">
            <a routerLink="/login" class="btn btn-primary">Sign In Now</a>
          </div>
        } @else if (invitation(); as inv) {
          <div class="org-summary">
            <div class="summary-row">
              <span class="summary-label">Organization</span>
              <strong>{{ inv.organization_name }} (<code>{{ inv.organization_code }}</code>)</strong>
            </div>
            <div class="summary-row">
              <span class="summary-label">Administrator</span>
              <strong>{{ inv.admin_full_name }}</strong>
            </div>
            <div class="summary-row">
              <span class="summary-label">Login Email</span>
              <span>{{ inv.admin_email }}</span>
            </div>
            <div class="summary-row">
              <span class="summary-label">Expires</span>
              <span>{{ inv.expires_at | date: 'medium' }}</span>
            </div>
          </div>

          @if (submitError()) {
            <div class="alert alert-error" role="alert">{{ submitError() }}</div>
          }

          <form [formGroup]="setupForm" (ngSubmit)="onSubmit()" novalidate>
            <div class="form-group">
              <label class="form-label" for="newPassword">Create Password *</label>
              <div class="password-wrap">
                <input
                  id="newPassword"
                  [type]="showPassword() ? 'text' : 'password'"
                  class="form-control password-input"
                  [class.is-invalid]="isInvalid('password')"
                  formControlName="password"
                  placeholder="Minimum 8 chars, uppercase, lowercase &amp; number"
                  autocomplete="new-password"
                />
                <button
                  type="button"
                  class="toggle-pw"
                  tabindex="-1"
                  (click)="showPassword.set(!showPassword())"
                  [attr.aria-label]="showPassword() ? 'Hide password' : 'Show password'"
                >
                  {{ showPassword() ? 'Hide' : 'Show' }}
                </button>
              </div>
              <div class="form-feedback-slot">
                @if (isInvalid('password')) {
                  <span class="form-error">
                    Password must be 8-72 characters and include uppercase, lowercase, and a number.
                  </span>
                }
              </div>
            </div>

            <div class="form-group">
              <label class="form-label" for="confirmPassword">Confirm Password *</label>
              <div class="password-wrap">
                <input
                  id="confirmPassword"
                  [type]="showConfirmPassword() ? 'text' : 'password'"
                  class="form-control password-input"
                  [class.is-invalid]="isInvalid('confirmPassword') || (setupForm.hasError('passwordMismatch') && setupForm.controls.confirmPassword.touched)"
                  formControlName="confirmPassword"
                  placeholder="Re-enter your password"
                  autocomplete="new-password"
                />
                <button
                  type="button"
                  class="toggle-pw"
                  tabindex="-1"
                  (click)="showConfirmPassword.set(!showConfirmPassword())"
                  [attr.aria-label]="showConfirmPassword() ? 'Hide confirm password' : 'Show confirm password'"
                >
                  {{ showConfirmPassword() ? 'Hide' : 'Show' }}
                </button>
              </div>
              <div class="form-feedback-slot">
                @if (setupForm.hasError('passwordMismatch') && setupForm.controls.confirmPassword.touched) {
                  <span class="form-error">Passwords do not match.</span>
                }
              </div>
            </div>

            <button type="submit" class="btn btn-primary submit-btn" [disabled]="submitting()">
              @if (submitting()) {
                <span class="spinner"></span>
                Activating Account...
              } @else {
                Activate Account &amp; Continue
              }
            </button>
          </form>
        }
      </div>
    </div>
  `,
  styles: [
    `
      .onboarding-page {
        min-height: 100vh;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 1.5rem;
        background: radial-gradient(circle at top left, #eef2ff 0%, #f4f6f9 55%);
      }

      .onboarding-card {
        width: 100%;
        max-width: 480px;
        padding: 2.25rem;
        box-shadow: var(--shadow-lg);
      }

      .brand-header {
        text-align: center;
        margin-bottom: 1.5rem;

        .brand-mark {
          width: 46px;
          height: 46px;
          margin: 0 auto 0.85rem;
          border-radius: 10px;
          background: var(--brand-primary);
          color: #fff;
          font-weight: 700;
          font-size: 1.05rem;
          display: flex;
          align-items: center;
          justify-content: center;
        }

        h1 {
          font-size: 1.4rem;
          font-weight: 700;
        }

        p {
          margin-top: 0.3rem;
          color: var(--text-secondary);
        }
      }

      .org-summary {
        background: var(--bg-subtle);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        padding: 1rem;
        margin-bottom: 1.25rem;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
      }

      .summary-row {
        display: flex;
        justify-content: space-between;
        gap: 0.75rem;
        font-size: 0.85rem;
      }

      .summary-label {
        color: var(--text-muted);
      }

      .password-wrap {
        position: relative;
        display: flex;
        align-items: center;
      }

      .password-input {
        padding-right: 3.5rem;
      }

      .toggle-pw {
        position: absolute;
        right: 0.65rem;
        background: none;
        border: none;
        color: var(--text-muted);
        font-size: 0.78rem;
        font-weight: 600;
        cursor: pointer;
        padding: 0.2rem 0.35rem;
        z-index: 2;

        &:hover {
          color: var(--text-primary);
        }
      }

      .form-feedback-slot {
        min-height: 1.2rem;
      }

      .submit-btn {
        width: 100%;
        padding: 0.7rem 1rem;
        margin-top: 0.5rem;
      }

      .center-actions {
        display: flex;
        justify-content: center;
        margin-top: 1rem;
      }
    `,
  ],
})
export class AcceptInvitationComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly invitationService = inject(InvitationService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly validating = signal(true);
  readonly submitting = signal(false);
  readonly activated = signal(false);
  readonly showPassword = signal(false);
  readonly showConfirmPassword = signal(false);
  readonly invitation = signal<ValidateInvitationResponse | null>(null);
  readonly validationError = signal<string | null>(null);
  readonly submitError = signal<string | null>(null);

  private token = '';

  readonly setupForm = this.fb.nonNullable.group(
    {
      password: [
        '',
        [
          Validators.required,
          Validators.minLength(8),
          Validators.maxLength(72),
          Validators.pattern(/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d).+$/),
        ],
      ],
      confirmPassword: ['', [Validators.required]],
    },
    { validators: passwordMatchValidator },
  );

  ngOnInit(): void {
    this.token = this.route.snapshot.queryParamMap.get('token')?.trim() ?? '';
    if (!this.token) {
      this.validating.set(false);
      this.validationError.set('Invitation token is missing from the URL.');
      return;
    }

    this.invitationService.validateInvitation(this.token).subscribe({
      next: (res) => {
        this.invitation.set(res.data);
        this.validating.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.validating.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.validationError.set(
          body?.error?.message ?? 'This invitation link is invalid, expired, or already used.',
        );
      },
    });
  }

  isInvalid(field: 'password' | 'confirmPassword'): boolean {
    const c = this.setupForm.controls[field];
    return c.invalid && (c.dirty || c.touched);
  }

  onSubmit(): void {
    if (this.setupForm.invalid) {
      this.setupForm.markAllAsTouched();
      return;
    }

    this.submitting.set(true);
    this.submitError.set(null);

    this.invitationService
      .acceptInvitation({
        token: this.token,
        password: this.setupForm.controls.password.value,
      })
      .subscribe({
        next: () => {
          this.submitting.set(false);
          this.activated.set(true);
          this.toastService.success('Account activated! Please sign in with your new password.');
          setTimeout(() => void this.router.navigate(['/login']), 1800);
        },
        error: (err: HttpErrorResponse) => {
          this.submitting.set(false);
          const body = err.error as ApiErrorResponse | undefined;
          this.submitError.set(body?.error?.message ?? 'Failed to activate account.');
        },
      });
  }
}
