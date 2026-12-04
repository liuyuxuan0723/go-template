package repo

import (
	"testing"

	"github.com/liuyuxuan0723/go-template/internal/config"
	"github.com/liuyuxuan0723/go-template/internal/entity"
)

func TestUserFindAndUpdate(t *testing.T) {
	db, cleanup, err := Open(config.Database{Driver: config.DriverSQLite, DSN: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)

	if err := db.AutoMigrate(&entity.User{}); err != nil {
		t.Fatal(err)
	}
	store := NewUser(db)

	alice, err := store.Create(t.Context(), entity.User{Name: "Alice", Email: "alice@example.com", Status: entity.UserActive})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := store.Create(t.Context(), entity.User{Name: "Bob", Email: "bob@example.com", Status: entity.UserActive})
	if err != nil {
		t.Fatal(err)
	}

	page, err := store.Find(t.Context(), UserQuery{
		Status: entity.UserActive,
		Page:   PageParams{Number: 2, Size: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Items) != 1 || page.Items[0].ID != bob.ID {
		t.Fatalf("unexpected second page: %+v", page)
	}

	updated, err := store.Update(t.Context(), alice.ID, entity.User{Name: "Alice Updated", Email: alice.Email})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Alice Updated" || updated.Status != entity.UserActive {
		t.Fatalf("unexpected updated user: %+v", updated)
	}
}
