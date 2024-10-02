
// this will prevent the refresh and will call the function to change the content of the page
document.querySelectorAll('a[data-link]').forEach(link => {
    console.log("1")
    link.addEventListener('click', (e) => {
        e.preventDefault();
        navigateTo(link.getAttribute('href'));
    });
});

const navigateTo = (url) => {
    history.pushState(null, '', url);
    loadPage(url);
};


window.onpopstate = () => {
    loadPage(location.pathname);
};

loadPage(location.pathname);