package database

import "testing"

// Python 版（Alembic）のリビジョンの並び。auth-api/migrations/versions の down_revision をたどったもの。
var alembicRevisions = []string{
	"c5025ffa3925",
	"c13894585843",
	"bf6a844389f0",
	"678faaef0f9c",
	"60cf9bceba08",
	"66903eddbbb9",
}

func TestMigrationsFollowAlembicRevisions(t *testing.T) {
	ms, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) < len(alembicRevisions) {
		t.Fatalf("マイグレーションが %d 件しかありません", len(ms))
	}
	for i, want := range alembicRevisions {
		if ms[i].Revision != want {
			t.Errorf("%d 番目のリビジョン: got %s, want %s", i+1, ms[i].Revision, want)
		}
		if ms[i].SQL == "" {
			t.Errorf("%s の SQL が空です", want)
		}
	}
}

func TestHead(t *testing.T) {
	head, err := Head()
	if err != nil {
		t.Fatal(err)
	}
	if head != "66903eddbbb9" {
		t.Errorf("head = %s", head)
	}
}
