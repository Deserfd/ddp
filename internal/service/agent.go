package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Deserfd/ddp/internal/honeytoken"
	"github.com/Deserfd/ddp/internal/logger"
	"github.com/Deserfd/ddp/internal/model"
	"github.com/Deserfd/ddp/internal/storage"
)

type Service struct {
	repo   *storage.Repository
	logger *logger.ActivationLogger
	tokens *honeytoken.Manager
}

func New(repo *storage.Repository, logger *logger.ActivationLogger, tokens *honeytoken.Manager) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
		tokens: tokens,
	}
}

func (s *Service) Place(ctx context.Context, req honeytoken.PlaceRequest) (model.Honeytoken, error) {
	token, err := s.tokens.Place(req)
	if err != nil {
		return model.Honeytoken{}, err
	}

	if err := s.repo.InsertToken(ctx, &token); err != nil {
		return model.Honeytoken{}, err
	}

	return token, nil
}

func (s *Service) Check(ctx context.Context) ([]model.CheckResult, error) {
	tokens, err := s.repo.ListTokens(ctx)
	if err != nil {
		return nil, err
	}

	results := make([]model.CheckResult, 0, len(tokens))
	for _, token := range tokens {
		result := s.tokens.Check(token)
		if result.Token.LastCheckAt == nil {
			now := time.Now().UTC()
			result.Token.LastCheckAt = &now
			result.Token.UpdatedAt = now
		}

		if err := s.repo.UpdateTokenState(ctx, &result.Token); err != nil {
			result.Err = joinErrors(result.Err, err)
		}

		if result.Changed {
			logErr := s.logger.Log(model.ActivationEvent{
				Timestamp: time.Now().UTC(),
				Type:      result.Token.Type,
				Name:      result.Token.Name,
				Action:    result.Action,
				Status:    result.Token.Status,
			})
			if logErr != nil {
				result.Err = joinErrors(result.Err, fmt.Errorf("write activation log: %w", logErr))
			}
		}

		results = append(results, result)
	}

	return results, nil
}

func (s *Service) List(ctx context.Context) ([]model.Honeytoken, error) {
	return s.repo.ListTokens(ctx)
}

func joinErrors(left, right error) error {
	switch {
	case left == nil:
		return right
	case right == nil:
		return left
	default:
		return fmt.Errorf("%v; %w", left, right)
	}
}
