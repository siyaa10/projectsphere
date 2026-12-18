package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Attachment stores metadata for files attached to tasks.
type Attachment struct {
	ent.Schema
}

func (Attachment) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (Attachment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}),
		field.UUID("task_id", uuid.UUID{}),
		field.UUID("uploaded_by_id", uuid.UUID{}),
		field.String("original_filename").NotEmpty().MaxLen(255),
		field.String("stored_filename").NotEmpty().MaxLen(255).Unique(),
		field.String("content_type").NotEmpty().MaxLen(128),
		field.Int64("file_size").Positive(),
	}
}

func (Attachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("attachments").
			Field("organization_id").
			Unique().
			Required(),
		edge.From("task", Task.Type).
			Ref("attachments").
			Field("task_id").
			Unique().
			Required(),
		edge.From("uploader", User.Type).
			Ref("uploaded_attachments").
			Field("uploaded_by_id").
			Unique().
			Required(),
	}
}

func (Attachment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id"),
		index.Fields("task_id"),
		index.Fields("stored_filename").Unique(),
	}
}
