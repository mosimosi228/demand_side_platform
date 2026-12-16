package command

import (
	"context"
	"errors"
	"testing"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

func validCampaign(cpm float64) CreateInput {
	return CreateInput{
		OwnerID:              uuid.New(),
		Format:               mapping.FormatTypeDisplay,
		Status:               mapping.StatusTypeModerated,
		PaymentModel:         mapping.PaymentModelTypePerShow,
		CreativeRotationType: mapping.CreativeRotationTypeWeight,
		CPM:                  cpm,
	}
}

func TestCreateRejectsNonPositiveCPM(t *testing.T) {
	for _, cpm := range []float64{0, -1, 0.0005, 0.10001} {
		_, err := Create(context.Background(), validCampaign(cpm))
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("cpm %v: %v", cpm, err)
		}
	}
}

func TestUpdateRejectsNonPositiveCPM(t *testing.T) {
	in := UpdateInput{ID: uuid.New(), CreateInput: validCampaign(0)}
	if _, err := Update(context.Background(), in); !errors.Is(err, domain.ErrValidation) {
		t.Fatal(err)
	}
}
