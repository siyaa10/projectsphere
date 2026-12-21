package seed

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/organization"
	"github.com/aurex/projectsphere/backend/ent/project"
	"github.com/aurex/projectsphere/backend/ent/projectmember"
	"github.com/aurex/projectsphere/backend/ent/task"
	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

const demoOrgCode = "meridian-demo"

// DemoSeedSummary reports how many records were created during a demo seed run.
type DemoSeedSummary struct {
	OrganizationID  uuid.UUID
	UsersCreated    int
	ProjectsCreated int
	MembersCreated  int
	TasksCreated    int
}

type demoUserSpec struct {
	Key      string
	FullName string
	Email    string
	Role     user.Role
	Status   user.Status
}

type demoProjectSpec struct {
	Key         string
	Name        string
	Description string
	Priority    project.Priority
	Status      project.Status
	ManagerKey  string
	MemberKeys  []string
	StartOffset time.Duration
	EndOffset   time.Duration
}

type demoTaskSpec struct {
	ProjectKey  string
	Title       string
	Description string
	AssigneeKey string
	CreatorKey  string
	Priority    task.Priority
	Status      task.Status
	DueOffset   time.Duration
}

// SeedDemoData idempotently populates realistic demo records for local development and evaluation.
// It refuses to run in production environments and never modifies or deletes existing user-created data.
func SeedDemoData(ctx context.Context, client *ent.Client, appEnv string, logger *slog.Logger) (*DemoSeedSummary, error) {
	if strings.EqualFold(strings.TrimSpace(appEnv), "production") {
		return nil, errors.New("demo seed cannot be executed in production environment")
	}

	demoPassword := strings.TrimSpace(os.Getenv("DEMO_USER_PASSWORD"))
	if demoPassword == "" {
		demoPassword = "DemoUser!2026"
	}
	passwordHash, err := util.HashPassword(demoPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to hash demo password: %w", err)
	}

	summary := &DemoSeedSummary{}

	// 1. Dedicated demo organization
	org, err := client.Organization.Query().
		Where(organization.CodeEQ(demoOrgCode)).
		Only(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return nil, fmt.Errorf("failed querying demo organization: %w", err)
		}
		org, err = client.Organization.Create().
			SetName("Meridian Cloud Solutions").
			SetCode(demoOrgCode).
			SetContactEmail("contact@meridian.demo").
			SetContactPhone("+1-555-0190").
			SetAddress("450 Market Street, Suite 900, San Francisco, CA").
			SetStatus(organization.StatusACTIVE).
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed creating demo organization: %w", err)
		}
		logger.Info("created demo organization", slog.String("code", org.Code))
	}
	summary.OrganizationID = org.ID

	// 2. Demo employees (1 Org Admin, 2 Project Managers, 4 Team Members)
	userSpecs := []demoUserSpec{
		{Key: "admin", FullName: "Rachel Green", Email: "rachel.admin@meridian.demo", Role: user.RoleORGANIZATION_ADMIN, Status: user.StatusACTIVE},
		{Key: "pm1", FullName: "David Kim", Email: "david.pm@meridian.demo", Role: user.RolePROJECT_MANAGER, Status: user.StatusACTIVE},
		{Key: "pm2", FullName: "Sophia Patel", Email: "sophia.pm@meridian.demo", Role: user.RolePROJECT_MANAGER, Status: user.StatusACTIVE},
		{Key: "tm1", FullName: "Liam Carter", Email: "liam.dev@meridian.demo", Role: user.RoleTEAM_MEMBER, Status: user.StatusACTIVE},
		{Key: "tm2", FullName: "Maya Brooks", Email: "maya.dev@meridian.demo", Role: user.RoleTEAM_MEMBER, Status: user.StatusACTIVE},
		{Key: "tm3", FullName: "Noah Foster", Email: "noah.qa@meridian.demo", Role: user.RoleTEAM_MEMBER, Status: user.StatusACTIVE},
		{Key: "tm4", FullName: "Chloe Bennett", Email: "chloe.ux@meridian.demo", Role: user.RoleTEAM_MEMBER, Status: user.StatusINACTIVE},
	}

	usersByKey := make(map[string]*ent.User, len(userSpecs))
	for _, spec := range userSpecs {
		u, err := client.User.Query().
			Where(user.EmailEqualFold(spec.Email)).
			Only(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return nil, fmt.Errorf("failed querying demo user %s: %w", spec.Email, err)
			}
			u, err = client.User.Create().
				SetOrganizationID(org.ID).
				SetFullName(spec.FullName).
				SetEmail(spec.Email).
				SetPasswordHash(passwordHash).
				SetRole(spec.Role).
				SetStatus(spec.Status).
				Save(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed creating demo user %s: %w", spec.Email, err)
			}
			summary.UsersCreated++
		}
		usersByKey[spec.Key] = u
	}

	// 3. Realistic projects & memberships
	now := time.Now().UTC()
	projectSpecs := []demoProjectSpec{
		{
			Key:         "billing",
			Name:        "Enterprise Billing Portal",
			Description: "Self-service subscription invoicing, usage metering, and payment reconciliation portal.",
			Priority:    project.PriorityHIGH,
			Status:      project.StatusACTIVE,
			ManagerKey:  "pm1",
			MemberKeys:  []string{"tm1", "tm2", "tm3"},
			StartOffset: -21 * 24 * time.Hour,
			EndOffset:   30 * 24 * time.Hour,
		},
		{
			Key:         "analytics",
			Name:        "Customer Analytics Pipeline",
			Description: "Real-time event ingestion and cohort reporting warehouse for enterprise tenants.",
			Priority:    project.PriorityCRITICAL,
			Status:      project.StatusPLANNING,
			ManagerKey:  "pm2",
			MemberKeys:  []string{"tm1", "tm2"},
			StartOffset: -5 * 24 * time.Hour,
			EndOffset:   45 * 24 * time.Hour,
		},
		{
			Key:         "mobile",
			Name:        "Mobile Workforce Companion",
			Description: "Offline-capable field task tracker and deliverable upload client for iOS and Android.",
			Priority:    project.PriorityMEDIUM,
			Status:      project.StatusON_HOLD,
			ManagerKey:  "pm1",
			MemberKeys:  []string{"tm2", "tm3"},
			StartOffset: -45 * 24 * time.Hour,
			EndOffset:   15 * 24 * time.Hour,
		},
	}

	projectsByKey := make(map[string]*ent.Project, len(projectSpecs))
	for _, spec := range projectSpecs {
		p, err := client.Project.Query().
			Where(
				project.OrganizationIDEQ(org.ID),
				project.NameEQ(spec.Name),
			).
			Only(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return nil, fmt.Errorf("failed querying demo project %s: %w", spec.Name, err)
			}
			mgr := usersByKey[spec.ManagerKey]
			p, err = client.Project.Create().
				SetOrganizationID(org.ID).
				SetName(spec.Name).
				SetDescription(spec.Description).
				SetPriority(spec.Priority).
				SetStatus(spec.Status).
				SetManagerID(mgr.ID).
				SetStartDate(now.Add(spec.StartOffset)).
				SetEndDate(now.Add(spec.EndOffset)).
				Save(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed creating demo project %s: %w", spec.Name, err)
			}
			summary.ProjectsCreated++
		}
		projectsByKey[spec.Key] = p

		// Ensure manager membership
		mgr := usersByKey[spec.ManagerKey]
		createdMgrMem, err := ensureProjectMember(ctx, client, org.ID, p.ID, mgr.ID, projectmember.ProjectRoleMANAGER)
		if err != nil {
			return nil, err
		}
		if createdMgrMem {
			summary.MembersCreated++
		}

		// Ensure team member memberships
		for _, mk := range spec.MemberKeys {
			u := usersByKey[mk]
			createdMem, err := ensureProjectMember(ctx, client, org.ID, p.ID, u.ID, projectmember.ProjectRoleMEMBER)
			if err != nil {
				return nil, err
			}
			if createdMem {
				summary.MembersCreated++
			}
		}
	}

	// 4. Realistic tasks across statuses, priorities, and past/future due dates
	taskSpecs := []demoTaskSpec{
		{ProjectKey: "billing", Title: "Design invoice PDF export template", Description: "Create accessible HTML-to-PDF layout for monthly statements.", AssigneeKey: "tm1", CreatorKey: "pm1", Priority: task.PriorityMEDIUM, Status: task.StatusCOMPLETED, DueOffset: -10 * 24 * time.Hour},
		{ProjectKey: "billing", Title: "Implement webhook signature verification", Description: "Verify HMAC-SHA256 headers on billing provider callbacks.", AssigneeKey: "tm1", CreatorKey: "pm1", Priority: task.PriorityCRITICAL, Status: task.StatusIN_PROGRESS, DueOffset: -2 * 24 * time.Hour},
		{ProjectKey: "billing", Title: "Build tax rate lookup service", Description: "Integrate regional VAT and GST calculation rules.", AssigneeKey: "tm2", CreatorKey: "pm1", Priority: task.PriorityHIGH, Status: task.StatusIN_REVIEW, DueOffset: 3 * 24 * time.Hour},
		{ProjectKey: "billing", Title: "Write end-to-end payment retry tests", Description: "Cover dunning schedule and idempotency keys.", AssigneeKey: "tm3", CreatorKey: "pm1", Priority: task.PriorityHIGH, Status: task.StatusTODO, DueOffset: 7 * 24 * time.Hour},
		{ProjectKey: "billing", Title: "Audit role permissions on billing exports", Description: "Ensure only Organization Admins can export CSV ledgers.", AssigneeKey: "tm3", CreatorKey: "pm1", Priority: task.PriorityLOW, Status: task.StatusCOMPLETED, DueOffset: -4 * 24 * time.Hour},

		{ProjectKey: "analytics", Title: "Define PostgreSQL partitioning strategy", Description: "Partition event tables by month for query performance.", AssigneeKey: "tm1", CreatorKey: "pm2", Priority: task.PriorityCRITICAL, Status: task.StatusIN_PROGRESS, DueOffset: 24 * time.Hour},
		{ProjectKey: "analytics", Title: "Implement tenant-scoped query guard", Description: "Guarantee every analytics query filters by organization_id.", AssigneeKey: "tm2", CreatorKey: "pm2", Priority: task.PriorityCRITICAL, Status: task.StatusCOMPLETED, DueOffset: -3 * 24 * time.Hour},
		{ProjectKey: "analytics", Title: "Build retention cohort API endpoint", Description: "Return weekly active user retention percentages.", AssigneeKey: "tm2", CreatorKey: "pm2", Priority: task.PriorityHIGH, Status: task.StatusTODO, DueOffset: 10 * 24 * time.Hour},
		{ProjectKey: "analytics", Title: "Document event ingestion schema", Description: "Publish JSON schema and sample payloads for frontend.", AssigneeKey: "tm1", CreatorKey: "pm2", Priority: task.PriorityLOW, Status: task.StatusTODO, DueOffset: 14 * 24 * time.Hour},

		{ProjectKey: "mobile", Title: "Prototype offline task queue", Description: "Cache pending status updates in IndexedDB / SQLite.", AssigneeKey: "tm2", CreatorKey: "pm1", Priority: task.PriorityMEDIUM, Status: task.StatusIN_REVIEW, DueOffset: -1 * 24 * time.Hour},
		{ProjectKey: "mobile", Title: "Optimize deliverable photo compression", Description: "Resize attachments under 2 MB before upload.", AssigneeKey: "tm3", CreatorKey: "pm1", Priority: task.PriorityMEDIUM, Status: task.StatusTODO, DueOffset: 12 * 24 * time.Hour},
		{ProjectKey: "mobile", Title: "Verify mobile responsive drawer navigation", Description: "Test touch targets and viewport overflow on 375px screens.", AssigneeKey: "tm3", CreatorKey: "pm1", Priority: task.PriorityLOW, Status: task.StatusCOMPLETED, DueOffset: -6 * 24 * time.Hour},
	}

	for _, spec := range taskSpecs {
		p := projectsByKey[spec.ProjectKey]
		exists, err := client.Task.Query().
			Where(
				task.ProjectIDEQ(p.ID),
				task.TitleEQ(spec.Title),
			).
			Exist(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed checking demo task %s: %w", spec.Title, err)
		}
		if exists {
			continue
		}

		assignee := usersByKey[spec.AssigneeKey]
		creator := usersByKey[spec.CreatorKey]
		_, err = client.Task.Create().
			SetOrganizationID(org.ID).
			SetProjectID(p.ID).
			SetTitle(spec.Title).
			SetDescription(spec.Description).
			SetAssigneeID(assignee.ID).
			SetCreatedByID(creator.ID).
			SetPriority(spec.Priority).
			SetStatus(spec.Status).
			SetDueDate(now.Add(spec.DueOffset)).
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed creating demo task %s: %w", spec.Title, err)
		}
		summary.TasksCreated++
	}

	logger.Info("demo seed completed",
		slog.String("organization_id", summary.OrganizationID.String()),
		slog.Int("users_created", summary.UsersCreated),
		slog.Int("projects_created", summary.ProjectsCreated),
		slog.Int("members_created", summary.MembersCreated),
		slog.Int("tasks_created", summary.TasksCreated),
	)

	return summary, nil
}

func ensureProjectMember(ctx context.Context, client *ent.Client, orgID, projectID, userID uuid.UUID, role projectmember.ProjectRole) (bool, error) {
	exists, err := client.ProjectMember.Query().
		Where(
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(userID),
		).
		Exist(ctx)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}

	_, err = client.ProjectMember.Create().
		SetOrganizationID(orgID).
		SetProjectID(projectID).
		SetUserID(userID).
		SetProjectRole(role).
		Save(ctx)
	if err != nil {
		return false, err
	}
	return true, nil
}
