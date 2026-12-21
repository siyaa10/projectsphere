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
      @if (mobileMenuOpen()) {
        <div class="mobile-overlay" (click)="mobileMenuOpen.set(false)"></div>
      }

      <aside class="sidebar" [class.open]="mobileMenuOpen()">
        <div class="sidebar-brand">
          <div class="brand-logo">PS</div>
          <div class="brand-text">
            <div class="brand-name">ProjectSphere</div>
            <div class="brand-sub">
              {{ user()?.organization_name || 'Platform Administration' }}
            </div>
          </div>
        </div>

        <nav class="sidebar-nav" aria-label="Main navigation">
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
            <a
              routerLink="/profile"
              routerLinkActive="active"
              class="user-card"
              title="View My Profile"
              (click)="mobileMenuOpen.set(false)"
            >
              <div class="user-avatar">{{ initials(u.full_name) }}</div>
              <div class="user-meta">
                <div class="user-name">{{ u.full_name }}</div>
                <div class="user-email">{{ u.email }}</div>
                <div class="user-role">
                  <app-status-badge [status]="u.role" variant="role" />
                </div>
              </div>
            </a>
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
              <span class="org-pill">{{ user()?.organization_code }}</span>
            }
            <a routerLink="/notifications" class="btn btn-secondary btn-sm notif-btn">
              <span>Notifications</span>
              @if (notifService.unreadCount() > 0) {
                <span class="topbar-badge">{{ notifService.unreadCount() }}</span>
              }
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
      .shell {
        min-height: 100vh;
        display: flex;
      }

      .mobile-overlay {
        display: none;
      }

      .sidebar {
        width: 264px;
        background: var(--sidebar-bg);
        color: #e2e8f0;
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
        border-right: 1px solid var(--sidebar-border);
      }

      .sidebar-brand {
        padding: 1.3rem 1.25rem;
        display: flex;
        align-items: center;
        gap: 0.75rem;
        border-bottom: 1px solid var(--sidebar-border);
      }

      .brand-logo {
        width: 36px;
        height: 36px;
        border-radius: 8px;
        background: var(--brand-primary);
        color: #fff;
        font-weight: 700;
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }

      .brand-text {
        min-width: 0;
      }

      .brand-name {
        font-weight: 700;
        font-size: 1rem;
        color: #fff;
      }

      .brand-sub {
        font-size: 0.74rem;
        color: #94a3b8;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
      }

      .sidebar-nav {
        flex: 1;
        padding: 1rem 0.75rem;
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
      }

      .nav-link {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 0.65rem 0.9rem;
        border-radius: var(--radius-sm);
        color: #cbd5e1;
        text-decoration: none;
        font-weight: 500;
        font-size: 0.89rem;
        transition: background 0.15s ease, color 0.15s ease;

        &:hover {
          background: rgba(255, 255, 255, 0.06);
          color: #fff;
          text-decoration: none;
        }

        &.active {
          background: var(--brand-primary);
          color: #fff;
        }
      }

      .nav-badge {
        background: #ef4444;
        color: #fff;
        font-size: 0.7rem;
        font-weight: 700;
        padding: 0.1rem 0.45rem;
        border-radius: 9999px;
      }

      .sidebar-footer {
        padding: 1rem 1.15rem;
        border-top: 1px solid var(--sidebar-border);
      }

      .user-card {
        display: flex;
        align-items: flex-start;
        gap: 0.7rem;
        margin-bottom: 0.85rem;
        padding: 0.55rem 0.6rem;
        border-radius: var(--radius-sm);
        text-decoration: none;
        color: inherit;
        transition: background-color 0.15s ease;

        &:hover {
          background: rgba(255, 255, 255, 0.08);
          text-decoration: none;
        }

        &.active {
          background: rgba(79, 70, 229, 0.25);
        }
      }

      .user-avatar {
        width: 34px;
        height: 34px;
        border-radius: 9999px;
        background: rgba(79, 70, 229, 0.25);
        color: #c7d2fe;
        font-size: 0.78rem;
        font-weight: 700;
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
      }

      .user-meta {
        min-width: 0;
      }

      .user-name {
        font-weight: 600;
        color: #fff;
        font-size: 0.86rem;
      }

      .user-email {
        font-size: 0.75rem;
        color: #94a3b8;
        margin-bottom: 0.4rem;
        word-break: break-all;
      }

      .logout-btn {
        width: 100%;
        background: rgba(255, 255, 255, 0.06);
        border-color: rgba(255, 255, 255, 0.12);
        color: #f1f5f9;

        &:hover:not(:disabled) {
          background: rgba(255, 255, 255, 0.12);
        }
      }

      .main-area {
        flex: 1;
        display: flex;
        flex-direction: column;
        min-width: 0;
      }

      .topbar {
        height: 58px;
        background: var(--bg-surface);
        border-bottom: 1px solid var(--border-color);
        padding: 0 1.75rem;
        display: flex;
        align-items: center;
        justify-content: space-between;
        position: sticky;
        top: 0;
        z-index: 100;
      }

      .topbar-right {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        margin-left: auto;
      }

      .menu-toggle {
        display: none;
      }

      .org-pill {
        font-size: 0.76rem;
        font-weight: 600;
        color: var(--text-secondary);
        background: var(--bg-subtle);
        border: 1px solid var(--border-color);
        padding: 0.28rem 0.7rem;
        border-radius: 9999px;
      }

      .notif-btn {
        display: inline-flex;
        align-items: center;
        gap: 0.45rem;
      }

      .topbar-badge {
        background: var(--brand-primary);
        color: #fff;
        font-size: 0.7rem;
        font-weight: 700;
        padding: 0.08rem 0.42rem;
        border-radius: 9999px;
      }

      .content {
        flex: 1;
        padding: 1.75rem;
        max-width: 1320px;
        width: 100%;
        margin: 0 auto;
      }

      @media (max-width: 768px) {
        .mobile-overlay {
          display: block;
          position: fixed;
          inset: 0;
          background: rgba(15, 23, 42, 0.5);
          z-index: 850;
        }
        .sidebar {
          position: fixed;
          top: 0;
          bottom: 0;
          left: -264px;
          z-index: 900;
          transition: left 0.2s ease;
          &.open {
            left: 0;
          }
        }
        .menu-toggle {
          display: inline-flex;
        }
        .topbar {
          padding: 0 1rem;
        }
        .content {
          padding: 1.15rem;
        }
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

  initials(name: string): string {
    const parts = name.trim().split(/\s+/);
    if (parts.length >= 2) {
      return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
    }
    return name.slice(0, 2).toUpperCase();
  }

  onLogout(): void {
    this.authService.logout();
  }
}
