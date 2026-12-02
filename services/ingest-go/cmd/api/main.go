package main
import (
	"os"
	"log/slog"
)
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)) /*os.Stdout: Writes logs to standard output—a core Docker/cloud practice (12-Factor App) so containers capture logs automatically without writing log files to disk.*/	
	logger.Info("sentinel ingestion servive initialised")
}