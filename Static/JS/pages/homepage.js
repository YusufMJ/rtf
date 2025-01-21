let allposts = []

async function homepage() {
    const allposts = await fetchPosts();

    if (allposts === null || allposts === undefined) {
        displayPosts("You are not authorized, please login to view the posts", false);
        showHeader(false);
        return
    } if (allposts.length === 0) {
        displayPosts("No posts available.", false);
    } else {
        console.log(allposts);
        displayPosts(allposts, true);
    }
}

async function fetchPosts() {
    const response = await fetch('/getposts');
    
    if (!response.ok || response.status === 401) {
        return null;
    }

    const posts = await response.json();


    if (response.status === 200 && posts===null){
        return [];
    }

    console.log("pososo", posts)
    return posts;
}


function displayPosts(posts, authed) {
    const mainElement = document.querySelector('.page-content'); 

    mainElement.innerHTML = '';

    if (!authed){
        mainElement.innerText = posts;
        return
    }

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
        createAndAppendPost(post, PostsContainer);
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
    updateHoverEffect();
}

function handleLinkClick(e) {
    e.preventDefault();
    navigateTo(this.getAttribute('href'));
}

function createAndAppendPost(post, destination) {
    const postElement = document.createElement('div');
    postElement.classList.add('post');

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
    viewElement.href = `/post/${post.id}`;
    viewElement.setAttribute("data-link", "");

    postElement.appendChild(titleElement);
    postElement.appendChild(contentElement);
    postElement.appendChild(viewElement);
    
    destination.insertBefore(postElement, destination.firstChild);
}