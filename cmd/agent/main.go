package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	agentcfg "github.com/KeLeQuantSaas/KeLeQuantSaas/internal/agent/config"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/agent/exchange"
	agentws "github.com/KeLeQuantSaas/KeLeQuantSaas/internal/agent/ws"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfgPath := "config.agent.yaml"
	if p := os.Getenv("QS_AGENT_CONFIG"); p != "" {
		cfgPath = p
	}

	cfg, err := agentcfg.Load(cfgPath)
	if err != nil {
		logger.Fatal("Failed to load agent config", zap.Error(err))
	}

	binanceClient := exchange.NewBinanceClient(
		cfg.Exchange.APIKey,
		cfg.Exchange.SecretKey,
		cfg.Exchange.Sandbox,
	)

	client := agentws.NewAgentClient(agentws.AgentClientConfig{
		SaaSURL:  cfg.SaaSURL,
		Email:    cfg.Email,
		Password: cfg.Password,
		Exchange: binanceClient,
		Logger:   logger,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go client.Run(ctx)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Agent shutting down...")
	cancel()
}
