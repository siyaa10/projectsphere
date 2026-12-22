import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { App } from './app';
import { LoginComponent } from './features/auth/login.component';
import { ProjectListComponent } from './features/projects/project-list.component';
import { TaskListComponent } from './features/tasks/task-list.component';
import { OrganizationListComponent } from './features/organizations/organization-list.component';
import { AcceptInvitationComponent } from './features/onboarding/accept-invitation.component';
import { EmployeeListComponent } from './features/users/employee-list.component';
import { ProjectDetailComponent } from './features/projects/project-detail.component';
import { ProfileComponent } from './features/profile/profile.component';
import { DonutChartComponent } from './shared/components/donut-chart.component';
import { BarChartComponent } from './shared/components/bar-chart.component';
import { TrendChartComponent } from './shared/components/trend-chart.component';
import { DashboardComponent } from './features/dashboard/dashboard.component';
import { AuthService } from './core/services/auth.service';
import { ProjectService } from './core/services/project.service';
import { InvitationService } from './core/services/invitation.service';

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

  it('should require organization and initial admin fields when registering an organization', async () => {
    await TestBed.configureTestingModule({
      imports: [OrganizationListComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const fixture = TestBed.createComponent(OrganizationListComponent);
    const comp = fixture.componentInstance;
    comp.openCreateModal();
    expect(comp.orgForm.invalid).toBe(true);

    comp.orgForm.patchValue({
      name: 'Orion Robotics',
      contact_email: 'hello@orion.test',
      admin_full_name: 'Elena Vance',
      admin_email: 'elena@orion.test',
    });
    expect(comp.orgForm.valid).toBe(true);
  });

  it('should validate invitation password strength and mismatch on AcceptInvitationComponent', async () => {
    await TestBed.configureTestingModule({
      imports: [AcceptInvitationComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const fixture = TestBed.createComponent(AcceptInvitationComponent);
    const comp = fixture.componentInstance;

    comp.setupForm.setValue({ password: 'weak', confirmPassword: 'weak' });
    expect(comp.setupForm.controls.password.invalid).toBe(true);

    comp.setupForm.setValue({ password: 'StrongPass!123', confirmPassword: 'Different!123' });
    expect(comp.setupForm.hasError('passwordMismatch')).toBe(true);

    comp.setupForm.setValue({ password: 'StrongPass!123', confirmPassword: 'StrongPass!123' });
    expect(comp.setupForm.valid).toBe(true);
  });

  it('should call InvitationService validate and accept endpoints', () => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });

    const service = TestBed.inject(InvitationService);
    const httpMock = TestBed.inject(HttpTestingController);

    service.validateInvitation('sample-token-123456').subscribe();
    const valReq = httpMock.expectOne((r) => r.url.endsWith('/invitations/validate'));
    expect(valReq.request.method).toBe('GET');
    expect(valReq.request.params.get('token')).toBe('sample-token-123456');
    valReq.flush({ success: true, data: {} });

    service.acceptInvitation({ token: 'sample-token-123456', password: 'StrongPass!123' }).subscribe();
    const accReq = httpMock.expectOne((r) => r.url.endsWith('/invitations/accept'));
    expect(accReq.request.method).toBe('POST');
    accReq.flush({ success: true, data: {} });

    httpMock.verify();
  });

  it('should reset search and filters when clearing EmployeeListComponent filters', async () => {
    await TestBed.configureTestingModule({
      imports: [EmployeeListComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const httpMock = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(EmployeeListComponent);
    const comp = fixture.componentInstance;

    comp.searchTerm = 'Michael';
    comp.roleFilter = 'TEAM_MEMBER';
    comp.statusFilter = 'ACTIVE';

    comp.clearFilters();

    expect(comp.searchTerm).toBe('');
    expect(comp.roleFilter).toBe('');
    expect(comp.statusFilter).toBe('');

    const req = httpMock.expectOne((r) => r.url.endsWith('/users'));
    expect(req.request.params.keys().length).toBe(0);
    req.flush({ success: true, data: [] });
    httpMock.verify();
  });

  it('should require confirmation before removing a project member', async () => {
    await TestBed.configureTestingModule({
      imports: [ProjectDetailComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const httpMock = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(ProjectDetailComponent);
    const comp = fixture.componentInstance;

    const member = {
      id: 'm1',
      project_id: 'p1',
      user_id: 'u1',
      full_name: 'Michael Scott',
      email: 'michael@novatech.test',
      user_role: 'TEAM_MEMBER',
      project_role: 'MEMBER' as const,
      created_at: new Date().toISOString(),
    };

    comp.removeMember(member);
    expect(comp.confirmRemoveTarget()?.user_id).toBe('u1');
    httpMock.expectNone((r) => r.method === 'DELETE');

    comp.confirmRemoveMember();
    expect(comp.confirmRemoveTarget()).toBeNull();
    const delReq = httpMock.expectOne((r) => r.method === 'DELETE' && r.url.endsWith('/members/u1'));
    delReq.flush({ success: true, data: null });
    const listReq = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/members'));
    listReq.flush({ success: true, data: [] });
    httpMock.verify();
  });

  it('should load authenticated user profile in ProfileComponent', async () => {
    await TestBed.configureTestingModule({
      imports: [ProfileComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const httpMock = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(ProfileComponent);
    fixture.detectChanges();

    const req = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/auth/me'));
    req.flush({
      success: true,
      data: {
        id: 'u-1',
        organization_id: 'o-1',
        organization_name: 'Meridian Cloud Solutions',
        organization_code: 'meridian-demo',
        full_name: 'Rachel Green',
        email: 'rachel.admin@meridian.demo',
        role: 'ORGANIZATION_ADMIN',
        status: 'ACTIVE',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    });

    expect(fixture.componentInstance.profile()?.full_name).toBe('Rachel Green');
    expect(fixture.componentInstance.profile()?.organization_code).toBe('meridian-demo');
    httpMock.verify();
  });

  it('should render DonutChartComponent, BarChartComponent, and TrendChartComponent for populated and empty datasets', async () => {
    await TestBed.configureTestingModule({
      imports: [DonutChartComponent, BarChartComponent, TrendChartComponent],
    }).compileComponents();

    const donutFixture = TestBed.createComponent(DonutChartComponent);
    donutFixture.componentRef.setInput('segments', [
      { label: 'Active', value: 3, color: '#059669' },
      { label: 'Inactive', value: 1, color: '#dc2626' },
    ]);
    donutFixture.detectChanges();
    expect(donutFixture.componentInstance.total()).toBe(4);
    expect(donutFixture.componentInstance.arcs().length).toBe(2);

    const emptyDonut = TestBed.createComponent(DonutChartComponent);
    emptyDonut.componentRef.setInput('segments', [{ label: 'Active', value: 0, color: '#059669' }]);
    emptyDonut.detectChanges();
    expect(emptyDonut.nativeElement.textContent).toContain('No records available yet.');

    const barFixture = TestBed.createComponent(BarChartComponent);
    barFixture.componentRef.setInput('items', [
      { label: 'High', value: 4, color: '#d97706' },
      { label: 'Low', value: 2, color: '#64748b' },
    ]);
    barFixture.detectChanges();
    expect(barFixture.componentInstance.total()).toBe(6);

    const trendFixture = TestBed.createComponent(TrendChartComponent);
    trendFixture.componentRef.setInput('points', [
      { month: '2026-11', count: 2 },
      { month: '2026-12', count: 5 },
    ]);
    trendFixture.detectChanges();
    expect(trendFixture.componentInstance.plotted().length).toBe(2);
  });

  it('should compute chart segments in DashboardComponent for Super Admin data', async () => {
    await TestBed.configureTestingModule({
      imports: [DashboardComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    const httpMock = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(DashboardComponent);
    fixture.detectChanges();

    const req = httpMock.expectOne((r) => r.method === 'GET' && r.url.endsWith('/dashboard'));
    req.flush({
      success: true,
      data: {
        role: 'SUPER_ADMIN',
        super_admin: {
          total_organizations: 5,
          active_organizations: 4,
          inactive_organizations: 1,
          registration_trend: [{ month: '2026-12', count: 5 }],
          recent_organizations: [],
          recent_platform_activity: [],
        },
      },
    });

    expect(fixture.componentInstance.superOrgStatusSegments()).toEqual([
      { label: 'Active', value: 4, color: '#059669' },
      { label: 'Inactive', value: 1, color: '#dc2626' },
    ]);
    httpMock.verify();
  });
});
