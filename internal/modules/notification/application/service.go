// [OPTIONAL FEATURE: forum-advanced-features]
// Package application implements notification service business logic.
package application

import (
	"context"
	"forum/internal/modules/notification/domain"
	"forum/internal/modules/notification/ports"
	"time"
)

// Service implements the NotificationService interface.
type Service struct {
	notificationRepo ports.NotificationRepository
}

// NewService creates a new notification service.
func NewService(notificationRepo ports.NotificationRepository) *Service {
	return &Service{notificationRepo: notificationRepo}
}

// CreateNotification creates a new notification for a user.
// Implements deduplication: if the same actor triggers the same type of notification
// on the same target, it updates the existing notification instead of creating a new one.
func (s *Service) CreateNotification(ctx context.Context, userID, actorID int, notifType, message string, targetPublicID string) error {
	if userID <= 0 || actorID <= 0 {
		return domain.ErrInvalidUserID
	}

	if targetPublicID == "" {
		return domain.ErrInvalidTarget
	}

	switch notifType {
	case domain.TypeLike, domain.TypeDislike, domain.TypeComment, domain.TypeReply:
	default:
		return domain.ErrInvalidNotificationType
	}

	// Check for existing notification (deduplication)
	// The repository handles resolving the target ID internally
	existing, err := s.notificationRepo.FindExistingByPublicID(ctx, userID, actorID, targetPublicID, notifType)
	if err != nil {
		return err
	}

	if existing != nil {
		// Update existing notification instead of creating a new one
		// This prevents spam when the same user likes/dislikes multiple times
		existing.Message = message
		return s.notificationRepo.UpdateMessageAndResetRead(ctx, existing)
	}

	notification := &domain.Notification{
		UserID:         userID,
		ActorID:        actorID,
		Type:           notifType,
		Message:        message,
		IsRead:         false,
		CreatedAt:      time.Now().Local(), // Always use local time consistently
		PublicTargetID: targetPublicID,
	}

	return s.notificationRepo.Create(ctx, notification)
}

// GetUserNotifications retrieves all notifications for a user.
func (s *Service) GetUserNotifications(ctx context.Context, userID int) ([]*domain.Notification, error) {
	return s.notificationRepo.GetByUserID(ctx, userID)
}

// MarkAsRead marks a notification as read by its public UUID.
// userID scopes the update to the notification owner for security.
func (s *Service) MarkAsRead(ctx context.Context, userID int, notificationPublicID string) error {
	return s.notificationRepo.MarkAsReadByPublicID(ctx, userID, notificationPublicID)
}

// MarkAllAsRead marks all notifications as read for a user.
func (s *Service) MarkAllAsRead(ctx context.Context, userID int) error {
	if userID <= 0 {
		return domain.ErrInvalidUserID
	}
	return s.notificationRepo.MarkAllAsReadByUserID(ctx, userID)
}

// CountUnread returns the number of unread notifications for a user.
func (s *Service) CountUnread(ctx context.Context, userID int) (int, error) {
	if userID <= 0 {
		return 0, domain.ErrInvalidUserID
	}
	return s.notificationRepo.CountUnread(ctx, userID)
}
