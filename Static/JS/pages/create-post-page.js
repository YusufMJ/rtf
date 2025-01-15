async function createPost() {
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
                    
                      <div class="input-row">
                        <div class="input-group" id="categories-container" style="display:block;">
                            <div style="font-size: 14px;color: #a0a0ff;padding-bottom:13px;">Categories</div>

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

    try {
        cats = await fetchCategories(); 
        console.log(cats);
        appendCategories(cats, document.getElementById("categories-container"));
    } catch (error) {
        console.error('Error fetching cats:', error);
        document.getElementById("categories-container").innerText ="error fetching categories"
    }

    function appendCategories(cats, target) {
        let rowDiv;
        cats.forEach((cat, index) => {
            if (index % 2 === 0) {
                rowDiv = document.createElement('div');
                rowDiv.className = 'input-row';
                target.appendChild(rowDiv);
            }
            let catElement = document.createElement('input');
            catElement.type = 'checkbox';
            catElement.value = cat.id;
            catElement.name = 'category';
            catElement.id = `category-${cat.id}`;
            catElement.classList.add('hidden-checkbox');

            let catName = document.createElement('label');
            catName.innerText = cat.post_category;
            catName.setAttribute('for', catElement.id);
            catName.classList.add('checkbox-label');

            catName.addEventListener('click', () => {
                // catElement.checked = !catElement.checked;
                catName.classList.toggle('checked');
            });

            rowDiv.appendChild(catName);
            rowDiv.appendChild(catElement);
        });
    }

    UpdateClickListeners();
}
