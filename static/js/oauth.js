// OAuth JavaScript functions for GitHub and Google login
'use strict';

/**
 * startOAuth initiates the OAuth flow for the given provider.
 * @param {string} provider - The OAuth provider ('github' or 'google')
 */
function startOAuth(provider) {
    // Redirect to OAuth initiation endpoint (page-based flow)
    // This will set state cookie and redirect to the provider
    window.location.href = '/oauth/' + provider;
}

/**
 * displayOAuthError shows an error message from OAuth flow.
 * @param {string} message - The error message to display
 */
function displayOAuthError(message) {
    const formErrors = document.getElementById('form-errors');
    if (formErrors) {
        // SECURITY: Escape error message to prevent XSS
        formErrors.innerHTML = '<p class="error">' + window.escapeHtml(message) + '</p>';
    } else {
        // Fallback: show alert
        alert(message);
    }
}

/**
 * checkOAuthCallback checks if we're on an OAuth callback page and handles it.
 */
function checkOAuthCallback() {
    const urlParams = new URLSearchParams(window.location.search);
    const error = urlParams.get('error');
    const errorDescription = urlParams.get('error_description');

    if (error) {
        const errorMessage = errorDescription || error;
        displayOAuthError('OAuth error: ' + errorMessage);
        // Clear the URL parameters
        window.history.replaceState({}, document.title, window.location.pathname);
    }
}

// Attach event listeners to OAuth buttons when DOM is ready
document.addEventListener('DOMContentLoaded', function() {
    // GitHub login button
    const githubBtn = document.getElementById('github-login-btn');
    if (githubBtn) {
        githubBtn.addEventListener('click', function() {
            startOAuth('github');
        });
    }

    // Google login button
    const googleBtn = document.getElementById('google-login-btn');
    if (googleBtn) {
        googleBtn.addEventListener('click', function() {
            startOAuth('google');
        });
    }

    // GitHub register button
    const githubRegisterBtn = document.getElementById('github-register-btn');
    if (githubRegisterBtn) {
        githubRegisterBtn.addEventListener('click', function() {
            startOAuth('github');
        });
    }

    // Google register button
    const googleRegisterBtn = document.getElementById('google-register-btn');
    if (googleRegisterBtn) {
        googleRegisterBtn.addEventListener('click', function() {
            startOAuth('google');
        });
    }

    // Check for OAuth callback errors
    checkOAuthCallback();
});
