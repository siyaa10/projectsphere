import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { routes } from './app.routes';
import { authInterceptor } from './core/interceptors/auth.interceptor';
import { AuthService } from './core/services/auth.service';
import { LoginComponent } from './features/auth/login.component';
import { DashboardComponent } from './features/dashboard/dashboard.component';
import { ProjectListComponent } from './features/projects/project-list.component';
import { TaskListComponent } from './features/tasks/task-list.component';

describe('ProjectSphere End-to-End Frontend Workflows & RBAC', () => {
  beforeEach(() => {
    if (typeof localStorage !== 'undefined' && typeof localStorage.clear === 'function') {
      localStorage.clear();
    }
  });

  it('completes PM login -> dashboard -> project creation -> task creation workflow', async () => {
    await TestBed.configureTestingModule({
      imports: [LoginComponent, DashboardComponent, ProjectListComponent, TaskListComponent],
      providers: [
        provideRouter(routes),
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
      ],
    }).compileComponents();

    const router = TestBed.inject(Router);
    const httpMock = TestBed.inject(HttpTestingController);
    const authService = TestBed.inject(AuthService);

    // 1. Login as Project Manager
    const loginFixture = TestBed.createComponent(LoginComponent);
    loginFixture.componentInstance.loginForm.setValue({
      email: 'david.pm@meridian.demo',
      password: 'DemoUser!2026',
    });
    loginFixture.componentInstance.onSubmit();

    const loginReq = httpMock.expectOne((r) => r.method === 'POST' && r.url.endsWith('/auth/login'));
    loginReq.flush({
      success: true,
      data: {
        access_token: 'pm-jwt-token',
        token_type: 'Bearer',
        expires_at: new Date(Date.now() + 3600_000).toISOString(),
        user: {
          id: 'pm-1',
          organization_id: 'org-1',
          organization_name: 'Meridian Cloud Solutions',
          organization_code: 'meridian-demo',
          full_name: 'David Kim',
          email: 'david.pm@meridian.demo',
          role: 'PROJECT_MANAGER',
          status: 'ACTIVE',
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
        },
      },
    });

    expect(authService.isAuthenticated()).toBe(true);
    expect(authService.userRole()).toBe('PROJECT_MANAGER');

    // 2. Load Dashboard with Bearer token injected by authInterceptor
    const dashFixture = TestBed.createComponent(DashboardComponent);
    dashFixture.detectChanges();
    const dashReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/dashboard'));
    expect(dashReq.request.headers.get('Authorization')).toBe('Bearer pm-jwt-token');
    dashReq.flush({
      success: true,
      data: {
        role: 'PROJECT_MANAGER',
        project_manager: {
          managed_projects_count: 1,
          managed_projects: [],
          total_tasks: 2,
          assigned_tasks: 2,
          completed_tasks: 1,
          pending_tasks: 1,
          overdue_tasks: 0,
          recent_activity: [],
        },
      },
    });
    expect(dashFixture.componentInstance.data()?.project_manager?.managed_projects_count).toBe(1);

    // 3. Navigate to Projects & create a project
    const projFixture = TestBed.createComponent(ProjectListComponent);
    projFixture.detectChanges();

    const projListReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/projects'));
    projListReq.flush({
      success: true,
      data: { items: [], total: 0, page: 1, page_size: 10, total_pages: 0 },
    });
    const candReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/projects/candidates'));
    candReq.flush({ success: true, data: [] });

    projFixture.componentInstance.openCreateModal();
    projFixture.componentInstance.projectForm.patchValue({
      name: 'E2E Launch Project',
      priority: 'HIGH',
      status: 'ACTIVE',
    });
    projFixture.componentInstance.submitForm();

    const createProjReq = httpMock.expectOne((r) => r.method === 'POST' && r.url.endsWith('/projects'));
    expect(createProjReq.request.headers.get('Authorization')).toBe('Bearer pm-jwt-token');
    createProjReq.flush({
      success: true,
      data: {
        id: 'proj-99',
        organization_id: 'org-1',
        name: 'E2E Launch Project',
        priority: 'HIGH',
        status: 'ACTIVE',
        member_count: 1,
        task_count: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    });
    const reloadProjReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/projects'));
    reloadProjReq.flush({
      success: true,
      data: { items: [], total: 0, page: 1, page_size: 10, total_pages: 0 },
    });

    // 4. Create a Task
    const taskFixture = TestBed.createComponent(TaskListComponent);
    taskFixture.detectChanges();

    const taskListReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/tasks'));
    taskListReq.flush({
      success: true,
      data: { items: [], total: 0, page: 1, page_size: 10, total_pages: 0 },
    });
    const taskProjReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/projects'));
    taskProjReq.flush({
      success: true,
      data: { items: [], total: 0, page: 1, page_size: 10, total_pages: 0 },
    });

    taskFixture.componentInstance.openCreateModal();
    taskFixture.componentInstance.taskForm.patchValue({
      project_id: 'proj-99',
      title: 'Verify E2E Flow',
      priority: 'CRITICAL',
      status: 'TODO',
    });
    taskFixture.componentInstance.submitForm();

    const createTaskReq = httpMock.expectOne((r) => r.method === 'POST' && r.url.endsWith('/tasks'));
    expect(createTaskReq.request.body.title).toBe('Verify E2E Flow');
    createTaskReq.flush({ success: true, data: { id: 'task-99', title: 'Verify E2E Flow' } });

    const reloadTaskReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/tasks'));
    reloadTaskReq.flush({
      success: true,
      data: { items: [], total: 0, page: 1, page_size: 10, total_pages: 0 },
    });

    // Verify route guard blocks PM from /organizations and redirects to /dashboard
    await router.navigateByUrl('/organizations');
    expect(router.url).toBe('/dashboard');

    httpMock.verify();
  });

  it('clears session and redirects to /login on 401 Unauthorized from API', async () => {
    await TestBed.configureTestingModule({
      imports: [DashboardComponent],
      providers: [
        provideRouter(routes),
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
      ],
    }).compileComponents();

    const router = TestBed.inject(Router);
    const navSpy = vi.spyOn(router, 'navigate');
    const httpMock = TestBed.inject(HttpTestingController);
    const authService = TestBed.inject(AuthService);

    // Simulate active token via login
    authService.login({ email: 'liam.dev@meridian.demo', password: 'DemoUser!2026' }).subscribe();
    const loginReq = httpMock.expectOne((r) => r.url.endsWith('/auth/login'));
    loginReq.flush({
      success: true,
      data: {
        access_token: 'expired-or-revoked-token',
        token_type: 'Bearer',
        expires_at: new Date().toISOString(),
        user: {
          id: 'tm-1',
          organization_id: 'org-1',
          full_name: 'Liam Carter',
          email: 'liam.dev@meridian.demo',
          role: 'TEAM_MEMBER',
          status: 'ACTIVE',
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
        },
      },
    });

    const dashFixture = TestBed.createComponent(DashboardComponent);
    dashFixture.detectChanges();
    const dashReq = httpMock.expectOne((r) => r.url.endsWith('/dashboard'));
    dashReq.flush({ success: false, error: { code: 'INVALID_TOKEN', message: 'Expired' } }, { status: 401, statusText: 'Unauthorized' });

    expect(authService.isAuthenticated()).toBe(false);
    expect(navSpy).toHaveBeenCalledWith(['/login']);

    httpMock.verify();
  });
});
