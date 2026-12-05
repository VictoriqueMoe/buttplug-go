package wire

import "context"

type (
	Gate chan struct{}
)

func (g Gate) Enter(ctx context.Context) error {
	select {
	case g <- struct{}{}:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (g Gate) Leave() {
	<-g
}
