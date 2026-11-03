package database

import "testing"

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
