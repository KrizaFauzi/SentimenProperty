package queue

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestQueue(t *testing.T) (*Queue, *miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { rdb.Close() })
	return New(rdb, 7*24*time.Hour), mr, rdb
}

func TestEnqueue_WritesStatusAndMessage(t *testing.T) {
	q, mr, rdb := newTestQueue(t)
	ctx := context.Background()

	id, err := q.Enqueue(ctx, "ping", map[string]any{})
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	h, err := rdb.HGetAll(ctx, StatusKey(id)).Result()
	if err != nil {
		t.Fatalf("HGetAll: %v", err)
	}
	if h["status"] != "queued" || h["progress"] != "0" || h["attempts"] != "0" || h["type"] != "ping" {
		t.Fatalf("status hash = %v", h)
	}
	if h["created_at"] == "" || h["updated_at"] == "" {
		t.Fatalf("missing timestamps: %v", h)
	}
	if ttl := mr.TTL(StatusKey(id)); ttl <= 0 {
		t.Fatalf("TTL = %v, want > 0", ttl)
	}

	msgs, err := rdb.XRange(ctx, Stream, "-", "+").Result()
	if err != nil {
		t.Fatalf("XRange: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("got %d messages, want 1", len(msgs))
	}
	v := msgs[0].Values
	if v["id"] != id || v["type"] != "ping" || v["payload"] != "{}" {
		t.Fatalf("message = %v", v)
	}
}

func TestEnqueue_GroupIdempotent(t *testing.T) {
	q, _, _ := newTestQueue(t)
	for i := range 2 {
		if _, err := q.Enqueue(context.Background(), "ping", map[string]any{}); err != nil {
			t.Fatalf("Enqueue %d: %v", i+1, err)
		}
	}
}

func TestGet(t *testing.T) {
	q, _, _ := newTestQueue(t)
	ctx := context.Background()
	id, err := q.Enqueue(ctx, "ping", map[string]any{})
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	st, ok, err := q.Get(ctx, id)
	if err != nil || !ok {
		t.Fatalf("Get: ok=%v err=%v", ok, err)
	}
	if st.ID != id || st.Type != "ping" || st.Status != "queued" || st.Progress != 0 || st.Attempts != 0 {
		t.Fatalf("status = %+v", st)
	}
}

func TestGet_Missing(t *testing.T) {
	q, _, _ := newTestQueue(t)
	_, ok, err := q.Get(context.Background(), "nope")
	if ok || err != nil {
		t.Fatalf("ok=%v err=%v, want false,nil", ok, err)
	}
}
