async function fetchCategories() {
    try {
        const response = await fetch('/getcategories'); 
        if (!response.ok) {
            throw new Error('Failed to fetch categories');
        }
        const categories = await response.json();
        return categories
    } catch (error) {
        console.error('Error:', error);
    }
}

async function fetchPostCategories(id) {
    try {
        const response = await fetch('/getpostcategories?post_id='+id); 
        if (!response.ok) {
            throw new Error('Failed to fetch categories');
        }
        const categories = await response.json();
        console.log(categories)
        return categories
    } catch (error) {
        console.error('Error:', error);
    }
}