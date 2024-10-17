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


        const infoContainer = document.createElement('div');
        infoContainer.className = 'info-container'; 
    
        const createdBy = document.createElement('span');
        createdBy.textContent = 'Created by: X';
        
        const createdAt = document.createElement('span');
        createdAt.textContent = 'Created At: 1970/1/1';
        
        const categories = document.createElement('span');
        categories.textContent = 'Categories: sport';
    
        // Append elements to the info container
        infoContainer.appendChild(createdBy);
        infoContainer.appendChild(createdAt);
        infoContainer.appendChild(categories);
    
        postSection.appendChild(infoContainer);




    const postTitle = document.createElement('h1');
    postTitle.classList.add('text-center');
    postTitle.textContent = targetPost.post_title;
    const postContent = document.createElement('p');
    postContent.textContent = targetPost.post_content;
    postSection.appendChild(postTitle);
    postSection.appendChild(postContent);
    
    // {{ edit_1 }}: Move comment form section inside post section
    const commentFormSection = document.createElement('div');
    commentFormSection.className = 'comment-form-section';
    
    const formTitle = document.createElement('h2');
    formTitle.textContent = 'Add a comment';
    commentFormSection.appendChild(formTitle);

    const form = document.createElement('form');
    form.action = 'post';

    // {{ edit_1 }}: Updated textarea structure
    const inputRow = document.createElement('div');
    inputRow.className = 'input-row';

    const inputGroup = document.createElement('div');
    inputGroup.className = 'input-group';

    const label = document.createElement('label');
    label.setAttribute('for', 'post-content');
    label.textContent = 'Content';

    const textarea = document.createElement('textarea');
    textarea.id = 'post-content';
    textarea.name = 'post-content';
    textarea.placeholder = 'Enter your post content';
    textarea.rows = 4;

    inputGroup.appendChild(label);
    inputGroup.appendChild(textarea);
    inputRow.appendChild(inputGroup);
    form.appendChild(inputRow);
    // {{ edit_1 }}: End of changes

    const submitButton = document.createElement('button');
    submitButton.type = 'submit'; // Set the type to submit
    submitButton.className = 'button'; // Add the class for styling
    submitButton.innerHTML = `
        <span></span>
        <span></span>
        <span></span>
        <span></span>
        Add
    `;
    form.appendChild(submitButton);

    commentFormSection.appendChild(form);
    postSection.appendChild(commentFormSection); // Append to postSection instead of contentArea
    // {{ edit_1 }}: End of changes

    contentArea.appendChild(postSection);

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
