package store

import "context"

func evalGetWithCancel(key string, lookup func(string) (string, error)) (string, error) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if lookup == nil {
		return "", ErrClosed
	}
	return lookup(key)
}
