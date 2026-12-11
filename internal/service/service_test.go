package service_test

import (
	"context"
	"testing"
	"time"

	"movietrack/internal/middleware"
	"movietrack/internal/model"
	"movietrack/internal/service"
)

type fakeUserRepo struct {
	users  map[int64]*model.User
	nextID int64
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[int64]*model.User), nextID: 1}
}

func (f *fakeUserRepo) Create(_ context.Context, user *model.User) error {
	for _, existing := range f.users {
		if existing.Email == user.Email || existing.Username == user.Username {
			return model.ConflictError("username or email already registered")
		}
	}
	user.ID = f.nextID
	f.nextID++
	copyUser := *user
	f.users[user.ID] = &copyUser
	return nil
}

func (f *fakeUserRepo) GetByEmail(_ context.Context, email string) (*model.User, error) {
	for _, u := range f.users {
		if u.Email == email {
			copyUser := *u
			return &copyUser, nil
		}
	}
	return nil, model.NotFoundError("user not found")
}

func (f *fakeUserRepo) GetByID(_ context.Context, id int64) (*model.User, error) {
	if u, ok := f.users[id]; ok {
		copyUser := *u
		return &copyUser, nil
	}
	return nil, model.NotFoundError("user not found")
}

func (f *fakeUserRepo) Update(_ context.Context, user *model.User) error {
	if _, ok := f.users[user.ID]; !ok {
		return model.NotFoundError("user not found")
	}
	copyUser := *user
	f.users[user.ID] = &copyUser
	return nil
}

type fakeTitleRepo struct {
	titles map[int64]*model.Title
}

func (f *fakeTitleRepo) Create(_ context.Context, _ *model.Title, _ []int64) error { return nil }
func (f *fakeTitleRepo) List(_ context.Context, _ model.TitleFilter) ([]model.Title, int, error) {
	return nil, 0, nil
}
func (f *fakeTitleRepo) GetByID(_ context.Context, id int64) (*model.Title, error) {
	if t, ok := f.titles[id]; ok {
		return t, nil
	}
	return nil, model.NotFoundError("title not found")
}
func (f *fakeTitleRepo) Update(_ context.Context, _ *model.Title, _ []int64) error { return nil }
func (f *fakeTitleRepo) Delete(_ context.Context, _ int64) error                   { return nil }

type fakeWatchlistRepo struct {
	items  map[int64]*model.WatchlistItem
	titles map[int64]*model.Title
	nextID int64
}

func (f *fakeWatchlistRepo) Create(_ context.Context, item *model.WatchlistItem) error {
	item.ID = f.nextID
	f.nextID++
	if t, ok := f.titles[item.TitleID]; ok {
		item.TitleName = t.Title
		item.TitleType = t.Type
		item.TotalEpisodes = t.TotalEpisodes
	}
	copyItem := *item
	f.items[item.ID] = &copyItem
	return nil
}

func (f *fakeWatchlistRepo) ListByUser(_ context.Context, userID int64, _ model.WatchStatus) ([]model.WatchlistItem, error) {
	var out []model.WatchlistItem
	for _, it := range f.items {
		if it.UserID == userID {
			out = append(out, *it)
		}
	}
	return out, nil
}

func (f *fakeWatchlistRepo) GetByID(_ context.Context, id int64) (*model.WatchlistItem, error) {
	if it, ok := f.items[id]; ok {
		copyItem := *it
		return &copyItem, nil
	}
	return nil, model.NotFoundError("watchlist item not found")
}

func (f *fakeWatchlistRepo) Update(_ context.Context, item *model.WatchlistItem) error {
	copyItem := *item
	f.items[item.ID] = &copyItem
	return nil
}

func (f *fakeWatchlistRepo) Delete(_ context.Context, id, _ int64) error {
	delete(f.items, id)
	return nil
}

func TestAuthRegisterAndLogin(t *testing.T) {
	repo := newFakeUserRepo()
	jwtMgr := middleware.NewJWTManager("secret", time.Hour)
	svc := service.NewAuthService(repo, jwtMgr)

	res, err := svc.Register(context.Background(), model.RegisterRequest{
		Username: "nadya",
		Email:    "nadya@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if res.Token == "" || res.User.Username != "nadya" {
		t.Fatalf("unexpected register response: %+v", res)
	}

	loginRes, err := svc.Login(context.Background(), model.LoginRequest{
		Email:    "nadya@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if loginRes.Token == "" {
		t.Fatal("expected non-empty JWT on login")
	}

	if _, err := svc.Login(context.Background(), model.LoginRequest{
		Email:    "nadya@example.com",
		Password: "wrong-password",
	}); err == nil {
		t.Fatal("expected error for wrong password")
	}
}

func TestWatchlistUpdatePreservesEpisodeProgress(t *testing.T) {
	titles := map[int64]*model.Title{
		10: {ID: 10, Title: "Dark", Type: model.TitleTypeSeries, TotalEpisodes: 26},
	}

	titleRepo := &fakeTitleRepo{titles: titles}
	watchRepo := &fakeWatchlistRepo{
		items:  make(map[int64]*model.WatchlistItem),
		titles: titles,
		nextID: 1,
	}
	svc := service.NewWatchlistService(watchRepo, titleRepo)

	item, err := svc.Add(context.Background(), 1, model.CreateWatchlistRequest{
		TitleID:         10,
		Status:          model.StatusWatching,
		WatchedEpisodes: 5,
	})
	if err != nil {
		t.Fatalf("failed to add watchlist item: %v", err)
	}

	updated, err := svc.Update(context.Background(), item.ID, 1, model.UpdateWatchlistRequest{
		Status: model.StatusOnHold,
	})
	if err != nil {
		t.Fatalf("failed to update watchlist item: %v", err)
	}

	if updated.WatchedEpisodes != 5 {
		t.Fatalf("expected watched episodes to remain 5, got %d", updated.WatchedEpisodes)
	}

	if updated.Status != model.StatusOnHold {
		t.Fatalf("expected status 'on_hold', got %q", updated.Status)
	}
}
