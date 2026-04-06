package event

import (
	"context"
)

type EventPublisher interface {
	Publish(ctx context.Context, channel string, payload any) error
}
