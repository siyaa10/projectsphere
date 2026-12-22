package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/testutil"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

func uploadMultipart(t *testing.T, router http.Handler, path, filename string, content []byte, token string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile failed: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("part.Write failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestEndToEndProjectTaskCollaborationDashboardsAndSecurity(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	// 1. Bootstrap Super Admin & register two organizations (Org A & Org B)
	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	superLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "SuperPass!123",
	})

	orgA, _ := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Apex Engineering",
		ContactEmail:  "admin@apex.test",
		AdminFullName: "Apex Init Admin",
		AdminEmail:    "init@apex.test",
	})
	orgB, _ := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Boreal Systems",
		ContactEmail:  "admin@boreal.test",
		AdminFullName: "Boreal Init Admin",
		AdminEmail:    "init@boreal.test",
	})

	// Create Org A Admin, PM, Team Member, and Org B Admin
	hash, _ := util.HashPassword("Pass!12345")
	_, _ = env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgA.ID,
		FullName:       "Apex OrgAdmin",
		Email:          "orgadmin@apex.test",
		PasswordHash:   hash,
		Role:           user.RoleORGANIZATION_ADMIN,
		Status:         user.StatusACTIVE,
	})
	pmUser, _ := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgA.ID,
		FullName:       "Paula Manager",
		Email:          "paula@apex.test",
		PasswordHash:   hash,
		Role:           user.RolePROJECT_MANAGER,
		Status:         user.StatusACTIVE,
	})
	tmUser, _ := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgA.ID,
		FullName:       "Theo Developer",
		Email:          "theo@apex.test",
		PasswordHash:   hash,
		Role:           user.RoleTEAM_MEMBER,
		Status:         user.StatusACTIVE,
	})
	_, _ = env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgB.ID,
		FullName:       "Boreal OrgAdmin",
		Email:          "orgadmin@boreal.test",
		PasswordHash:   hash,
		Role:           user.RoleORGANIZATION_ADMIN,
		Status:         user.StatusACTIVE,
	})

	orgAdminLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "orgadmin@apex.test", Password: "Pass!12345"})
	pmLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "paula@apex.test", Password: "Pass!12345"})
	tmLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "theo@apex.test", Password: "Pass!12345"})
	borealLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "orgadmin@boreal.test", Password: "Pass!12345"})

	// 2. Project Manager creates a project in Org A
	dueTomorrow := time.Now().UTC().Add(24 * time.Hour)
	w := doJSONRequest(t, env.Router, http.MethodPost, "/api/projects", dto.CreateProjectRequest{
		Name:        "Cloud Migration",
		Description: "Migrate core services to PostgreSQL",
		Priority:    "HIGH",
		Status:      "ACTIVE",
		ManagerID:   &pmUser.ID,
	}, pmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating project, got %d: %s", w.Code, w.Body.String())
	}
	var proj dto.ProjectResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &proj)

	// 3. Project Manager adds Team Member to the project (and duplicate membership is rejected)
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/projects/"+proj.ID.String()+"/members", dto.AddProjectMemberRequest{
		UserID:      tmUser.ID,
		ProjectRole: "MEMBER",
	}, pmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 adding member, got %d: %s", w.Code, w.Body.String())
	}

	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/projects/"+proj.ID.String()+"/members", dto.AddProjectMemberRequest{
		UserID:      tmUser.ID,
		ProjectRole: "MEMBER",
	}, pmLogin.AccessToken)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate membership, got %d", w.Code)
	}

	// 4. Project Manager creates & assigns a task to Team Member
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/tasks", dto.CreateTaskRequest{
		ProjectID:   proj.ID,
		Title:       "Write migration scripts",
		Description: "Prepare SQL & Ent schemas",
		AssigneeID:  &tmUser.ID,
		Priority:    "CRITICAL",
		Status:      "TODO",
		DueDate:     &dueTomorrow,
	}, pmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating task, got %d: %s", w.Code, w.Body.String())
	}
	var createdTask dto.TaskResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &createdTask)

	// 5. Team Member views My Tasks, updates status to IN_PROGRESS, posts a comment, and uploads a deliverable
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks/my", nil, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/tasks/my, got %d", w.Code)
	}

	w = doJSONRequest(t, env.Router, http.MethodPatch, "/api/tasks/"+createdTask.ID.String()+"/status", dto.UpdateTaskStatusRequest{
		Status: "IN_PROGRESS",
	}, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 updating task status, got %d: %s", w.Code, w.Body.String())
	}

	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/tasks/"+createdTask.ID.String()+"/comments", dto.CreateCommentRequest{
		Content: "Migration scripts are underway.",
	}, tmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 posting comment, got %d: %s", w.Code, w.Body.String())
	}

	w = uploadMultipart(t, env.Router, "/api/tasks/"+createdTask.ID.String()+"/attachments", "deliverable.txt", []byte("schema migration v1"), tmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 uploading attachment, got %d: %s", w.Code, w.Body.String())
	}
	var att dto.AttachmentResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &att)

	// Unsupported file extension must be rejected
	w = uploadMultipart(t, env.Router, "/api/tasks/"+createdTask.ID.String()+"/attachments", "malware.exe", []byte("bad"), tmLogin.AccessToken)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported file extension, got %d", w.Code)
	}

	// Authorized download works
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/attachments/"+att.ID.String()+"/download", nil, pmLogin.AccessToken)
	if w.Code != http.StatusOK || w.Body.String() != "schema migration v1" {
		t.Fatalf("expected 200 downloading attachment, got %d (%q)", w.Code, w.Body.String())
	}

	// 6. Notifications: Team Member received project membership + task assignment notifications
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/notifications/unread-count", nil, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on unread-count, got %d", w.Code)
	}
	var unread dto.UnreadCountResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &unread)
	if unread.UnreadCount < 2 {
		t.Fatalf("expected >= 2 unread notifications for team member, got %d", unread.UnreadCount)
	}

	w = doJSONRequest(t, env.Router, http.MethodPatch, "/api/notifications/read-all", nil, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on read-all, got %d", w.Code)
	}

	// 7. Dashboards for all 4 roles return real DB-calculated analytics
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/dashboard", nil, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/dashboard for SUPER_ADMIN, got %d: %s", w.Code, w.Body.String())
	}
	var saDash dto.DashboardResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &saDash)
	if saDash.SuperAdmin == nil || saDash.SuperAdmin.TotalOrganizations != 2 || len(saDash.SuperAdmin.RegistrationTrend) == 0 {
		t.Fatalf("unexpected SUPER_ADMIN dashboard analytics: %+v", saDash.SuperAdmin)
	}
	if saDash.OrgAdmin != nil || saDash.ProjectManager != nil || saDash.TeamMember != nil {
		t.Fatal("SUPER_ADMIN dashboard must not expose tenant-specific dashboard payloads")
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/dashboard", nil, orgAdminLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/dashboard for ORGANIZATION_ADMIN, got %d: %s", w.Code, w.Body.String())
	}
	var oaDash dto.DashboardResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &oaDash)
	if oaDash.OrgAdmin == nil || oaDash.OrgAdmin.ActiveProjects != 1 || oaDash.OrgAdmin.TaskStatusSummary["IN_PROGRESS"] != 1 || len(oaDash.OrgAdmin.ProjectProgress) != 1 {
		t.Fatalf("unexpected ORGANIZATION_ADMIN dashboard analytics: %+v", oaDash.OrgAdmin)
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/dashboard", nil, pmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/dashboard for PROJECT_MANAGER, got %d: %s", w.Code, w.Body.String())
	}
	var pmDash dto.DashboardResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &pmDash)
	if pmDash.ProjectManager == nil || pmDash.ProjectManager.ActiveProjectsCount != 1 || pmDash.ProjectManager.TaskPrioritySummary["CRITICAL"] != 1 || len(pmDash.ProjectManager.UpcomingTasks) != 1 {
		t.Fatalf("unexpected PROJECT_MANAGER dashboard analytics: %+v", pmDash.ProjectManager)
	}
	if pmDash.ProjectManager.UpcomingTasks[0].IsOverdue {
		t.Fatal("UpcomingTasks must not include overdue tasks")
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/dashboard", nil, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/dashboard for TEAM_MEMBER, got %d: %s", w.Code, w.Body.String())
	}
	var tmDash dto.DashboardResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &tmDash)
	if tmDash.TeamMember == nil || tmDash.TeamMember.MyTasksTotal != 1 || tmDash.TeamMember.PendingTasks != 1 || tmDash.TeamMember.TaskStatusSummary["IN_PROGRESS"] != 1 || tmDash.TeamMember.TaskPrioritySummary["CRITICAL"] != 1 {
		t.Fatalf("unexpected TEAM_MEMBER dashboard analytics: %+v", tmDash.TeamMember)
	}

	// 8. Audit Logs: Org Admin sees Org A logs; Team Member denied; Super Admin sees only platform logs (never Org A tenant tasks/projects)
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/audit-logs", nil, orgAdminLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for Org Admin audit logs, got %d", w.Code)
	}
	var orgAudit util.PaginatedResponse[dto.AuditLogResponse]
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &orgAudit)
	if orgAudit.Total == 0 {
		t.Fatal("expected non-empty org audit logs")
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/audit-logs", nil, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Team Member accessing audit logs, got %d", w.Code)
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/audit-logs", nil, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for Super Admin platform audit logs, got %d", w.Code)
	}
	var superAudit util.PaginatedResponse[dto.AuditLogResponse]
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &superAudit)
	for _, entry := range superAudit.Items {
		if entry.OrganizationID != nil {
			t.Fatalf("Super Admin audit logs must not expose tenant-scoped records (got org_id=%s)", entry.OrganizationID)
		}
	}

	// 9. Cross-tenant security: Org B Admin cannot view Org A project, task, comments, or download attachment
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/projects/"+proj.ID.String(), nil, borealLogin.AccessToken)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant project access, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks/"+createdTask.ID.String(), nil, borealLogin.AccessToken)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant task access, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/attachments/"+att.ID.String()+"/download", nil, borealLogin.AccessToken)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant attachment download, got %d", w.Code)
	}

	// Super Admin cannot access tenant projects or tasks
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/projects", nil, superLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Super Admin accessing /api/projects, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks", nil, superLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Super Admin accessing /api/tasks, got %d", w.Code)
	}

	// Team Member cannot create projects or delete tasks
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/projects", dto.CreateProjectRequest{
		Name: "Unauthorized Project",
	}, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Team Member creating project, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodDelete, "/api/tasks/"+createdTask.ID.String(), nil, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Team Member deleting task, got %d", w.Code)
	}
	_ = uuid.Nil
}

func TestRemovedProjectMemberAccessRevoked(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	org, err := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "NovaTech",
		ContactEmail:  "hello@novatech.test",
		AdminFullName: "Nova Admin",
		AdminEmail:    "admin@novatech.test",
	})
	if err != nil {
		t.Fatalf("failed creating org: %v", err)
	}

	hash, _ := util.HashPassword("Pass!12345")
	pmUser, _ := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &org.ID,
		FullName:       "James Wilson",
		Email:          "james@novatech.test",
		PasswordHash:   hash,
		Role:           user.RolePROJECT_MANAGER,
		Status:         user.StatusACTIVE,
	})
	tmUser, _ := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &org.ID,
		FullName:       "Michael Scott",
		Email:          "michael@novatech.test",
		PasswordHash:   hash,
		Role:           user.RoleTEAM_MEMBER,
		Status:         user.StatusACTIVE,
	})

	pmLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "james@novatech.test", Password: "Pass!12345"})
	tmLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "michael@novatech.test", Password: "Pass!12345"})

	// James creates project, adds Michael, assigns task, Michael uploads deliverable
	w := doJSONRequest(t, env.Router, http.MethodPost, "/api/projects", dto.CreateProjectRequest{
		Name:      "NovaTech Website Redesign",
		Priority:  "HIGH",
		Status:    "ACTIVE",
		ManagerID: &pmUser.ID,
	}, pmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating project, got %d", w.Code)
	}
	var proj dto.ProjectResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &proj)

	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/projects/"+proj.ID.String()+"/members", dto.AddProjectMemberRequest{
		UserID:      tmUser.ID,
		ProjectRole: "MEMBER",
	}, pmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 adding member, got %d", w.Code)
	}

	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/tasks", dto.CreateTaskRequest{
		ProjectID:  proj.ID,
		Title:      "Design Homepage",
		AssigneeID: &tmUser.ID,
		Priority:   "HIGH",
		Status:     "TODO",
	}, pmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating task, got %d", w.Code)
	}
	var taskObj dto.TaskResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &taskObj)

	w = uploadMultipart(t, env.Router, "/api/tasks/"+taskObj.ID.String()+"/attachments", "mockup.txt", []byte("homepage v1"), tmLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 uploading attachment, got %d", w.Code)
	}
	var att dto.AttachmentResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &att)

	// Confirm Michael can see the task before removal
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks/my", nil, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on My Tasks, got %d", w.Code)
	}
	var myTasks util.PaginatedResponse[dto.TaskResponse]
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &myTasks)
	if myTasks.Total != 1 {
		t.Fatalf("expected 1 task in My Tasks before removal, got %d", myTasks.Total)
	}

	// James removes Michael from the project
	w = doJSONRequest(t, env.Router, http.MethodDelete, "/api/projects/"+proj.ID.String()+"/members/"+tmUser.ID.String(), nil, pmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 removing member, got %d: %s", w.Code, w.Body.String())
	}

	// Michael must no longer see the task in My Tasks or Dashboard
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks/my", nil, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on My Tasks, got %d", w.Code)
	}
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &myTasks)
	if myTasks.Total != 0 {
		t.Fatalf("expected 0 tasks in My Tasks after removal, got %d", myTasks.Total)
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/dashboard", nil, tmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on dashboard, got %d", w.Code)
	}
	var dash dto.DashboardResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &dash)
	if dash.TeamMember == nil || dash.TeamMember.MyTasksTotal != 0 {
		t.Fatalf("expected 0 tasks on Team Member dashboard after removal, got %+v", dash.TeamMember)
	}

	// Direct API calls to task, status update, comments, and attachment download must all be 403 Forbidden
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks/"+taskObj.ID.String(), nil, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on GET task after removal, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodPatch, "/api/tasks/"+taskObj.ID.String()+"/status", dto.UpdateTaskStatusRequest{Status: "COMPLETED"}, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on PATCH task status after removal, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/tasks/"+taskObj.ID.String()+"/comments", dto.CreateCommentRequest{Content: "Sneaky comment"}, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on POST comment after removal, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks/"+taskObj.ID.String()+"/comments", nil, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on GET comments after removal, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/attachments/"+att.ID.String()+"/download", nil, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on attachment download after removal, got %d", w.Code)
	}

	// James (PM) retains full access to the historical task and attachment
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/tasks/"+taskObj.ID.String(), nil, pmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for PM accessing task after member removal, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/attachments/"+att.ID.String()+"/download", nil, pmLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for PM downloading attachment after member removal, got %d", w.Code)
	}
}
