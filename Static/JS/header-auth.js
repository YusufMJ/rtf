async function checkAuthorization(route) {
    try {
        const response = await fetch('/getposts');
        console.log("the response status is ", response.status);

        if (response.status === 401) {
            showHeader(false);
            navigateTo('/signin');
            UpdateClickListeners();
            document.getElementById('chatListContainer').classList.add('hidden');
            return
        } else if (response.ok) {
            const posts = await response.json();
            showHeader(true);
        } else {
            throw new Error('Failed to fetch posts');
        }
        navigateTo(route)
        UpdateClickListeners();



    } catch (error) {
        console.error('Error:', error);
        showHeader(false); 
        navigateTo('/signin');
        UpdateClickListeners();
    }
}

function showHeader(isLoggedIn) {
    const header = document.querySelector('header');
    
    header.innerHTML = '';

    if (isLoggedIn) {
        header.innerHTML = `
            <a href="/" data-link class="links">Home</a>
            <a href="/create" data-link class="links">Create Post</a>
            <a href="/logout" data-link class="links">Logout</a>
        `;
    } else {
        header.innerHTML = `
            <a href="/" data-link class="links">Home</a>
            <a href="/signin" data-link class="links">Login</a>
            <a href="/signup" data-link class="links">Register</a>
        `;
    }
    UpdateClickListeners();
}

