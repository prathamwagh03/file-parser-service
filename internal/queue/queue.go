package queue

import "context"

type Queue interface {
	EnqueueFile(context.Context, string) error
}
