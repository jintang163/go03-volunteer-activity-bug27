package service

import (
	"context"
	"testing"
	"time"

	"go03-volunteer-activity/internal/auth"
	"go03-volunteer-activity/internal/model"
	"go03-volunteer-activity/internal/store"
)

func TestActivityFirstReadAfterEndReachesCompletedState(t *testing.T) {
	ctx := context.Background()
	end := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	now := end.Add(3 * time.Hour)
	st := store.NewMemoryStore(nil, nil)
	hasher := auth.NewPasswordHasher()
	svc := NewServices(st, hasher, auth.NewSessionManager(time.Hour), fakeClock{t: now}, 3)
	organizer := mustUser(t, st, hasher, "late-read-org", "org123x", model.RoleOrganizer)

	activity, err := st.CreateActivity(ctx, model.Activity{
		OrganizerID:       organizer.ID,
		Title:             "结束后首次查看的活动",
		Content:           "活动期间没有详情读取，结束宽限期之后才首次打开",
		Category:          model.CatCommunity,
		Location:          "社区中心",
		ContactName:       "组织者",
		Capacity:          10,
		SignupOpenAt:      end.Add(-72 * time.Hour),
		SignupCloseAt:     end.Add(-24 * time.Hour),
		StartAt:           end.Add(-2 * time.Hour),
		EndAt:             end,
		CheckOutGrace:     30,
		PlannedMinutes:    120,
		Status:            model.ActivityPublished,
		CreatedAt:         end.Add(-96 * time.Hour),
		UpdatedAt:         end.Add(-96 * time.Hour),
	})
	if err != nil {
		t.Fatalf("create activity: %v", err)
	}

	got, err := svc.Activity.Get(ctx, organizer, activity.ID)
	if err != nil {
		t.Fatalf("get activity: %v", err)
	}
	persisted, err := st.GetActivity(ctx, activity.ID)
	if err != nil {
		t.Fatalf("get persisted activity: %v", err)
	}
	t.Logf("public_status=%s persisted_status=%s completed_at=%v now=%s end_with_grace=%s", got.Status, persisted.Status, persisted.CompletedAt, now, end.Add(30*time.Minute))

	if got.Status != model.ActivityCompleted || persisted.Status != model.ActivityCompleted {
		t.Fatalf("activity status after first late read = public:%s persisted:%s, want completed", got.Status, persisted.Status)
	}
	if persisted.CompletedAt == nil {
		t.Fatal("completed activity has nil completed_at")
	}
}
