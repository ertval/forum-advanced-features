// Notifications page JavaScript
'use strict';

(function() {
    // Wait for DOM to be ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }

    function init() {
        // Mark notification as read
        var buttons = document.querySelectorAll('.btn-mark-read');
        
        buttons.forEach(function(btn) {
            btn.addEventListener('click', function() {
                const notificationId = this.dataset.notificationId;
                const notificationItem = btn.closest('.notification-item');

                fetch(`/api/notifications/${notificationId}/read`, {
                    method: 'PUT',
                    credentials: 'same-origin'
                })
                .then(function(response) {
                    if (response.ok || response.status === 204) {
                        // Remove the 'unread' class and hide the button
                        if (notificationItem) {
                            notificationItem.classList.remove('notification-unread');
                        }
                        btn.remove();
                        // Update notification badge
                        if (window.updateNotificationBadge) {
                            window.updateNotificationBadge();
                        }
                    }
                })
                .catch(function(error) {
                    console.error('Error marking notification as read:', error);
                });
            });
        });
    }
})();
