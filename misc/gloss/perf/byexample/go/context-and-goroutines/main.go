package main

import (
	"context"
	"fmt"
	"sync"
)

type Logger interface {
	Print(v ...any)
}

type PrefixLogger struct {
	prefix string
}

func (l PrefixLogger) Print(v ...any) {
	fmt.Println(l.prefix + fmt.Sprint(v...))
}

type userKey struct{}

type loggerKey struct{}

func withLogger(ctx context.Context, l Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}

func log(ctx context.Context, v ...any) {
	ctx.Value(loggerKey{}).(Logger).Print(v...)
}

func user(ctx context.Context) string {
	if u, ok := ctx.Value(userKey{}).(string); ok {
		return u
	}
	return "nobody"
}

func main() {
	ctx := withLogger(context.Background(), PrefixLogger{"main: "})
	ctx = context.WithValue(ctx, userKey{}, "ada")

	done := make(chan struct{})
	go func(ctx context.Context) {
		defer close(done)
		log(ctx, "in goroutine for ", user(ctx))

		ctx = withLogger(ctx, PrefixLogger{"child: "})
		log(ctx, "changed my own logger")
	}(ctx)
	<-done

	log(ctx, "main's logger is unchanged")

	var mu sync.Mutex
	var wg sync.WaitGroup
	results := make([]string, 0, 3)
	for i := range 3 {
		wg.Go(func() {
			mu.Lock()
			defer mu.Unlock()
			results = append(results, fmt.Sprint(i, user(ctx)))
		})
	}
	wg.Wait()
	fmt.Println(len(results), "goroutines saw the user")
}
