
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
            viewChat(recipentname)
            break;
        case url === `/signup`:
            register();
            break
        case url ===`/logout`:
            logout();
            break;
        default:
            document.body.innerHTML = '<h1>404 Not Found</h1>';
    }
};
