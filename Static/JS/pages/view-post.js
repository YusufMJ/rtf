async function viewContent(postId) {
    const mainElement = document.querySelector('.page-content');
    
    try {
        const postDetails = await fetchPostById(postId);  
        console.log(postDetails);  

        targetPost = postDetails;
    } catch (error) {
        mainElement.innerHTML = 'Post not found';  
        console.error('Error fetching posts:', error);  
        return
    }
    

    // we will use targetPost.id to send a request for category, we will add a function similar to fetchPosts but its FetchPostCategoryById


    mainElement.innerHTML = '';

    const contentArea = document.createElement('div');
    contentArea.className = 'content-area';
    contentArea.classList.add('mg-center');
    const postSection = document.createElement('div');
    postSection.className = 'post-section';


    const infoContainer = document.createElement('div');
    infoContainer.className = 'info-container'; 
    
    const createdBy = document.createElement('span');
    createdBy.textContent = 'Created by: '+targetPost.username;
        
    const createdAt = document.createElement('span');

    const createdDate = new Date(targetPost.created_at);
    const options = { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' };
    createdAt.textContent = 'Created on ' + createdDate.toLocaleString('en-US', options);
        
    const categories = document.createElement('span');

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
    
    const form = document.createElement('form');
    form.action = 'addcomment';
    form.id = 'comment_form';
    form.className = 'form-styling'
    form.addEventListener('submit', function (event) {
        commentSubmit(event);
    });

    const inputRow = document.createElement('div');
    inputRow.className = 'input-row';

    const inputGroup = document.createElement('div');
    inputGroup.className = 'input-group';

    const label = document.createElement('label');
    label.setAttribute('for', 'post-comment');
    label.textContent = 'Add a comment';

    const textarea = document.createElement('textarea');
    textarea.id = 'post-comment';
    textarea.name = 'post-comment';
    textarea.placeholder = 'comment here!';
    textarea.rows = 4;
    const userIdInput = document.createElement('input');
    userIdInput.type = 'hidden';
    userIdInput.name = 'user-id';
    userIdInput.value = 1;
    const postIdInput = document.createElement('input');
    postIdInput.type = 'hidden';
    postIdInput.name = 'post-id';
    postIdInput.value = postId;

    inputGroup.appendChild(label);
    inputGroup.appendChild(textarea);
    inputGroup.appendChild(userIdInput);
    inputGroup.appendChild(postIdInput);
    inputRow.appendChild(inputGroup);
    form.appendChild(inputRow);

    errorDiv = document.createElement('div');
    errorDiv.id = 'error_field_cp';
    form.appendChild(errorDiv);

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

    try {
        const commentsArray = await fetchCommentsById(postId);  

        if (commentsArray==null){
            commentsSection.innerText="no comments"
            contentArea.appendChild(commentsSection);
            mainElement.appendChild(contentArea);
            return
        }
        
        commentsArray.forEach(element => {
            createAndAppendComment(element, commentsSection);
        });
    } catch (error) {
        // mainElement.innerHTML = 'comment not found';  
        console.error('Error fetching posts:', error);  
        return
    }




    contentArea.appendChild(commentsSection);
    mainElement.appendChild(contentArea);
}

function createAndAppendComment(element, destination) {
    if (destination.innerText=="no comments"){
        destination.innerText="";
    }


    console.log(element);

    let comment = document.createElement('div');
    comment.className = 'comment include-newlines';
    comment.textContent = `${element.user_name}: ${element.post_comment}`;

    const createdDate = new Date(element.created_at);
    const options = { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' };
    comment.title = 'Commented on ' + createdDate.toLocaleString('en-US', options);
    destination.appendChild(comment);
}


