function createPost(){
    const mainElement = document.querySelector('.page-content'); 

    mainElement.innerHTML = '';
    
    mainElement.innerHTML = `
        <div class="create-container">
            <div class="card">.</div>
            <div class="form">
                <h1>Create a Post</h1> 
                <form onsubmit="postSubmit(event)" id="post-form">
                    <div class="group-input">
                        <input name="post-title" type="text" value="malkhuza">
                        <input name="post-content" type="text" value="marwa">
                    </div>
                    <div id="error_field_cp"></div>
                    <button type="submit" id="btn">Create</button>
                </form>
            </div>
        </div>
    `;
}