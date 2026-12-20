// Package coderunevents bridges online code-run state changes from the judge
// to Web clients. The judge publishes on kapoj:code_runs; the Web service
// relays events over SSE. Events contain only the run id, never code/output.
package coderunevents

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

const Channel = "kapoj:code_runs"

type Event struct {
	RunID int64 `json:"runId"`
}

type Publisher interface {
	Publish(ctx context.Context, runID int64)
}

type RedisPublisher struct{ rdb *redis.Client }

func NewRedisPublisher(rdb *redis.Client) *RedisPublisher {
	return &RedisPublisher{rdb: rdb}
}

func (p *RedisPublisher) Publish(ctx context.Context, runID int64) {
	data, err := json.Marshal(Event{RunID: runID})
	if err != nil {
		return
	}
	_ = p.rdb.Publish(ctx, Channel, data).Err()
}
