import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { AuthService } from '../../core/services/auth.service';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-workspace',
  standalone: true,
  imports: [CommonModule, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Tenant Workspace</h1>
        <p>Authenticated organization session overview</p>
      </div>
    </div>

    @if (user(); as u) {
      <div class="card">
        <div class="card-header">
          <h3>Your Account &amp; Organization Context</h3>
          <app-status-badge [status]="u.role" variant="role" />
        </div>
        <div class="card-body">
          <div class="info-grid">
            <div>
              <span class="label">Full Name</span>
              <div class="value">{{ u.full_name }}</div>
            </div>
            <div>
              <span class="label">Email</span>
              <div class="value">{{ u.email }}</div>
            </div>
            <div>
              <span class="label">Organization</span>
              <div class="value">{{ u.organization_name || '—' }}</div>
            </div>
            <div>
              <span class="label">Organization Code</span>
              <div class="value">{{ u.organization_code || '—' }}</div>
            </div>
          </div>
        </div>
      </div>
    }
  `,
  styles: [
    `
      .info-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
        gap: 1.25rem;
      }

      .label {
        font-size: 0.78rem;
        color: var(--text-muted);
        text-transform: uppercase;
        letter-spacing: 0.04em;
      }

      .value {
        margin-top: 0.25rem;
        font-weight: 600;
        color: var(--text-primary);
      }
    `,
  ],
})
export class WorkspaceComponent {
  private readonly authService = inject(AuthService);
  readonly user = this.authService.currentUser;
}
