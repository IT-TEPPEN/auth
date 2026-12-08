package database

import (
	"testing"
	"testing/fstest"
)

func TestMigrationsAreOrderedAndNamed(t *testing.T) {
	ms, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) == 0 || ms[0].Version != "0001_initial" {
		t.Fatalf("最初のマイグレーションが 0001_initial ではありません: %+v", ms)
	}
	for i := 1; i < len(ms); i++ {
		if ms[i-1].Version >= ms[i].Version {
			t.Errorf("順番が正しくありません: %s, %s", ms[i-1].Version, ms[i].Version)
		}
	}
	for _, m := range ms {
		if m.SQL == "" {
			t.Errorf("%s の SQL が空です", m.Version)
		}
	}
}

func TestReadMigrationsRollbackTo(t *testing.T) {
	files := func(m map[string]string) fstest.MapFS {
		fsys := fstest.MapFS{}
		for name, body := range m {
			fsys["m/"+name] = &fstest.MapFile{Data: []byte(body)}
		}
		return fsys
	}
	ms, err := readMigrations(files(map[string]string{
		"0001_a.sql": "CREATE TABLE a ();",
		"0002_b.sql": "-- rollback-to: 0001_a\nCREATE TABLE b ();",
	}), "m")
	if err != nil {
		t.Fatal(err)
	}
	if ms[0].RollbackTo != "" || ms[1].RollbackTo != "0001_a" {
		t.Errorf("RollbackTo = %q, %q", ms[0].RollbackTo, ms[1].RollbackTo)
	}

	for name, body := range map[string]string{
		"later":   "-- rollback-to: 0003_c\nSELECT 1;",
		"itself":  "-- rollback-to: 0002_b\nSELECT 1;",
		"unknown": "-- rollback-to: 0000_x\nSELECT 1;",
		"empty":   "-- rollback-to:\nSELECT 1;",
		"twice":   "-- rollback-to: 0001_a\n-- rollback-to: 0001_a\nSELECT 1;",
	} {
		_, err := readMigrations(files(map[string]string{
			"0001_a.sql": "SELECT 1;", "0002_b.sql": body, "0003_c.sql": "SELECT 1;",
		}), "m")
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
