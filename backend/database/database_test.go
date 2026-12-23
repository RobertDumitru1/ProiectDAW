package database

import "testing"

func TestMigrationsUpAndDown(t *testing.T) {
	gormDB, err := Open(":memory:")
	if err != nil {
		t.Fatalf("deschidere db: %v", err)
	}
	defer Close(gormDB)

	sqlDB, err := gormDB.DB()
	if err != nil {
		t.Fatalf("sqlDB: %v", err)
	}

	var count int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("citire schema_migrations: %v", err)
	}
	if count < 1 {
		t.Fatalf("asteptam cel putin o migratie aplicata, am gasit %d", count)
	}

	for i := 0; i < count; i++ {
		if err := RollbackLast(sqlDB); err != nil {
			t.Fatalf("rollback pas %d: %v", i, err)
		}
	}

	if err := MigrateUp(sqlDB); err != nil {
		t.Fatalf("reaplicare migratii: %v", err)
	}
}
