async function logout() {
    try {
        const response = await fetch('/logout', {
            method: 'POST', 
            headers: {
                'Content-Type': 'application/json',
            },
        });

        if (response.ok) {
            showHeader(false);
            navigateTo('/signin');
            UpdateClickListeners();
            updateOnlineUsersList()
        } else {
            console.error('Logout failed');
        }
    } catch (error) {
        console.error('Error during logout:', error);
    }
}
