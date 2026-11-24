package main

import (
	"context"
	"fmt"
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

type loggerKey struct{}

func withLogger(ctx context.Context, l Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}

func loggerFrom(ctx context.Context) Logger {
	l, _ := ctx.Value(loggerKey{}).(Logger)
	return l
}

func logf(ctx context.Context, v ...any) {
	if l := loggerFrom(ctx); l != nil {
		l.Print(v...)
	}
}

func handle(ctx context.Context, path string) {
	ctx = withLogger(ctx, PrefixLogger{"[" + path + "] "})
	logf(ctx, "start")
	work(ctx)
	logf(ctx, "done")
}

func work(ctx context.Context) {
	logf(ctx, "working")
}

func main() {
	ctx := context.Background()
	logf(ctx, "nobody hears this")
	fmt.Println(loggerFrom(ctx) == nil)

	handle(ctx, "/a")
	handle(ctx, "/b")

	fmt.Println(loggerFrom(ctx) == nil)

	f := func(ctx context.Context) {
		ctx = withLogger(ctx, PrefixLogger{"closure: "})
		logf(ctx, "hi")
	}
	f(ctx)
	fmt.Println(loggerFrom(ctx) == nil)
}
