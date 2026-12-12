package service_notifications

import (
	"context"
	"time"

	"Wishlist/internal/core/logger"

	"go.uber.org/zap"
)

type Service struct{ inbox }

func NewService(repo inbox) *Service { return &Service{repo} }

func (s *Service) RunBirthdayReminders(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := s.GenerateBirthdayReminders(ctx); err != nil && ctx.Err() == nil {
			core_logger.FromContext(ctx).Error("generate birthday reminders", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
