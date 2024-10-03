// Function to load content based on the URL
const loadPage = async (url) => {
    switch (true) {
        case url === '/':
            homepage();
            break;
        case url === '/create':
            createPost();
            break;
        case url === '/logout':
            logout();
            break;
        case url === '/signin':
            login();
            break;
        case /^\/post\/\d+$/.test(url): 
            const postId = url.split('/').pop(); 
            viewContent(postId)
            break;
        case '/signin':
            login();
            break;
        case `/signup`:
            register();
            break
        default:
            document.body.innerHTML = '<h1>404 Not Found</h1>';
    }
};

async function viewContent(postId) {
    
    let targetPost = allposts[postId - 1];
    if (targetPost===undefined){
        try {
            allposts = await fetchPosts(); 
            console.log(allposts);
            targetPost = allposts[postId - 1];
        } catch (error) {
            console.error('Error fetching posts:', error);
        }
    }
    const mainElement = document.querySelector('.page-content');

    // Clear existing content
    mainElement.innerHTML = '';

    // Create content area
    const contentArea = document.createElement('div');
    contentArea.className = 'content-area';

    // Create post div
    const postDiv = document.createElement('div');
    postDiv.className = 'post';
    postDiv.textContent = targetPost.post_title;
    contentArea.appendChild(postDiv);

    // Create comment form
    const commentForm = document.createElement('div');
    commentForm.className = 'comment-form';
    
    const formTitle = document.createElement('h1');
    formTitle.textContent = 'Add a comment';
    commentForm.appendChild(formTitle);

    const form = document.createElement('form');
    form.action = 'post';

    const textarea = document.createElement('textarea');
    form.appendChild(textarea);

    const submitButton = document.createElement('button');
    submitButton.textContent = 'Add';
    form.appendChild(submitButton);

    commentForm.appendChild(form);
    contentArea.appendChild(commentForm);

    // Create comments section
    const commentsSection = document.createElement('div');
    commentsSection.className = 'comments';

    const comment1 = document.createElement('div');
    comment1.className = 'comment1';
    comment1.textContent = 'hello';
    commentsSection.appendChild(comment1);

    contentArea.appendChild(commentsSection);

    // Append the entire content area to the main element
    mainElement.appendChild(contentArea);
}