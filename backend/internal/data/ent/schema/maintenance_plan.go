package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

type MaintenancePlan struct {
	ent.Schema
}

func (MaintenancePlan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
	}
}

func (MaintenancePlan) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("item_id", uuid.UUID{}),
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("description").
			MaxLen(2500).
			Optional(),
		field.Int("interval_days").
			Positive(),
		field.Float("cost").
			Default(0.0),
		field.Bool("active").
			Default(true),
	}
}

func (MaintenancePlan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("item", Item.Type).
			Field("item_id").
			Ref("maintenance_plans").
			Required(),
		edge.To("entries", MaintenanceEntry.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.SetNull,
			}),
	}
}
