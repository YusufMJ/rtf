
async function viewContent(postId) {
    
    let targetPost = allposts[postId - 1];
    if (targetPost === undefined) {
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
    contentArea.classList.add('mg-center');

    // Create post section
    const postSection = document.createElement('div');
    postSection.className = 'post-section';
    const postTitle = document.createElement('h1');
    postTitle.classList.add('text-center');
    postTitle.textContent = targetPost.post_title;
    const postContent = document.createElement('p');
    postContent.textContent = targetPost.post_content;
    postSection.appendChild(postTitle);
    postSection.appendChild(postContent);
    contentArea.appendChild(postSection);

    // Create comment form section
    const commentFormSection = document.createElement('div');
    commentFormSection.className = 'comment-form-section';
    
    const formTitle = document.createElement('h2');
    formTitle.textContent = 'Add a comment';
    commentFormSection.appendChild(formTitle);

    const form = document.createElement('form');
    form.action = 'post';

    const textarea = document.createElement('textarea');
    form.appendChild(textarea);

    const submitButton = document.createElement('button');
    submitButton.textContent = 'Add';
    form.appendChild(submitButton);

    commentFormSection.appendChild(form);
    contentArea.appendChild(commentFormSection);

    // Create comments section
    const commentsSection = document.createElement('div');
    commentsSection.className = 'comments-section';

    // Example comment
    const comment1 = document.createElement('div');
    comment1.className = 'comment';
    comment1.textContent = 'hello';
    commentsSection.appendChild(comment1);

    contentArea.appendChild(commentsSection);

    // Append the entire content area to the main element
    mainElement.appendChild(contentArea);
}
