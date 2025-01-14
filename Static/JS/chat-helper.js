

async function doesUserExist(user) {
    const response = await fetch('/doesUserExist?user=' + user);
    alert(response.status)
    if (response.ok) {
        throw new Error('Failed to find user ' + user); 
    }
    const res = await response.json();
    return res;  
}
