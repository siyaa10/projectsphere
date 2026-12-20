package service

import (
	"context"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/auditlog"
	"github.com/aurex/projectsphere/backend/ent/notification"
	"github.com/aurex/projectsphere/backend/ent/organization"
	"github.com/aurex/projectsphere/backend/ent/project"
	"github.com/aurex/projectsphere/backend/ent/projectmember"
	"github.com/aurex/projectsphere/backend/ent/task"
	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// DashboardService computes real database-backed statistics per role and tenant.
type DashboardService interface {
	GetDashboard(ctx context.Context) (*dto.DashboardResponse, error)
}

type dashboardService struct {
	client *ent.Client
}

// NewDashboardService creates a DashboardService.
func NewDashboardService(client *ent.Client) DashboardService {
	return &dashboardService{client: client}
}

func (s *dashboardService) GetDashboard(ctx context.Context) (*dto.DashboardResponse, error) {
	tc, ok := util.TenantFromContext(ctx)
	if !ok {
		return nil, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}

	switch tc.Role {
	case util.RoleSuperAdmin:
		data, err := s.buildSuperAdminDashboard(ctx)
		if err != nil {
			return nil, err
		}
		return &dto.DashboardResponse{Role: tc.Role, SuperAdmin: data}, nil

	case util.RoleOrganizationAdmin:
		orgID, err := util.RequireTenantOrganizationID(ctx)
		if err != nil {
			return nil, err
		}
		data, err := s.buildOrgAdminDashboard(ctx, orgID)
		if err != nil {
			return nil, err
		}
		return &dto.DashboardResponse{Role: tc.Role, OrgAdmin: data}, nil

	case util.RoleProjectManager:
		orgID, err := util.RequireTenantOrganizationID(ctx)
		if err != nil {
			return nil, err
		}
		data, err := s.buildProjectManagerDashboard(ctx, orgID, tc.UserID)
		if err != nil {
			return nil, err
		}
		return &dto.DashboardResponse{Role: tc.Role, ProjectManager: data}, nil

	case util.RoleTeamMember:
		orgID, err := util.RequireTenantOrganizationID(ctx)
		if err != nil {
			return nil, err
		}
		data, err := s.buildTeamMemberDashboard(ctx, orgID, tc.UserID)
		if err != nil {
			return nil, err
		}
		return &dto.DashboardResponse{Role: tc.Role, TeamMember: data}, nil

	default:
		return nil, util.NewForbiddenError("FORBIDDEN", "Unsupported role")
	}
}

func (s *dashboardService) buildSuperAdminDashboard(ctx context.Context) (*dto.SuperAdminDashboard, error) {
	totalOrgs, err := s.client.Organization.Query().Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	activeOrgs, err := s.client.Organization.Query().Where(organization.StatusEQ(organization.StatusACTIVE)).Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	inactiveOrgs, err := s.client.Organization.Query().Where(organization.StatusEQ(organization.StatusINACTIVE)).Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	recentOrgs, err := s.client.Organization.Query().Order(ent.Desc(organization.FieldCreatedAt)).Limit(5).All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	orgList := make([]dto.OrganizationResponse, 0, len(recentOrgs))
	for _, o := range recentOrgs {
		orgList = append(orgList, toOrganizationResponse(o))
	}

	platformLogs, err := s.client.AuditLog.Query().
		Where(auditlog.OrganizationIDIsNil()).
		WithActor().
		Order(ent.Desc(auditlog.FieldCreatedAt)).
		Limit(10).
		All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	logList := make([]dto.AuditLogResponse, 0, len(platformLogs))
	for _, l := range platformLogs {
		logList = append(logList, toAuditLogResponse(l))
	}

	return &dto.SuperAdminDashboard{
		TotalOrganizations:     totalOrgs,
		ActiveOrganizations:    activeOrgs,
		InactiveOrganizations:  inactiveOrgs,
		RecentOrganizations:    orgList,
		RecentPlatformActivity: logList,
	}, nil
}

func (s *dashboardService) buildOrgAdminDashboard(ctx context.Context, orgID uuid.UUID) (*dto.OrgAdminDashboard, error) {
	now := time.Now().UTC()

	totalEmp, err := s.client.User.Query().Where(user.OrganizationIDEQ(orgID)).Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	activeEmp, err := s.client.User.Query().Where(user.OrganizationIDEQ(orgID), user.StatusEQ(user.StatusACTIVE)).Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	inactiveEmp := totalEmp - activeEmp

	projects, err := s.client.Project.Query().Where(project.OrganizationIDEQ(orgID)).All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	statusSummary := map[string]int{
		"PLANNING":  0,
		"ACTIVE":    0,
		"ON_HOLD":   0,
		"COMPLETED": 0,
		"ARCHIVED":  0,
	}
	for _, p := range projects {
		statusSummary[string(p.Status)]++
	}

	totalTasks, err := s.client.Task.Query().Where(task.OrganizationIDEQ(orgID)).Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	completedTasks, err := s.client.Task.Query().Where(task.OrganizationIDEQ(orgID), task.StatusEQ(task.StatusCOMPLETED)).Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	overdueTasks, err := s.client.Task.Query().Where(
		task.OrganizationIDEQ(orgID),
		task.StatusNEQ(task.StatusCOMPLETED),
		task.DueDateLT(now),
	).Count(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	logs, err := s.client.AuditLog.Query().
		Where(auditlog.OrganizationIDEQ(orgID)).
		WithActor().
		Order(ent.Desc(auditlog.FieldCreatedAt)).
		Limit(10).
		All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	logList := make([]dto.AuditLogResponse, 0, len(logs))
	for _, l := range logs {
		logList = append(logList, toAuditLogResponse(l))
	}

	return &dto.OrgAdminDashboard{
		TotalEmployees:       totalEmp,
		ActiveEmployees:      activeEmp,
		InactiveEmployees:    inactiveEmp,
		TotalProjects:        len(projects),
		ProjectStatusSummary: statusSummary,
		TotalTasks:           totalTasks,
		CompletedTasks:       completedTasks,
		PendingTasks:         totalTasks - completedTasks,
		OverdueTasks:         overdueTasks,
		RecentActivity:       logList,
	}, nil
}

func (s *dashboardService) buildProjectManagerDashboard(ctx context.Context, orgID, managerID uuid.UUID) (*dto.ProjectManagerDashboard, error) {
	now := time.Now().UTC()

	projects, err := s.client.Project.Query().
		Where(
			project.OrganizationIDEQ(orgID),
			project.Or(
				project.ManagerIDEQ(managerID),
				project.HasMembersWith(projectmember.UserIDEQ(managerID)),
			),
		).
		WithTasks().
		Order(ent.Desc(project.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	var (
		progressItems  = make([]dto.ProjectProgressItem, 0, len(projects))
		totalTasks     int
		assignedTasks  int
		completedTasks int
		overdueTasks   int
	)

	for _, p := range projects {
		pTotal := len(p.Edges.Tasks)
		pCompleted := 0
		for _, t := range p.Edges.Tasks {
			totalTasks++
			if t.AssigneeID != nil {
				assignedTasks++
			}
			if t.Status == task.StatusCOMPLETED {
				completedTasks++
				pCompleted++
			} else if t.DueDate != nil && t.DueDate.Before(now) {
				overdueTasks++
			}
		}
		pct := 0
		if pTotal > 0 {
			pct = (pCompleted * 100) / pTotal
		}
		progressItems = append(progressItems, dto.ProjectProgressItem{
			ID:              p.ID,
			Name:            p.Name,
			Status:          string(p.Status),
			Priority:        string(p.Priority),
			TotalTasks:      pTotal,
			CompletedTasks:  pCompleted,
			ProgressPercent: pct,
		})
	}

	logs, err := s.client.AuditLog.Query().
		Where(
			auditlog.OrganizationIDEQ(orgID),
			auditlog.EntityTypeIn("PROJECT", "TASK", "TASK_COMMENT", "ATTACHMENT"),
		).
		WithActor().
		Order(ent.Desc(auditlog.FieldCreatedAt)).
		Limit(10).
		All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	logList := make([]dto.AuditLogResponse, 0, len(logs))
	for _, l := range logs {
		logList = append(logList, toAuditLogResponse(l))
	}

	return &dto.ProjectManagerDashboard{
		ManagedProjectsCount: len(projects),
		ManagedProjects:      progressItems,
		TotalTasks:           totalTasks,
		AssignedTasks:        assignedTasks,
		CompletedTasks:       completedTasks,
		PendingTasks:         totalTasks - completedTasks,
		OverdueTasks:         overdueTasks,
		RecentActivity:       logList,
	}, nil
}

func (s *dashboardService) buildTeamMemberDashboard(ctx context.Context, orgID, userID uuid.UUID) (*dto.TeamMemberDashboard, error) {
	now := time.Now().UTC()
	soon := now.Add(48 * time.Hour)

	tasks, err := s.client.Task.Query().
		Where(
			task.OrganizationIDEQ(orgID),
			task.AssigneeIDEQ(userID),
			task.HasProjectWith(
				project.Or(
					project.ManagerIDEQ(userID),
					project.HasMembersWith(projectmember.UserIDEQ(userID)),
				),
			),
		).
		WithProject().
		WithAssignee().
		WithCreator().
		Order(ent.Asc(task.FieldDueDate)).
		All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	var (
		inProgress int
		completed  int
		overdue    int
		dueSoon    int
		taskDTOs   = make([]dto.TaskResponse, 0, len(tasks))
	)
	for i, t := range tasks {
		if t.Status == task.StatusIN_PROGRESS {
			inProgress++
		}
		if t.Status == task.StatusCOMPLETED {
			completed++
		} else if t.DueDate != nil {
			if t.DueDate.Before(now) {
				overdue++
			} else if t.DueDate.Before(soon) {
				dueSoon++
			}
		}
		if i < 10 {
			taskDTOs = append(taskDTOs, toTaskResponse(t))
		}
	}

	projects, err := s.client.Project.Query().
		Where(
			project.OrganizationIDEQ(orgID),
			project.HasMembersWith(projectmember.UserIDEQ(userID)),
		).
		WithManager().
		All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	projectDTOs := make([]dto.ProjectResponse, 0, len(projects))
	for _, p := range projects {
		projectDTOs = append(projectDTOs, toProjectResponse(p))
	}

	notifs, err := s.client.Notification.Query().
		Where(notification.UserIDEQ(userID)).
		Order(ent.Desc(notification.FieldCreatedAt)).
		Limit(5).
		All(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	notifDTOs := make([]dto.NotificationResponse, 0, len(notifs))
	for _, n := range notifs {
		notifDTOs = append(notifDTOs, toNotificationResponse(n))
	}

	return &dto.TeamMemberDashboard{
		MyTasksTotal:        len(tasks),
		InProgressTasks:     inProgress,
		CompletedTasks:      completed,
		OverdueTasks:        overdue,
		DueSoonTasks:        dueSoon,
		MyTasks:             taskDTOs,
		MyProjects:          projectDTOs,
		RecentNotifications: notifDTOs,
	}, nil
}
