package coderunevents

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisPublisherAndStreamer(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	streamer := NewRedisStreamer(rdb)
	publisher := NewRedisPublisher(rdb)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, err := streamer.Subscribe(ctx)
	require.NoError(t, err)

	publisher.Publish(ctx, 42)
	select {
	case event := <-events:
		assert.Equal(t, int64(42), event.RunID)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for run event")
	}

	cancel()
	_, ok := <-events
	assert.False(t, ok, "canceling the context must close the stream")
}
