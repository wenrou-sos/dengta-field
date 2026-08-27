package main

import (
	"context"
	"dengta-field/internal/app"
	"dengta-field/internal/clock"
	"dengta-field/internal/config"
	"dengta-field/internal/gateway"
	"dengta-field/internal/httpapi"
	"dengta-field/internal/logging"
	"dengta-field/internal/store"
	"dengta-field/internal/worker"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("灯塔·田野启动失败", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)
	persistence, err := store.NewFilePersistence(cfg.DataPath)
	if err != nil {
		return err
	}
	root, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	repository, err := store.Open(root, persistence)
	if err != nil {
		return err
	}
	defer repository.Close()
	application := app.New(repository, clock.Real{}, gateway.NewSimulator(), logger)
	if cfg.SeedDemo {
		seed, err := application.SeedDemo(root)
		if err != nil {
			return err
		}
		logger.Info("演示农场已准备", "farm_id", seed.FarmID, "rollout_id", seed.RolloutID)
	}
	workers := worker.NewManager(application, cfg.WorkerInterval, logger)
	workers.Start(root)
	apiServer := httpapi.New(application, logger)
	httpServer := httpapi.NewHTTP(cfg.Address, apiServer.Handler(), cfg.ReadTimeout, cfg.WriteTimeout)
	serveErrors := make(chan error, 1)
	go func() {
		logger.Info("灯塔·田野开始监听", "address", cfg.Address, "data_path", persistence.Path())
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrors <- err
			return
		}
		serveErrors <- nil
	}()
	select {
	case err := <-serveErrors:
		stop()
		return err
	case <-root.Done():
		logger.Info("收到关闭信号")
	}
	shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(shutdown); err != nil {
		return err
	}
	workers.Wait()
	select {
	case err := <-serveErrors:
		return err
	case <-time.After(time.Second):
		return nil
	}
}
