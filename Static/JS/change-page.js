// Function to load content based on the URL
const loadPage = async (url) => {
    switch (url) {
        case '/':
            homepage();
            break;
        case '/create':
            createPost(); 
            break;
        case '/logout':
            logout(); 
            break;
        case '/signin':
            login();
            break;
        default:
            response = '<h1>404 Not Found</h1>';
    }
};