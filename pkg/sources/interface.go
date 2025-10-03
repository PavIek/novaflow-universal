package sources

import "context"

type Source interface {
	Read(ctx context.Context) ([]byte, error)
	Close() error
}

type SourceFunc func(ctx context.Context) ([]byte, error)

func (f SourceFunc) Read(ctx context.Context) ([]byte, error) {
	return f(ctx)
}

func (f SourceFunc) Close() error {
	return nil
}
