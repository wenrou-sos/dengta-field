package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"dengta-field/internal/domain"
)

type rejectingPersistence struct {
	err error
}

func (p rejectingPersistence) Load(context.Context) (*State, error) {
	return nil, nil
}

func (p rejectingPersistence) Save(context.Context, *State) error {
	return p.err
}

func TestFailedSaveDoesNotExposeNestedTransactionChanges(t *testing.T) {
	now := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)
	farmID := domain.ID("farm-isolation")
	templateID := domain.ID("template-isolation")
	versionID := domain.ID("version-isolation")

	state := NewState()
	state.Farms[farmID] = domain.Farm{Metadata: domain.Metadata{ID: farmID}, Active: true}
	state.Templates[templateID] = domain.Template{
		Metadata: domain.Metadata{ID: templateID, Revision: 1},
		FarmID:   farmID,
		Name:     "Greenhouse policy",
		Versions: []domain.TemplateVersion{{
			Metadata:    domain.Metadata{ID: versionID, Revision: 2},
			TemplateID:  templateID,
			Number:      1,
			Status:      domain.TemplateReview,
			SubmittedBy: "policy author",
		}},
	}

	saveErr := errors.New("snapshot volume unavailable")
	repository := NewMemoryRepository(state, rejectingPersistence{err: saveErr})
	err := repository.Update(context.Background(), func(tx Tx) error {
		template, err := tx.Template(templateID)
		if err != nil {
			return err
		}
		if err := template.Versions[0].Review(true, "independent reviewer", "parameters verified", now); err != nil {
			return err
		}
		tx.State().Templates[templateID] = template
		return nil
	})
	if !errors.Is(err, saveErr) {
		t.Fatalf("update error = %v, want %v", err, saveErr)
	}

	if err := repository.View(context.Background(), func(view View) error {
		template, err := view.Template(templateID)
		if err != nil {
			return err
		}
		version := template.Versions[0]
		if version.Status != domain.TemplateReview {
			t.Fatalf("failed transaction leaked status %q, want %q", version.Status, domain.TemplateReview)
		}
		if version.ReviewedBy != "" || version.ReviewedAt != nil {
			t.Fatalf("failed transaction leaked review metadata: reviewer=%q reviewed_at=%v", version.ReviewedBy, version.ReviewedAt)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
