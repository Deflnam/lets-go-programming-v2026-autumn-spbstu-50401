package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/Deflnam/task-5/pkg/conveyer"
	"github.com/Deflnam/task-5/pkg/handlers"
)

const (
	bufferSize      = 8
	expectedOutputs = 3
	runTimeout      = 5 * time.Second
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	conv := conveyer.New(bufferSize)
	conv.RegisterSeparator(handlers.SeparatorFunc, "input", []string{"branch_a", "branch_b"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"branch_a", "branch_b"}, "merged")
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "merged", "output")

	errCh := make(chan error, 1)

	go func() {
		errCh <- conv.Run(ctx)
	}()

	payloads := []string{
		"first payload",
		"filtered out: no multiplexer",
		"decorated: second payload",
		"third payload",
	}

	for _, item := range payloads {
		if err := conv.Send("input", item); err != nil {
			logger.Error("failed to send payload", slog.Any("error", err))

			return
		}
	}

	for i := 0; i < expectedOutputs; i++ {
		msg, err := conv.Recv("output")
		if err != nil {
			logger.Error("failed to receive message", slog.Any("error", err))

			return
		}

		logger.Info("received message", slog.String("data", msg))
	}

	cancel()

	if err := <-errCh; err != nil {
		logger.Error("conveyer stopped with error", slog.Any("error", err))

		return
	}

	tail, err := conv.Recv("output")
	if err != nil {
		logger.Error("failed to read closed channel", slog.Any("error", err))

		return
	}

	logger.Info("channel state after stop", slog.String("data", tail))
}
