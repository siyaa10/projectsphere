package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Organization holds the schema definition for the Organization entity (tenant).
type Organization struct {
	ent.Schema
}

// Mixin of the Organization.
func (Organization) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Organization.
func (Organization) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(150).
			Unique(),
		field.String("code").
			NotEmpty().
			MaxLen(64).
			Unique(),
		field.String("contact_email").
			NotEmpty().
			MaxLen(255).
			Unique(),
		field.String("contact_phone").
			Optional().
			MaxLen(32),
		field.String("address").
			Optional().
			MaxLen(500),
		field.Enum("status").
			Values("ACTIVE", "INACTIVE").
			Default("ACTIVE"),
	}
}

// Edges of the Organization.
func (Organization) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("users", User.Type),
		edge.To("projects", Project.Type),
		edge.To("project_members", ProjectMember.Type),
		edge.To("tasks", Task.Type),
		edge.To("task_comments", TaskComment.Type),
		edge.To("attachments", Attachment.Type),
		edge.To("notifications", Notification.Type),
		edge.To("audit_logs", AuditLog.Type),
		edge.To("invitations", UserInvitation.Type),
	}
}

// Indexes of the Organization.
func (Organization) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
		index.Fields("name").Unique(),
		index.Fields("contact_email").Unique(),
		index.Fields("status"),
	}
}
