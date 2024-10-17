let allposts = []

async function homepage() {
    try {
        allposts = await fetchPosts(); 
        console.log(allposts);
        displayPosts(allposts);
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

        // Add spans for animation
        for (let i = 0; i < 4; i++) {
            const span = document.createElement('span');
            postElement.appendChild(span);
        }

        const titleElement = document.createElement('h2');
        titleElement.textContent = post.post_title;

        const contentElement = document.createElement('p');
        contentElement.textContent = post.post_content;

        const viewElement = document.createElement('a');
        viewElement.textContent = "view more";
        viewElement.href="/post/"+post.id;
        viewElement.setAttribute("data-link", "");

        postElement.appendChild(titleElement);
        postElement.appendChild(contentElement);
        postElement.appendChild(viewElement);

        PostsContainer.appendChild(postElement);
    });

  
    

    mainElement.appendChild(PostsContainer)  
    UpdateClickListeners();
    updateHoverEffect();
   
}

function UpdateClickListeners() {
    document.querySelectorAll('a[data-link]').forEach(link => {
        link.removeEventListener('click', handleLinkClick);
    });
    document.querySelectorAll('a[data-link]').forEach(link => {
        link.addEventListener('click', handleLinkClick);
    });
}

function handleLinkClick(e) {
    e.preventDefault();
    navigateTo(this.getAttribute('href'));
}
