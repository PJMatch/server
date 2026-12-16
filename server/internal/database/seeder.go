package database

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/PJMatch/server/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SeedSigns syncs the signs table with the seed file (signs.json): new signs
// are inserted, existing ones (matched by slug) are updated to match the file.
//
// The slug is a sign's identity: changing it in the file creates a new sign
// instead of renaming the old one. Signs missing from the file are never
// deleted, because skeletons and progress reference them - they only lose their
// number and are reported in the log.
func SeedSigns(db *gorm.DB, filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read seed file %s: %w", filePath, err)
	}
	signs, err := parseSigns(data)
	if err != nil {
		return fmt.Errorf("invalid seed file %s: %w", filePath, err)
	}
	return syncSigns(db, signs)
}

// decodes and validates the seed file
func parseSigns(data []byte) ([]models.Sign, error) {
	var signs []models.Sign
	if err := json.Unmarshal(data, &signs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal signs: %w", err)
	}
	if len(signs) == 0 {
		return nil, fmt.Errorf("signs seed file is empty")
	}

	slugs := make(map[string]bool, len(signs))
	numbers := make(map[int]string, len(signs))
	for i, s := range signs {
		switch {
		case s.Slug == "":
			return nil, fmt.Errorf("sign at position %d has no slug", i)
		case slugs[s.Slug]:
			return nil, fmt.Errorf("duplicate sign slug %q", s.Slug)
		case s.Name == "":
			return nil, fmt.Errorf("sign %q has no name", s.Slug)
		}
		slugs[s.Slug] = true

		if s.Number != nil {
			if *s.Number <= 0 {
				return nil, fmt.Errorf("sign %q has invalid number %d", s.Slug, *s.Number)
			}
			if other, ok := numbers[*s.Number]; ok {
				return nil, fmt.Errorf("signs %q and %q have the same number %d", other, s.Slug, *s.Number)
			}
			numbers[*s.Number] = s.Slug
		}
	}
	return signs, nil
}

// upserts every sign by slug, in one transaction
func syncSigns(db *gorm.DB, signs []models.Sign) error {
	slugs := make([]string, len(signs))
	for i, s := range signs {
		slugs[i] = s.Slug
	}

	var orphaned []string
	err := db.Transaction(func(tx *gorm.DB) error {
		// Numbers are unique, so clear them first and let the upsert assign them
		// again. Otherwise moving a number from one sign to another (or swapping
		// two) would violate the unique index halfway through the upsert.
		if err := tx.Model(&models.Sign{}).
			Where("number IS NOT NULL").
			Update("number", gorm.Expr("NULL")).Error; err != nil {
			return fmt.Errorf("failed to reset sign numbers: %w", err)
		}

		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "slug"}},
			DoUpdates: clause.AssignmentColumns([]string{"number", "name", "category", "difficulty", "updated_at"}),
		}).CreateInBatches(&signs, 200).Error; err != nil {
			return fmt.Errorf("failed to upsert signs: %w", err)
		}

		return tx.Model(&models.Sign{}).
			Where("slug NOT IN ?", slugs).
			Order("slug").
			Pluck("slug", &orphaned).Error
	})
	if err != nil {
		return err
	}

	log.Printf("[Seeder] Signs synced: %d from seed file", len(signs))
	if len(orphaned) > 0 {
		log.Printf("[Seeder Warning] %d signs in the database are missing from the seed file (renamed slug?), kept without a number: %v",
			len(orphaned), orphaned)
	}
	return nil
}
