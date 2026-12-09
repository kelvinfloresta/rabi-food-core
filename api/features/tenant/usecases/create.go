package usecases

import (
	"context"

	"github.com/Rabi-IT/rabi-food-core/domain/tenant"
	g "github.com/Rabi-IT/rabi-food-core/features/tenant/gateway"
)

type CreateInput struct {
	Name string
	// Language is a BCP 47 tag; empty takes defaultLanguage.
	Language string
	// Timezone is an IANA name; empty takes defaultTimezone.
	Timezone    string
	OwnerUserID string
}

func (c *TenantCase) Create(ctx context.Context, in CreateInput) (string, error) {
	input := g.CreateInput{
		Name:     in.Name,
		Slug:     slugify(in.Name),
		Language: in.Language,
		Timezone: in.Timezone,
		InitialMember: g.InitialMemberInput{
			UserID: in.OwnerUserID,
			Role:   tenant.Owner,
		},
	}
	if input.Language == "" {
		input.Language = defaultLanguage()
	}
	if input.Timezone == "" {
		input.Timezone = defaultTimezone()
	}

	id, err := c.gateway.Create(ctx, input)

	return id, err
}

// defaultLanguage is the language of a new tenant that chose none: every tenant is in Brazil for now.
func defaultLanguage() string {
	return "pt-BR"
}

// defaultTimezone is the timezone of a new tenant that chose none: every tenant is in Brazil for now.
func defaultTimezone() string {
	return "America/Sao_Paulo"
}
