package main

import (
	"context"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	"github.com/sachinms27/go-dig/frontend-svc/internal/api"
	"github.com/sachinms27/go-dig/frontend-svc/internal/db"
	"os"
	"os/signal"
	"syscall"

	"github.com/sachinms27/go-dig/frontend-svc/docs"
)

const (
	product     = "go-dig"
	component   = "frontend-svc"
	version     = "1.0"
	environment = "dev"
)

func main() {
	docs.SwaggerInfo.Version = version

	//listen for signal termination on main routine
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	//Detect app configuration
	cfg := config.Detect()

	//initialize main context
	ctx, cancel := context.WithCancel(context.Background())

	//initialize logger
	logger, _ := log.InitializeLogging(product, component, version, environment, cfg)

	ctx = logger.NewContext(ctx)

	// print current version
	logger.Info("starting up API...", log.String("version", version))

	// connect to DB
	logger.Info("try connecting to DB...")

	dbClient := &db.Client{}
	if err := dbClient.Connect(cfg); err != nil {
		logger.Error("couldn't connect to DB", log.Error(err))
		os.Exit(1)
	}

	//initialize http server
	logger.Info("starting http server...")
	s, err := api.NewServer(cfg)
	if err != nil {
		logger.Error("failed to initialize http server", log.Error(err))
		os.Exit(1)
	}

	//start http server in background
	go func() {
		if err = s.Start(ctx, dbClient); err != nil {
			logger.Error("failed to start http server", log.Error(err))
			os.Exit(1)
		}
	}()

	<-c
	logger.Info("gracefully shutting down")
	//cancel context
	cancel()

	os.Exit(0)
}
