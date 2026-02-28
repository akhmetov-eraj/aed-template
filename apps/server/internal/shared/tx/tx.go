package tx

import "context"

type Manager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type txKey struct{}

func With(ctx context.Context, v any) context.Context {
	return context.WithValue(ctx, txKey{}, v)
}

func From(ctx context.Context) (any, bool) {
	v := ctx.Value(txKey{})
	if v == nil {
		return nil, false
	}
	return v, true
}
