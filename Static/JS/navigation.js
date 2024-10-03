
// this will prevent the refresh and will call the function to change the content of the page
UpdateClickListeners();

const navigateTo = (url) => {
    history.pushState(null, '', url);
    loadPage(url);
};


window.onpopstate = () => {
    loadPage(location.pathname);
};

loadPage(location.pathname);