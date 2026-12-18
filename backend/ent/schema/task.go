package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Task holds the schema definition for the Task entity.
type Task struct {
	ent.Schema
}

func (Task) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}),
		field.UUID("project_id", uuid.UUID{}),
		field.String("title").NotEmpty().MaxLen(200),
		field.String("description").Optional().MaxLen(4000),
		field.UUID("assignee_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("created_by_id", uuid.UUID{}),
		field.Enum("priority").
			Values("LOW", "MEDIUM", "HIGH", "CRITICAL").
			Default("MEDIUM"),
		field.Enum("status").
			Values("TODO", "IN_PROGRESS", "IN_REVIEW", "COMPLETED").
			Default("TODO"),
		field.Time("due_date").Optional().Nillable(),
	}
}

func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("tasks").
			Field("organization_id").
			Unique().
			Required(),
		edge.From("project", Project.Type).
			Ref("tasks").
			Field("project_id").
			Unique().
			Required(),
		edge.From("assignee", User.Type).
			Ref("assigned_tasks").
			Field("assignee_id").
			Unique(),
		edge.From("creator", User.Type).
			Ref("created_tasks").
			Field("created_by_id").
			Unique().
			Required(),
		edge.To("comments", TaskComment.Type),
		edge.To("attachments", Attachment.Type),
	}
}

func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id"),
		index.Fields("project_id"),
		index.Fields("organization_id", "status"),
		index.Fields("organization_id", "priority"),
		index.Fields("organization_id", "assignee_id"),
		index.Fields("organization_id", "due_date"),
	}
}
