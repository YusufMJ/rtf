// take posts from the server.
// you will have create /getposts main.go
// you wiil go to handlers folder.
// you will have to go to the database folder and create a GetPosts func
// you will use this function in the handler.
// return it as json.

// use fetch /getposts and get the posts in the client browser.

// use it to create html elements with the posts. (this will be done in js maube
//)

// Fetch posts from the server

async function fetchPosts() {
    try {
        const response = await fetch('/getposts'); 
        if (!response.ok) {
            throw new Error('Failed to fetch posts');
        }
        const posts = await response.json();
        console.log(posts)
        displayPosts(posts); 
    } catch (error) {
        console.error('Error:', error);
    }
}

function displayPosts(posts) {
    const mainElement = document.querySelector('main'); 

    mainElement.innerHTML = '';

    // Check if posts are null or empty
    if (!posts || posts.length === 0) {
        const noPostsElement = document.createElement('p');
        noPostsElement.textContent = 'No posts available.';
        mainElement.appendChild(noPostsElement);
        return; 
    }
    
    posts.forEach(post => {
        const postElement = document.createElement('div'); 
        postElement.classList.add('post');

        const titleElement = document.createElement('h2');
        titleElement.textContent = post.post_title;

        const contentElement = document.createElement('p');
        contentElement.textContent = post.post_content;

        postElement.appendChild(titleElement);
        postElement.appendChild(contentElement);

        mainElement.appendChild(postElement);
    });
}

document.addEventListener('DOMContentLoaded', fetchPosts);
