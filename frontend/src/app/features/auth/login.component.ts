import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { ApiErrorResponse } from '../../core/models/api-response.model';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  template: `
    <div class="auth-layout">
      <section class="auth-brand-panel">
        <div class="brand-content">
          <div class="brand-badge">
            <span class="brand-mark">PS</span>
            <span class="brand-title">ProjectSphere</span>
          </div>
          <h2>Centralized multi-tenant project &amp; resource orchestration.</h2>
          <p>
            Coordinate teams, track deliverables, enforce role-based access, and monitor real-time
            project health from one secure workspace.
          </p>
          <div class="feature-list">
            <div class="feature-item">Strict organization-level tenant isolation</div>
            <div class="feature-item">Role-tailored dashboards &amp; task workflows</div>
            <div class="feature-item">Immutable audit trail &amp; instant notifications</div>
          </div>
        </div>
      </section>

      <section class="auth-form-panel">
        <div class="login-card card">
          <div class="card-header-block">
            <div class="mobile-brand">
              <span class="brand-mark-sm">PS</span>
              <span>ProjectSphere</span>
            </div>
            <h1>Sign in to your workspace</h1>
            <p>Enter your work credentials to continue</p>
          </div>

          @if (errorMessage()) {
            <div class="alert alert-error" role="alert">
              {{ errorMessage() }}
            </div>
          }

          <form [formGroup]="loginForm" (ngSubmit)="onSubmit()" novalidate>
            <div class="form-group">
              <label class="form-label" for="email">Work Email</label>
              <input
                id="email"
                type="email"
                class="form-control"
                [class.is-invalid]="isFieldInvalid('email')"
                formControlName="email"
                placeholder="name@company.com"
                autocomplete="email"
              />
              @if (isFieldInvalid('email')) {
                <span class="form-error">Please enter a valid email address.</span>
              }
            </div>

            <div class="form-group">
              <label class="form-label" for="password">Password</label>
              <div class="password-wrap">
                <input
                  id="password"
                  [type]="showPassword() ? 'text' : 'password'"
                  class="form-control"
                  [class.is-invalid]="isFieldInvalid('password')"
                  formControlName="password"
                  placeholder="Enter your password"
                  autocomplete="current-password"
                />
                <button
                  type="button"
                  class="toggle-pw"
                  (click)="showPassword.set(!showPassword())"
                  [attr.aria-label]="showPassword() ? 'Hide password' : 'Show password'"
                >
                  {{ showPassword() ? 'Hide' : 'Show' }}
                </button>
              </div>
              @if (isFieldInvalid('password')) {
                <span class="form-error">Password is required.</span>
              }
            </div>

            <button type="submit" class="btn btn-primary submit-btn" [disabled]="loading()">
              @if (loading()) {
                <span class="spinner"></span>
                Signing in...
              } @else {
                Sign In
              }
            </button>
          </form>

          <div class="login-footer">
            <small>Access, role, and organization scope are verified server-side.</small>
          </div>
        </div>
      </section>
    </div>
  `,
  styles: [
    `
      .auth-layout {
        min-height: 100vh;
        display: grid;
        grid-template-columns: 1.05fr 1fr;
      }

      .auth-brand-panel {
        background: #0b1120;
        color: #f8fafc;
        padding: 3.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        border-right: 1px solid rgba(255, 255, 255, 0.08);
      }

      .brand-content {
        max-width: 440px;

        h2 {
          font-size: 1.85rem;
          font-weight: 700;
          letter-spacing: -0.02em;
          line-height: 1.25;
          margin-bottom: 1rem;
        }

        p {
          color: #94a3b8;
          font-size: 0.95rem;
          margin-bottom: 2rem;
        }
      }

      .brand-badge {
        display: inline-flex;
        align-items: center;
        gap: 0.75rem;
        margin-bottom: 2rem;
      }

      .brand-mark {
        width: 40px;
        height: 40px;
        border-radius: 9px;
        background: var(--brand-primary);
        color: #fff;
        font-weight: 700;
        display: inline-flex;
        align-items: center;
        justify-content: center;
      }

      .brand-title {
        font-size: 1.15rem;
        font-weight: 700;
        letter-spacing: -0.01em;
      }

      .feature-list {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
      }

      .feature-item {
        padding: 0.7rem 0.95rem;
        border-radius: var(--radius-sm);
        background: rgba(255, 255, 255, 0.04);
        border: 1px solid rgba(255, 255, 255, 0.08);
        color: #cbd5e1;
        font-size: 0.875rem;
      }

      .auth-form-panel {
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 2rem;
        background: var(--bg-app);
      }

      .login-card {
        width: 100%;
        max-width: 420px;
        padding: 2.25rem;
        box-shadow: var(--shadow-md);
      }

      .card-header-block {
        margin-bottom: 1.5rem;

        h1 {
          font-size: 1.4rem;
          font-weight: 700;
          letter-spacing: -0.02em;
        }

        p {
          margin-top: 0.25rem;
          color: var(--text-secondary);
        }
      }

      .mobile-brand {
        display: none;
        align-items: center;
        gap: 0.5rem;
        font-weight: 700;
        margin-bottom: 1rem;
      }

      .brand-mark-sm {
        width: 30px;
        height: 30px;
        border-radius: 7px;
        background: var(--brand-primary);
        color: #fff;
        font-size: 0.8rem;
        display: inline-flex;
        align-items: center;
        justify-content: center;
      }

      .password-wrap {
        position: relative;
        display: flex;
        align-items: center;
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

        &:hover {
          color: var(--text-primary);
        }
      }

      .submit-btn {
        width: 100%;
        padding: 0.7rem 1rem;
        margin-top: 0.5rem;
      }

      .login-footer {
        margin-top: 1.5rem;
        text-align: center;
        color: var(--text-muted);
      }

      @media (max-width: 900px) {
        .auth-layout {
          grid-template-columns: 1fr;
        }
        .auth-brand-panel {
          display: none;
        }
        .mobile-brand {
          display: inline-flex;
        }
      }
    `,
  ],
})
export class LoginComponent {
  private readonly fb = inject(FormBuilder);
  private readonly authService = inject(AuthService);
  private readonly toastService = inject(ToastService);
  private readonly router = inject(Router);

  readonly loading = signal(false);
  readonly showPassword = signal(false);
  readonly errorMessage = signal<string | null>(null);

  readonly loginForm = this.fb.nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required]],
  });

  isFieldInvalid(field: 'email' | 'password'): boolean {
    const control = this.loginForm.controls[field];
    return control.invalid && (control.dirty || control.touched);
  }

  onSubmit(): void {
    if (this.loginForm.invalid) {
      this.loginForm.markAllAsTouched();
      return;
    }

    this.loading.set(true);
    this.errorMessage.set(null);

    this.authService.login(this.loginForm.getRawValue()).subscribe({
      next: (res) => {
        this.loading.set(false);
        this.toastService.success(`Welcome back, ${res.data.user.full_name}`);
        const target = this.authService.getDefaultRouteForRole(res.data.user.role);
        void this.router.navigate([target]);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(
          body?.error?.message ?? 'Unable to sign in. Please verify your credentials.',
        );
      },
    });
  }
}
