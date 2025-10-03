package processor

import "context"

type Processor interface {
	Process(ctx context.Context, data []byte) ([]byte, error)
}

type ProcessorFunc func(ctx context.Context, data []byte) ([]byte, error)

func (f ProcessorFunc) Process(crtx context.Context, data []byte) ([]byte, error) {
	return f(ctx, data)
}

type Middleware func(Processor) Processor

func Chain(processor Processor, middlewares ...Middleware) Processor {
	for i := len(middlewares) - 1; i >= 0; i-- {
		processor = middlewares[i](processor)
	}
	return processor
}
