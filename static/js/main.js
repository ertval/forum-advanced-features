// Forum Application JavaScript
'use strict';

// === DROPDOWN MENU ===
// The script is loaded at the end of body, so DOM is already ready
(function() {
    const userMenuBtn = document.getElementById('user-menu-btn');
    const userMenuDropdown = document.getElementById('user-menu-dropdown');
    const userMenuContainer = document.querySelector('.user-menu-container');

    if (userMenuBtn && userMenuDropdown) {
        // Toggle dropdown on button click and set clicked state
        userMenuBtn.addEventListener('click', function(event) {
            event.stopPropagation();
            const opened = userMenuDropdown.classList.toggle('show');
            userMenuBtn.classList.toggle('active', opened);
            userMenuBtn.setAttribute('aria-expanded', opened ? 'true' : 'false');
        });

        // Close dropdown when clicking outside
        document.addEventListener('click', function(event) {
            if (userMenuContainer && !userMenuContainer.contains(event.target)) {
                userMenuDropdown.classList.remove('show');
                userMenuBtn.classList.remove('active');
                userMenuBtn.setAttribute('aria-expanded', 'false');
            }
        });

        // Close dropdown when pressing Escape
        document.addEventListener('keydown', function(event) {
            if (event.key === 'Escape') {
                userMenuDropdown.classList.remove('show');
                userMenuBtn.classList.remove('active');
                userMenuBtn.setAttribute('aria-expanded', 'false');
            }
        });
    }
})();

// === NOTIFICATION BADGE ===
(function() {
    const notificationBadges = document.querySelectorAll('[data-notification-badge]');
    if (!notificationBadges.length) {
        return;
    }

    function updateBadges(unreadCount) {
        const safeCount = Number.isFinite(unreadCount) && unreadCount > 0 ? unreadCount : 0;
        const displayCount = safeCount > 99 ? '99+' : String(safeCount);

        notificationBadges.forEach(function(badge) {
            if (safeCount > 0) {
                badge.textContent = displayCount;
                badge.hidden = false;
                badge.setAttribute('aria-label', 'Unread notifications: ' + displayCount);
                return;
            }

            badge.textContent = '0';
            badge.hidden = true;
            badge.removeAttribute('aria-label');
        });
    }

    // Check if we are on the activity page — if so, mark all as read
    // Note: We do NOT mark as read on /notifications page - user should manually mark them
    var isActivityPage = window.location.pathname === '/activity';

    function fetchAndUpdate() {
        return window.api.request('/api/notifications')
            .then(function(payload) {
                var unreadCount = 0;
                if (typeof payload.unread_count === 'number') {
                    unreadCount = payload.unread_count;
                } else if (Array.isArray(payload.notifications)) {
                    unreadCount = payload.notifications.reduce(function(total, notification) {
                        if (notification && notification.is_read === false) {
                            return total + 1;
                        }
                        return total;
                    }, 0);
                }

                // Only on the activity page, mark all notifications as read
                if (isActivityPage && unreadCount > 0) {
                    return window.api.request('/api/notifications/read-all', { method: 'PUT' })
                        .then(function() {
                            updateBadges(0);
                            return unreadCount;
                        })
                        .catch(function() {
                            updateBadges(unreadCount);
                            return unreadCount;
                        });
                } else {
                    updateBadges(unreadCount);
                    return unreadCount;
                }
            })
            .catch(function() {
                updateBadges(0);
                return 0;
            });
    }

    // Initial fetch
    fetchAndUpdate();

    // Poll for new notifications every 30 seconds
    setInterval(fetchAndUpdate, 30000);

    // Expose update function globally for manual triggers
    window.updateNotificationBadge = fetchAndUpdate;
})();

// === CLICKABLE CARDS ===
(function() {
    document.addEventListener('click', function(event) {
        // Find the closest clickable-card ancestor
        const card = event.target.closest('.clickable-card');
        if (!card) return;
        
        // Don't navigate if clicking on a link, button, or category tag
        const target = event.target;
        if (target.tagName === 'A' || 
            target.tagName === 'BUTTON' || 
            target.closest('a') || 
            target.closest('button') ||
            target.classList.contains('category-tag') ||
            target.classList.contains('category-tag-compact')) {
            return;
        }
        
        // Navigate to the post detail page
        const href = card.getAttribute('data-href');
        if (href) {
            window.location.href = href;
        }
    });
})();

// === AVATAR PREVIEW ===
(function() {
    var avatarInput = document.getElementById('avatar');
    var previewContainer = document.getElementById('avatar-preview');
    var previewImg = document.getElementById('avatar-preview-img');

    if (avatarInput && previewContainer && previewImg) {
        avatarInput.addEventListener('change', function() {
            var file = this.files && this.files[0];
            if (!file) {
                previewContainer.style.display = 'none';
                return;
            }

            if (!file.type.match(/^image\/(jpeg|png|gif|webp)$/)) {
                previewContainer.style.display = 'none';
                return;
            }

            var reader = new FileReader();
            reader.onload = function(e) {
                previewImg.src = e.target.result;
                previewContainer.style.display = 'block';
            };
            reader.readAsDataURL(file);

            // Update file name display
            var fileNameSpan = avatarInput.closest('.file-input-wrapper');
            if (fileNameSpan) {
                var span = fileNameSpan.querySelector('.file-name');
                if (span) {
                    span.textContent = file.name;
                }
            }
        });
    }

    // === AVATAR REMOVAL ===
    var removeBtn = document.getElementById('remove-avatar-btn');
    var deleteField = document.getElementById('delete_avatar');

    if (removeBtn && deleteField) {
        removeBtn.addEventListener('click', function() {
            if (!confirm('Remove your avatar and revert to default?')) {
                return;
            }
            deleteField.value = 'true';
            removeBtn.closest('form').submit();
        });
    }
})();
