import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { AuthService } from '../../core/services/auth.service';
import { UserSummary } from '../../core/models/auth.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-profile',
  standalone: true,
  imports: [CommonModule, RouterLink, DatePipe, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>My Profile</h1>
        <p>Your authenticated account details and workspace membership</p>
      </div>
      <a routerLink="/dashboard" class="btn btn-secondary">&larr; Back to Dashboard</a>
    </div>

    @if (loading() && !profile()) {
      <div class="card card-body loading-state">
        <span class="spinner"></span>
        <p>Loading profile...</p>
      </div>
    } @else if (errorMessage() && !profile()) {
      <div class="alert alert-error">{{ errorMessage() }}</div>
    } @else if (profile(); as u) {
      <div class="profile-grid">
        <div class="card">
          <div class="card-header">
            <div class="identity-head">
              <div class="avatar-lg">{{ initials(u.full_name) }}</div>
              <div>
                <h3>{{ u.full_name }}</h3>
                <div class="muted">{{ u.email }}</div>
              </div>
            </div>
            <div class="badges">
              <app-status-badge [status]="u.role" variant="role" />
              <app-status-badge [status]="u.status" />
            </div>
          </div>
          <div class="card-body">
            <div class="detail-grid">
              <div>
                <span class="detail-label">User ID</span>
                <code>{{ u.id }}</code>
              </div>
              <div>
                <span class="detail-label">Email Address</span>
                <strong>{{ u.email }}</strong>
              </div>
              <div>
                <span class="detail-label">System Role</span>
                <span>{{ u.role.replace('_', ' ') }}</span>
              </div>
              <div>
                <span class="detail-label">Account Status</span>
                <span>{{ u.status }}</span>
              </div>
              <div>
                <span class="detail-label">Member Since</span>
                <span>{{ u.created_at | date: 'mediumDate' }}</span>
              </div>
              <div>
                <span class="detail-label">Last Updated</span>
                <span>{{ u.updated_at | date: 'medium' }}</span>
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header">
            <h3>Organization Context</h3>
          </div>
          <div class="card-body">
            @if (u.role === 'SUPER_ADMIN') {
              <p class="org-note">
                You are signed in as a <strong>Platform Super Administrator</strong>. Your account
                operates at the platform level and is not bound to a single tenant organization.
              </p>
            } @else {
              <div class="detail-stack">
                <div>
                  <span class="detail-label">Organization Name</span>
                  <strong>{{ u.organization_name || '—' }}</strong>
                </div>
                <div>
                  <span class="detail-label">Organization Code</span>
                  <code>{{ u.organization_code || '—' }}</code>
                </div>
                <div>
                  <span class="detail-label">Organization ID</span>
                  <code>{{ u.organization_id || '—' }}</code>
                </div>
              </div>
            }
          </div>
        </div>
      </div>
    }
  `,
  styles: [
    `
      .profile-grid {
        display: grid;
        grid-template-columns: 1.5fr 1fr;
        gap: 1.5rem;
        align-items: start;
      }

      .identity-head {
        display: flex;
        align-items: center;
        gap: 0.85rem;
      }

      .avatar-lg {
        width: 44px;
        height: 44px;
        border-radius: 9999px;
        background: var(--brand-primary-light);
        color: var(--brand-primary);
        border: 1px solid var(--brand-primary-border);
        font-weight: 700;
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }

      .badges {
        display: flex;
        gap: 0.45rem;
        flex-wrap: wrap;
      }

      .detail-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
        gap: 1.15rem;

        > div {
          display: flex;
          flex-direction: column;
          gap: 0.25rem;
        }
      }

      .detail-stack {
        display: flex;
        flex-direction: column;
        gap: 1rem;

        > div {
          display: flex;
          flex-direction: column;
          gap: 0.25rem;
        }
      }

      .detail-label {
        font-size: 0.76rem;
        color: var(--text-muted);
        text-transform: uppercase;
        letter-spacing: 0.04em;
        font-weight: 600;
      }

      .muted {
        font-size: 0.84rem;
        color: var(--text-muted);
      }

      .org-note {
        color: var(--text-secondary);
        font-size: 0.9rem;
      }

      @media (max-width: 900px) {
        .profile-grid {
          grid-template-columns: 1fr;
        }
      }
    `,
  ],
})
export class ProfileComponent implements OnInit {
  private readonly authService = inject(AuthService);

  readonly profile = signal<UserSummary | null>(this.authService.currentUser());
  readonly loading = signal(false);
  readonly errorMessage = signal<string | null>(null);

  ngOnInit(): void {
    this.loading.set(true);
    this.authService.fetchMe().subscribe({
      next: (res) => {
        this.profile.set(res.data);
        this.loading.set(false);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(body?.error?.message ?? 'Failed to load profile.');
      },
    });
  }

  initials(name: string): string {
    const parts = name.trim().split(/\s+/);
    if (parts.length >= 2) {
      return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
    }
    return name.slice(0, 2).toUpperCase();
  }
}
