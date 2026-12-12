package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"go.uber.org/zap"
)

func interruptContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt)
}

func writePIDFile(path string) error {
	return fmt.Errorf("--pid-file is not supported on Windows")
}

func removePIDFile(path string, logger *zap.Logger) {
	logger.Warn("--pid-file is not supported on Windows")
}

func registerStopSignal(stopCh chan struct{}, logger *zap.Logger) func() {
	logger.Warn("signal-based stop is not supported on Windows")
	return func() {}
}
