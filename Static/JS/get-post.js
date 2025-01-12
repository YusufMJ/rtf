// take posts from the server.
// you will have create /getposts main.go
// you wiil go to handlers folder.
// you will have to go to the database folder and create a GetPosts func
// you will use this function in the handler.
// return it as json.

// use fetch /getposts and get the posts in the client browser.

// use it to create html elements with the posts. (this will be done in js maube
//)

// Fetch posts from the server

async function fetchPosts() {
    try {
        const response = await fetch('/getposts'); 
        if (!response.ok || response.status==401) {
            throw new Error('Failed to fetch posts');
        }
        const posts = await response.json();
        return posts
    } catch (error) {
        console.error('Error:', error);
    }
}



async function fetchPostById(id) {
    const response = await fetch('/getpostdetails?post_id=' + id);
    if (!response.ok) {
        throw new Error('Failed to fetch post with id ' + id); 
    }
    const post = await response.json();
    return post;  
}

async function fetchCommentsById(id) {
    const response = await fetch('/getcomments?post_id=' + id);
    if (!response.ok) {
        throw new Error('Failed to fetch post with id ' + id); 
    }
    const comments = await response.json();
    return comments;  
}