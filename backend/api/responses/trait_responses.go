package responses

import "dnd/db/models"

type SlimTraitResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

func NewSlimTraitResponse(trait *models.Trait) *SlimTraitResponse {
	return &SlimTraitResponse{
		ID:   trait.ID,
		Name: trait.Name,
	}
}

func NewTraitResponses(traits []*models.Trait) []SlimTraitResponse {
	traitResponses := make([]SlimTraitResponse, len(traits))
	for i, trait := range traits {
		traitResponses[i] = *NewSlimTraitResponse(trait)
	}

	return traitResponses
}
