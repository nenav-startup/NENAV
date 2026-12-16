package dispatch

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/prof"
)

// WorkerMatcher matches a booking ID to an available professional.
type WorkerMatcher interface {
	MatchWorker(ctx context.Context, bookingID uuid.UUID) (*prof.ProfProfile, error)
}

// StartSubscriber subscribes to the Redis dispatch pub/sub queue until ctx is cancelled.
func (d *RedisDispatcher) StartSubscriber(ctx context.Context, matcher WorkerMatcher) {
	if d == nil || d.redis == nil || d.redis.Client == nil || matcher == nil {
		return
	}

	pubsub := d.redis.Client.Subscribe(ctx, dispatchQueueChannel)
	go func() {
		defer pubsub.Close()
		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				bookingID, err := uuid.Parse(msg.Payload)
				if err != nil {
					if d.logger != nil {
						d.logger.Warn("invalid_dispatch_payload", "payload", msg.Payload)
					}
					continue
				}
				if _, err := matcher.MatchWorker(ctx, bookingID); err != nil && d.logger != nil {
					d.logger.Warn("redis_dispatch_match_failed", "booking_id", bookingID, "error", err)
				}
			}
		}
	}()
	if d.logger != nil {
		d.logger.Info("redis_dispatch_subscriber_started", "channel", dispatchQueueChannel)
	} else {
		slog.Info("redis_dispatch_subscriber_started", "channel", dispatchQueueChannel)
	}
}
