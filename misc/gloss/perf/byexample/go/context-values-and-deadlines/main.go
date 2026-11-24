package main

import (
	"context"
	"fmt"
	"time"
)

type requestIDKey struct{}

func withRequest(ctx context.Context, id string, f func(context.Context)) {
	f(context.WithValue(ctx, requestIDKey{}, id))
}

func requestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey{}).(string); ok {
		return v
	}
	return "-"
}

func slowStep(ctx context.Context) (string, error) {
	if ctx.Err() != nil {
		return "", fmt.Errorf("request %s: deadline exceeded", requestID(ctx))
	}
	return "step done for " + requestID(ctx), nil
}

func printResult(s string, err error) {
	if err != nil {
		fmt.Printf("Err(%v)\n", err)
		return
	}
	fmt.Printf("Ok(%v)\n", s)
}

func main() {
	ctx := context.Background()
	fmt.Println(requestID(ctx))
	withRequest(ctx, "req-42", func(ctx context.Context) {
		fmt.Println(requestID(ctx))
		printResult(slowStep(ctx))

		ctx, cancel := context.WithDeadline(ctx, time.Unix(0, 0))
		defer cancel()
		printResult(slowStep(ctx))
	})
	_, hasDeadline := ctx.Deadline()
	fmt.Println(requestID(ctx), !hasDeadline)

	cancelled := func(ctx context.Context) {
		ctx, cancel := context.WithCancel(ctx)
		cancel()
		fmt.Println("expired:", ctx.Err() != nil)
	}
	cancelled(ctx)
}
