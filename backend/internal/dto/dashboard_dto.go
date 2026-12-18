package dto

import "github.com/google/uuid"

// ProjectProgressItem summarizes a project's completion progress for dashboards.
type ProjectProgressItem struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Status          string    `json:"status"`
	Priority        string    `json:"priority"`
	TotalTasks      int       `json:"total_tasks"`
	CompletedTasks  int       `json:"completed_tasks"`
	ProgressPercent int       `json:"progress_percent"`
}

// SuperAdminDashboard holds platform-level statistics.
type SuperAdminDashboard struct {
	TotalOrganizations     int                    `json:"total_organizations"`
	ActiveOrganizations    int                    `json:"active_organizations"`
	InactiveOrganizations  int                    `json:"inactive_organizations"`
	RecentOrganizations    []OrganizationResponse `json:"recent_organizations"`
	RecentPlatformActivity []AuditLogResponse     `json:"recent_platform_activity"`
}

// OrgAdminDashboard holds organization-wide statistics.
type OrgAdminDashboard struct {
	TotalEmployees       int                `json:"total_employees"`
	ActiveEmployees      int                `json:"active_employees"`
	InactiveEmployees    int                `json:"inactive_employees"`
	TotalProjects        int                `json:"total_projects"`
	ProjectStatusSummary map[string]int     `json:"project_status_summary"`
	TotalTasks           int                `json:"total_tasks"`
	CompletedTasks       int                `json:"completed_tasks"`
	PendingTasks         int                `json:"pending_tasks"`
	OverdueTasks         int                `json:"overdue_tasks"`
	RecentActivity       []AuditLogResponse `json:"recent_activity"`
}

// ProjectManagerDashboard holds manager-scoped project and task statistics.
type ProjectManagerDashboard struct {
	ManagedProjectsCount int                   `json:"managed_projects_count"`
	ManagedProjects      []ProjectProgressItem `json:"managed_projects"`
	TotalTasks           int                   `json:"total_tasks"`
	AssignedTasks        int                   `json:"assigned_tasks"`
	CompletedTasks       int                   `json:"completed_tasks"`
	PendingTasks         int                   `json:"pending_tasks"`
	OverdueTasks         int                   `json:"overdue_tasks"`
	RecentActivity       []AuditLogResponse    `json:"recent_activity"`
}

// TeamMemberDashboard holds personal task and notification statistics.
type TeamMemberDashboard struct {
	MyTasksTotal        int                    `json:"my_tasks_total"`
	InProgressTasks     int                    `json:"in_progress_tasks"`
	CompletedTasks      int                    `json:"completed_tasks"`
	OverdueTasks        int                    `json:"overdue_tasks"`
	DueSoonTasks        int                    `json:"due_soon_tasks"`
	MyTasks             []TaskResponse         `json:"my_tasks"`
	MyProjects          []ProjectResponse      `json:"my_projects"`
	RecentNotifications []NotificationResponse `json:"recent_notifications"`
}

// DashboardResponse wraps role-specific dashboard payload.
type DashboardResponse struct {
	Role           string                   `json:"role"`
	SuperAdmin     *SuperAdminDashboard     `json:"super_admin,omitempty"`
	OrgAdmin       *OrgAdminDashboard       `json:"org_admin,omitempty"`
	ProjectManager *ProjectManagerDashboard `json:"project_manager,omitempty"`
	TeamMember     *TeamMemberDashboard     `json:"team_member,omitempty"`
}
