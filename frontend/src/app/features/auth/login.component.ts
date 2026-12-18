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
    <div class="login-page">
      <div class="login-card card">
        <div class="brand-header">
          <div class="brand-mark">PS</div>
          <h1>ProjectSphere</h1>
          <p>Sign in to your organization or platform workspace</p>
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
            <input
              id="password"
              type="password"
              class="form-control"
              [class.is-invalid]="isFieldInvalid('password')"
              formControlName="password"
              placeholder="Enter your password"
              autocomplete="current-password"
            />
            @if (isFieldInvalid('password')) {
              <span class="form-error">Password is required.</span>
            }
          </div>

          <button
            type="submit"
            class="btn btn-primary submit-btn"
            [disabled]="loading()"
          >
            @if (loading()) {
              <span class="spinner"></span>
              Signing in...
            } @else {
              Sign In
            }
          </button>
        </form>

        <div class="login-footer">
          <small>Role and organization access are verified securely by the server.</small>
        </div>
      </div>
    </div>
  `,
  styles: [
    `
      .login-page {
        min-height: 100vh;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 1.5rem;
        background: linear-gradient(135deg, #eef2ff 0%, #f8fafc 55%, #f1f5f9 100%);
      }

      .login-card {
        width: 100%;
        max-width: 420px;
        padding: 2.25rem 2rem;
        box-shadow: var(--shadow-lg);
      }

      .brand-header {
        text-align: center;
        margin-bottom: 1.75rem;

        .brand-mark {
          width: 44px;
          height: 44px;
          margin: 0 auto 0.75rem;
          border-radius: 10px;
          background: var(--brand-primary);
          color: #fff;
          font-weight: 700;
          font-size: 1rem;
          display: flex;
          align-items: center;
          justify-content: center;
        }

        h1 {
          font-size: 1.4rem;
          font-weight: 700;
          color: var(--text-primary);
        }

        p {
          margin-top: 0.3rem;
          color: var(--text-secondary);
          font-size: 0.875rem;
        }
      }

      .submit-btn {
        width: 100%;
        padding: 0.68rem 1rem;
        margin-top: 0.5rem;
      }

      .login-footer {
        margin-top: 1.5rem;
        text-align: center;
        color: var(--text-muted);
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
