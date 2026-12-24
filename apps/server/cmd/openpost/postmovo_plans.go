package main

import (
	"log"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// planServices returns PostMovo's plans and the checkout that sells them. Both
// are nil on an instance without plans, and the checkout is nil until Paddle's
// keys are set. Every role needs to know whether plans are on sale: the worker
// stops posts of organizations without one.
func planServices(cfg *config.Config, db *bun.DB) (*postmovoplans.Service, *postmovobilling.Service) {
	if !cfg.PostmovoPlans {
		return nil, nil
	}
	plans := postmovoplans.NewService(db)
	billing, err := postmovobilling.NewService(plans, postmovobilling.Config{
		APIKey: cfg.PaddleAPIKey, APIBaseURL: cfg.PaddleAPIBaseURL, Environment: cfg.PaddleEnvironment,
		ClientToken: cfg.PaddleClientToken, WebhookSecret: cfg.PaddleWebhookSecret,
	})
	if err != nil {
		log.Printf("Paid plans are not on sale: %v", err)
	}
	if billing != nil {
		plans.Sell(cfg.PostmovoFreePlanEnds)
	}
	return plans, billing
}
