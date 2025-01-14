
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
        case /^\/chat\/\w+$/.test(url): 
            const recipentname = url.split('/').pop();
            const response = await fetch('/doesUserExist?user=' + recipentname);
            if (response.status===400){
                document.querySelector('.page-content').innerHTML = '<h1>User not found</h1>';
                break;
            }
            viewChat(recipentname)
            break;
        case url === `/signup`:
            register();
            break
        case url ===`/logout`:
            logout();
            break;
        default:
            document.querySelector('.page-content').innerHTML = '<h1>404 Not Found</h1>';
    }
};
