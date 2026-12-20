package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Mixin of the User.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.String("full_name").
			NotEmpty().
			MaxLen(150),
		field.String("email").
			NotEmpty().
			MaxLen(255).
			Unique(),
		field.String("password_hash").
			NotEmpty().
			Sensitive(),
		field.Enum("role").
			Values(
				"SUPER_ADMIN",
				"ORGANIZATION_ADMIN",
				"PROJECT_MANAGER",
				"TEAM_MEMBER",
			),
		field.Enum("status").
			Values("ACTIVE", "INACTIVE").
			Default("ACTIVE"),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("users").
			Field("organization_id").
			Unique(),
		edge.To("managed_projects", Project.Type),
		edge.To("project_memberships", ProjectMember.Type),
		edge.To("assigned_tasks", Task.Type),
		edge.To("created_tasks", Task.Type),
		edge.To("task_comments", TaskComment.Type),
		edge.To("uploaded_attachments", Attachment.Type),
		edge.To("notifications", Notification.Type),
		edge.To("audit_logs", AuditLog.Type),
		edge.To("invitations", UserInvitation.Type),
		edge.To("sent_invitations", UserInvitation.Type),
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").Unique(),
		index.Fields("organization_id"),
		index.Fields("organization_id", "role"),
		index.Fields("organization_id", "status"),
	}
}
