window.onload = function() {
    alert("refreshed")
};
let isRefreshing = false;
window.addEventListener('beforeunload', function (event) {
    isRefreshing = true; 
    event.returnValue = 'Are you sure you want to leave?';
});
window.addEventListener('load', function () {
    if (isRefreshing) {
        alert("The page has been refreshed!");
    }
});
