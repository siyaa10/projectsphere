import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { App } from './app';
import { LoginComponent } from './features/auth/login.component';
import { ProjectListComponent } from './features/projects/project-list.component';
import { TaskListComponent } from './features/tasks/task-list.component';
import { AuthService } from './core/services/auth.service';
import { ProjectService } from './core/services/project.service';

describe('ProjectSphere Frontend', () => {
  it('should create the root app component', async () => {
    await TestBed.configureTestingModule({
      imports: [App],
      providers: [provideRouter([]), provideHttpClient()],
    }).compileComponents();

    const fixture = TestBed.createComponent(App);
    expect(fixture.componentInstance).toBeTruthy();
  });

  it('should validate login form email and password requirements', async () => {
    await TestBed.configureTestingModule({
      imports: [LoginComponent],
      providers: [provideRouter([]), provideHttpClient()],
    }).compileComponents();

    const fixture = TestBed.createComponent(LoginComponent);
    const component = fixture.componentInstance;
    expect(component.loginForm.invalid).toBe(true);

    component.loginForm.setValue({ email: 'invalid-email', password: '' });
    expect(component.loginForm.controls.email.invalid).toBe(true);
    expect(component.loginForm.controls.password.invalid).toBe(true);

    component.loginForm.setValue({ email: 'admin@acme.com', password: 'Password!123' });
    expect(component.loginForm.valid).toBe(true);
  });

  it('should map all authenticated roles to /dashboard and null to /login', () => {
    TestBed.configureTestingModule({
      providers: [provideRouter([]), provideHttpClient()],
    });
    const authService = TestBed.inject(AuthService);
    expect(authService.getDefaultRouteForRole('SUPER_ADMIN')).toBe('/dashboard');
    expect(authService.getDefaultRouteForRole('ORGANIZATION_ADMIN')).toBe('/dashboard');
    expect(authService.getDefaultRouteForRole('PROJECT_MANAGER')).toBe('/dashboard');
    expect(authService.getDefaultRouteForRole('TEAM_MEMBER')).toBe('/dashboard');
    expect(authService.getDefaultRouteForRole(null)).toBe('/login');
  });

  it('should validate project creation reactive form', async () => {
    await TestBed.configureTestingModule({
      imports: [ProjectListComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const fixture = TestBed.createComponent(ProjectListComponent);
    const comp = fixture.componentInstance;
    expect(comp.projectForm.invalid).toBe(true);

    comp.projectForm.patchValue({ name: 'Cloud Migration', priority: 'HIGH', status: 'ACTIVE' });
    expect(comp.projectForm.valid).toBe(true);
  });

  it('should validate task creation reactive form', async () => {
    await TestBed.configureTestingModule({
      imports: [TaskListComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const fixture = TestBed.createComponent(TaskListComponent);
    const comp = fixture.componentInstance;
    expect(comp.taskForm.invalid).toBe(true);

    comp.taskForm.patchValue({
      project_id: '00000000-0000-0000-0000-000000000001',
      title: 'Implement API tests',
      priority: 'CRITICAL',
      status: 'TODO',
    });
    expect(comp.taskForm.valid).toBe(true);
  });

  it('should call ProjectService listProjects with pagination and filters', () => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });

    const service = TestBed.inject(ProjectService);
    const httpMock = TestBed.inject(HttpTestingController);

    service.listProjects({ search: 'Cloud', status: 'ACTIVE', page: 2, page_size: 10 }).subscribe();

    const req = httpMock.expectOne((r) => r.url.endsWith('/projects'));
    expect(req.request.method).toBe('GET');
    expect(req.request.params.get('search')).toBe('Cloud');
    expect(req.request.params.get('status')).toBe('ACTIVE');
    expect(req.request.params.get('page')).toBe('2');
    req.flush({ success: true, data: { items: [], total: 0, page: 2, page_size: 10, total_pages: 0 } });
    httpMock.verify();
  });
});
