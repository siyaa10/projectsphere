import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '../core/services/auth.service';
import { NotificationService } from '../core/services/notification.service';
import { StatusBadgeComponent } from '../shared/components/status-badge.component';

interface NavItem {
  label: string;
  route: string;
  roles: string[];
  badgeCount?: () => number;
}

@Component({
  selector: 'app-shell',
  standalone: true,
  imports: [CommonModule, RouterOutlet, RouterLink, RouterLinkActive, StatusBadgeComponent],
  template: `
    <div class="shell">
      <aside class="sidebar" [class.open]="mobileMenuOpen()">
        <div class="sidebar-brand">
          <div class="brand-logo">PS</div>
          <div>
            <div class="brand-name">ProjectSphere</div>
            <div class="brand-sub">
              {{ user()?.organization_name || 'Platform Admin' }}
            </div>
          </div>
        </div>

        <nav class="sidebar-nav">
          @for (item of visibleNavItems(); track item.route) {
            <a
              [routerLink]="item.route"
              routerLinkActive="active"
              class="nav-link"
              (click)="mobileMenuOpen.set(false)"
            >
              <span>{{ item.label }}</span>
              @if (item.badgeCount && item.badgeCount() > 0) {
                <span class="nav-badge">{{ item.badgeCount() }}</span>
              }
            </a>
          }
        </nav>

        <div class="sidebar-footer">
          @if (user(); as u) {
            <div class="user-info">
              <div class="user-name">{{ u.full_name }}</div>
              <div class="user-email">{{ u.email }}</div>
              <div class="user-role">
                <app-status-badge [status]="u.role" variant="role" />
              </div>
            </div>
          }
          <button type="button" class="btn btn-secondary btn-sm logout-btn" (click)="onLogout()">
            Sign Out
          </button>
        </div>
      </aside>

      <div class="main-area">
        <header class="topbar">
          <button
            type="button"
            class="btn btn-secondary btn-sm menu-toggle"
            (click)="mobileMenuOpen.set(!mobileMenuOpen())"
          >
            Menu
          </button>
          <div class="topbar-right">
            @if (user()?.organization_code) {
              <span class="org-pill">Org: {{ user()?.organization_code }}</span>
            }
            <a routerLink="/notifications" class="btn btn-secondary btn-sm">
              Notifications ({{ notifService.unreadCount() }})
            </a>
          </div>
        </header>

        <main class="content">
          <router-outlet />
        </main>
      </div>
    </div>
  `,
  styles: [
    `
      .shell { min-height: 100vh; display: flex; }
      .sidebar { width: 260px; background: #0f172a; color: #e2e8f0; display: flex; flex-direction: column; flex-shrink: 0; }
      .sidebar-brand { padding: 1.35rem 1.25rem; display: flex; align-items: center; gap: 0.75rem; border-bottom: 1px solid rgba(255, 255, 255, 0.08); }
      .brand-logo { width: 36px; height: 36px; border-radius: 8px; background: var(--brand-primary); color: #fff; font-weight: 700; display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
      .brand-name { font-weight: 700; font-size: 1rem; color: #fff; }
      .brand-sub { font-size: 0.75rem; color: #94a3b8; }
      .sidebar-nav { flex: 1; padding: 1rem 0.75rem; display: flex; flex-direction: column; gap: 0.25rem; }
      .nav-link {
        display: flex; align-items: center; justify-content: space-between;
        padding: 0.65rem 0.9rem; border-radius: var(--radius-sm);
        color: #cbd5e1; text-decoration: none; font-weight: 500; font-size: 0.9rem;
        transition: background 0.15s ease, color 0.15s ease;
        &:hover { background: rgba(255, 255, 255, 0.06); color: #fff; }
        &.active { background: var(--brand-primary); color: #fff; }
      }
      .nav-badge { background: #ef4444; color: #fff; font-size: 0.7rem; font-weight: 700; padding: 0.1rem 0.45rem; border-radius: 9999px; }
      .sidebar-footer { padding: 1rem 1.25rem; border-top: 1px solid rgba(255, 255, 255, 0.08); }
      .user-info { margin-bottom: 0.85rem; }
      .user-name { font-weight: 600; color: #fff; font-size: 0.875rem; }
      .user-email { font-size: 0.76rem; color: #94a3b8; margin-bottom: 0.45rem; word-break: break-all; }
      .logout-btn { width: 100%; }
      .main-area { flex: 1; display: flex; flex-direction: column; min-width: 0; }
      .topbar { height: 56px; background: var(--bg-surface); border-bottom: 1px solid var(--border-color); padding: 0 1.5rem; display: flex; align-items: center; justify-content: space-between; }
      .topbar-right { display: flex; align-items: center; gap: 0.75rem; margin-left: auto; }
      .menu-toggle { display: none; }
      .org-pill { font-size: 0.78rem; font-weight: 600; color: var(--text-secondary); background: var(--bg-subtle); padding: 0.3rem 0.65rem; border-radius: 9999px; }
      .content { flex: 1; padding: 1.75rem; max-width: 1280px; width: 100%; margin: 0 auto; }
      @media (max-width: 768px) {
        .sidebar { position: fixed; top: 0; bottom: 0; left: -260px; z-index: 900; transition: left 0.2s ease; &.open { left: 0; } }
        .menu-toggle { display: inline-flex; }
        .content { padding: 1.25rem; }
      }
    `,
  ],
})
export class AppShellComponent implements OnInit {
  private readonly authService = inject(AuthService);
  readonly notifService = inject(NotificationService);

  readonly user = this.authService.currentUser;
  readonly mobileMenuOpen = signal(false);

  private readonly navItems: NavItem[] = [
    {
      label: 'Dashboard',
      route: '/dashboard',
      roles: ['SUPER_ADMIN', 'ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
    },
    {
      label: 'Organizations',
      route: '/organizations',
      roles: ['SUPER_ADMIN'],
    },
    {
      label: 'Projects',
      route: '/projects',
      roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
    },
    {
      label: 'All Tasks',
      route: '/tasks',
      roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER'],
    },
    {
      label: 'My Tasks',
      route: '/my-tasks',
      roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
    },
    {
      label: 'Employees',
      route: '/employees',
      roles: ['ORGANIZATION_ADMIN'],
    },
    {
      label: 'Organization Profile',
      route: '/organization-profile',
      roles: ['ORGANIZATION_ADMIN'],
    },
    {
      label: 'Notifications',
      route: '/notifications',
      roles: ['SUPER_ADMIN', 'ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
      badgeCount: () => this.notifService.unreadCount(),
    },
    {
      label: 'Audit Logs',
      route: '/audit-logs',
      roles: ['SUPER_ADMIN', 'ORGANIZATION_ADMIN'],
    },
  ];

  readonly visibleNavItems = computed(() => {
    const role = this.authService.userRole();
    if (!role) return [];
    return this.navItems.filter((item) => item.roles.includes(role));
  });

  ngOnInit(): void {
    this.notifService.refreshUnreadCount();
  }

  onLogout(): void {
    this.authService.logout();
  }
}
