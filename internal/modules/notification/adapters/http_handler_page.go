// INPUT ADAPTER - HTTP Page Handler
// [OPTIONAL FEATURE: forum-advanced-features]
// Package adapters implements HTTP page handlers for notification endpoints.
package adapters

import (
	"bytes"
	"context"
	"net/http"

	authPorts "forum/internal/modules/auth/ports"
	platformErrors "forum/internal/platform/errors"
)

// RegisterPageRoutes registers all notification page routes with the router.
func (h *HTTPHandler) RegisterPageRoutes(router *http.ServeMux) {
	// Protected page routes (require authentication)
	authMiddleware := h.middlewareProvider.RequireAuth()
	router.Handle("GET /notifications", authMiddleware(http.HandlerFunc(h.NotificationsPage)))
}

// NotificationsPage renders the notifications page for the authenticated user.
func (h *HTTPHandler) NotificationsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user from session
	userPublicID := authPorts.GetUserID(ctx)
	if userPublicID == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get internal user ID from public ID
	user, err := h.userService.GetByPublicID(ctx, userPublicID)
	if err != nil || user == nil {
		platformErrors.RenderErrorPage(w, http.StatusUnauthorized, "", nil)
		return
	}

	// Build current user map for template
	currentUser := h.buildCurrentUser(ctx, user.ID)

	// Get notifications from service
	notifications, err := h.notificationService.GetUserNotifications(ctx, user.ID)
	if err != nil {
		platformErrors.RenderErrorPage(w, http.StatusInternalServerError, "", currentUser)
		return
	}

	// Get unread count
	unreadCount, err := h.notificationService.CountUnread(ctx, user.ID)
	if err != nil {
		unreadCount = 0
	}

	// Prepare template data
	data := map[string]interface{}{
		"Title":        "Notifications",
		"User":         currentUser,
		"ShowFilter":   false,
		"ShowSidebar":  false,
		"Notifications": notifications,
		"UnreadCount":  unreadCount,
	}

	if h.templates == nil {
		platformErrors.RenderErrorPage(w, http.StatusInternalServerError, "templates not configured", currentUser)
		return
	}
	tmpl := h.templates.Lookup("notifications")
	if tmpl == nil {
		platformErrors.RenderErrorPage(w, http.StatusInternalServerError, "template not found", currentUser)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base", data); err != nil {
		platformErrors.RenderErrorPage(w, http.StatusInternalServerError, "", currentUser)
		return
	}
	if _, err := buf.WriteTo(w); err != nil {
		return
	}
}

// buildCurrentUser creates a map with current user data for templates.
func (h *HTTPHandler) buildCurrentUser(ctx context.Context, userID int) map[string]interface{} {
	user, err := h.userService.GetByID(ctx, userID)
	if err != nil || user == nil {
		return nil
	}

	return map[string]interface{}{
		"ID":           user.ID,
		"PublicID":     user.PublicID,
		"Username":     user.Username,
		"Email":        user.Email,
		"Role":         user.Role,
		"PostCount":    user.PostCount,
		"CommentCount": user.CommentCount,
		"ReactionCount": user.ReactionCount,
		"AvatarURL":    user.AvatarURL,
	}
}
