async function homepage() {
    try {
        posts = await fetchPosts(); 
        console.log(posts);
        displayPosts(posts);
    } catch (error) {
        console.error('Error fetching posts:', error);
    }
}

function displayPosts(posts) {
    const mainElement = document.querySelector('.page-content'); 

    mainElement.innerHTML = '';

    // Check if posts are null or empty
    if (!posts || posts.length === 0) {
        const noPostsElement = document.createElement('p');
        noPostsElement.textContent = 'No posts available.';
        mainElement.appendChild(noPostsElement);
        return; 
    }

    let PostsContainer = document.createElement('div')
    PostsContainer.classList.add('posts-container')
    
    posts.forEach(post => {
        const postElement = document.createElement('div'); 
        postElement.classList.add('post');

        const titleElement = document.createElement('h2');
        titleElement.textContent = post.post_title;

        const contentElement = document.createElement('p');
        contentElement.textContent = post.post_content;

        postElement.appendChild(titleElement);
        postElement.appendChild(contentElement);

        PostsContainer.appendChild(postElement);
    });

    mainElement.appendChild(PostsContainer)
}

