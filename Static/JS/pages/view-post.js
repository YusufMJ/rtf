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

    // we will use targetPost.id to send a request for category, we will add a function similar to fetchPosts but its FetchPostCategoryById

    const mainElement = document.querySelector('.page-content');

    mainElement.innerHTML = '';

    const contentArea = document.createElement('div');
    contentArea.className = 'content-area';
    contentArea.classList.add('mg-center');
    const postSection = document.createElement('div');
    postSection.className = 'post-section';


    const infoContainer = document.createElement('div');
    infoContainer.className = 'info-container'; 
    
    const createdBy = document.createElement('span');
    createdBy.textContent = 'Created by: X';
        
    const createdAt = document.createElement('span');

    const createdDate = new Date(targetPost.created_at);
    const options = { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' };
    createdAt.textContent = 'Created on ' + createdDate.toLocaleString('en-US', options);
        
    const categories = document.createElement('span');
    // call backend, give me caterigories of this post id 17, we will get back the response of all categories
    const cats = await fetchPostCategories(postId);
    if (cats && cats.categories) {
            categories.textContent = 'Categories: ' + cats.categories;
    } else {
            categories.textContent = 'Categories: None';
    }

    
    infoContainer.appendChild(createdBy);
    infoContainer.appendChild(createdAt);
    infoContainer.appendChild(categories);
    
    postSection.appendChild(infoContainer);




    const postTitle = document.createElement('h1');
    postTitle.classList.add('text-center');
    postTitle.textContent = targetPost.post_title;
    const postContent = document.createElement('p');
    postContent.className = 'include-newlines';
    postContent.textContent = targetPost.post_content;
    postSection.appendChild(postTitle);
    postSection.appendChild(postContent);

    postSection.appendChild(document.createElement('hr'));
    
    const commentFormSection = document.createElement('div');
    commentFormSection.className = 'comment-form-section';
    
    const formTitle = document.createElement('h2');
    formTitle.textContent = 'Add a comment';
    commentFormSection.appendChild(formTitle);

    const form = document.createElement('form');
    form.action = 'post';
    form.className = 'form-styling'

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

    const submitButton = document.createElement('button');
    submitButton.type = 'submit';
    submitButton.className = 'button'; 
    submitButton.innerHTML = `
        <span></span>
        <span></span>
        <span></span>
        <span></span>
        Add
    `;
    form.appendChild(submitButton);

    commentFormSection.appendChild(form);
    postSection.appendChild(commentFormSection); 
    contentArea.appendChild(postSection);


    const commentsSection = document.createElement('div');
    commentsSection.className = 'comments-section';

    // Example comment
    const comment1 = document.createElement('div');
    comment1.className = 'comment include-newlines';
    comment1.textContent = 'yori11: hello';
    commentsSection.appendChild(comment1);
    const comment2 = comment1
    commentsSection.appendChild(comment2);



    contentArea.appendChild(commentsSection);
    mainElement.appendChild(contentArea);
}
