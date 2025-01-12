
// this will prevent the refresh and will call the function to change the content of the page
document.addEventListener('DOMContentLoaded', () => {
    UpdateClickListeners();
    updateHoverEffect();
});

const navigateTo = (url) => {
    history.pushState(null, '', url);
    loadPage(url);
    updateHoverEffect();
};


window.onpopstate = () => {
    loadPage(location.pathname);
};

checkAuthorization(location.pathname)
