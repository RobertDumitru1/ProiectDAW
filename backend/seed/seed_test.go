package seed

import (
	"errors"
	"os"
	"testing"

	"studyhub/database"
	"studyhub/models"
)

func TestRunFillsDatabaseOnce(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("deschidere sqlite in memorie: %v", err)
	}
	t.Cleanup(func() { _ = database.Close(db) })
	uploadDir := t.TempDir()

	if err := Run(db, uploadDir); err != nil {
		t.Fatalf("prima rulare: %v", err)
	}
	if err := Run(db, uploadDir); !errors.Is(err, ErrAlreadySeeded) {
		t.Fatalf("asteptam ErrAlreadySeeded la a doua rulare, am primit %v", err)
	}

	expected := map[string]int64{
		"users": 7, "follows": 9, "posts": 8, "likes": 9, "study_groups": 3, "group_members": 8,
	}
	for table, want := range expected {
		var got int64
		if err := db.Table(table).Count(&got).Error; err != nil {
			t.Fatalf("numarare %s: %v", table, err)
		}
		if got != want {
			t.Errorf("%s: asteptam %d randuri, am primit %d", table, want, got)
		}
	}

	var incomplete int64
	db.Model(&models.User{}).Where("profile_complete = 0").Count(&incomplete)
	if incomplete != 0 {
		t.Errorf("%d profiluri demo sunt incomplete", incomplete)
	}

	files, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("citire folder fotografii: %v", err)
	}
	if len(files) != 7 {
		t.Errorf("asteptam 7 fotografii, am gasit %d", len(files))
	}
}
