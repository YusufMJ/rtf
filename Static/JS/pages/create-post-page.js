function createPost() {
    const mainElement = document.querySelector('.page-content');

    mainElement.innerHTML = '';
    
    mainElement.innerHTML = `
        <div class="form middle">
            <div class="content-area">
                <h1>Create a Post</h1> 
                <form onsubmit="postSubmit(event)" id="post-form" class="form-styling">
                    <div class="input-row">
                        <div class="input-group">
                            <label for="post-title">Title</label>
                            <input id="post-title" name="post-title" type="text" placeholder="Enter your post title">
                        </div>
                    </div>
                    <div class="input-row">
                        <div class="input-group">
                            <label for="post-content">Content</label>
                            <textarea id="post-content" name="post-content" placeholder="Enter your post content" rows="4"></textarea>
                        </div>
                    </div>
                    <div class="secondary-color" id="error_field_cp"></div>
                    <button type="submit" class="button">
                        <span></span>
                        <span></span>
                        <span></span>
                        <span></span>
                        CREATE POST
                    </button>
                </form>
            </div>
        </div>
    `;
    
    UpdateClickListeners();
}
