import { Routes } from '@angular/router';
import { authGuard, guestGuard } from './core/guards/auth.guard';
import { roleGuard } from './core/guards/role.guard';
import { AppShellComponent } from './layout/app-shell.component';

export const routes: Routes = [
  {
    path: 'login',
    canActivate: [guestGuard],
    loadComponent: () =>
      import('./features/auth/login.component').then((m) => m.LoginComponent),
  },
  {
    path: 'accept-invitation',
    loadComponent: () =>
      import('./features/onboarding/accept-invitation.component').then(
        (m) => m.AcceptInvitationComponent,
      ),
  },
  {
    path: '',
    component: AppShellComponent,
    canActivate: [authGuard],
    children: [
      {
        path: 'dashboard',
        loadComponent: () =>
          import('./features/dashboard/dashboard.component').then((m) => m.DashboardComponent),
      },
      {
        path: 'profile',
        loadComponent: () =>
          import('./features/profile/profile.component').then((m) => m.ProfileComponent),
      },
      {
        path: 'organizations',
        canActivate: [roleGuard(['SUPER_ADMIN'])],
        loadComponent: () =>
          import('./features/organizations/organization-list.component').then(
            (m) => m.OrganizationListComponent,
          ),
      },
      {
        path: 'organization-profile',
        canActivate: [roleGuard(['ORGANIZATION_ADMIN'])],
        loadComponent: () =>
          import('./features/organizations/organization-profile.component').then(
            (m) => m.OrganizationProfileComponent,
          ),
      },
      {
        path: 'employees',
        canActivate: [roleGuard(['ORGANIZATION_ADMIN'])],
        loadComponent: () =>
          import('./features/users/employee-list.component').then(
            (m) => m.EmployeeListComponent,
          ),
      },
      {
        path: 'projects',
        canActivate: [roleGuard(['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () =>
          import('./features/projects/project-list.component').then(
            (m) => m.ProjectListComponent,
          ),
      },
      {
        path: 'projects/:id',
        canActivate: [roleGuard(['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () =>
          import('./features/projects/project-detail.component').then(
            (m) => m.ProjectDetailComponent,
          ),
      },
      {
        path: 'tasks',
        canActivate: [roleGuard(['ORGANIZATION_ADMIN', 'PROJECT_MANAGER'])],
        data: { mineOnly: false },
        loadComponent: () =>
          import('./features/tasks/task-list.component').then((m) => m.TaskListComponent),
      },
      {
        path: 'my-tasks',
        canActivate: [roleGuard(['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        data: { mineOnly: true },
        loadComponent: () =>
          import('./features/tasks/task-list.component').then((m) => m.TaskListComponent),
      },
      {
        path: 'tasks/:id',
        canActivate: [roleGuard(['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () =>
          import('./features/tasks/task-detail.component').then((m) => m.TaskDetailComponent),
      },
      {
        path: 'notifications',
        loadComponent: () =>
          import('./features/notifications/notification-list.component').then(
            (m) => m.NotificationListComponent,
          ),
      },
      {
        path: 'audit-logs',
        canActivate: [roleGuard(['SUPER_ADMIN', 'ORGANIZATION_ADMIN'])],
        loadComponent: () =>
          import('./features/audit/audit-log-list.component').then(
            (m) => m.AuditLogListComponent,
          ),
      },
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'dashboard',
      },
    ],
  },
  {
    path: '**',
    redirectTo: 'dashboard',
  },
];
