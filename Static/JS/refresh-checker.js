window.onload = function() {
    alert("refreshed")
};
let isRefreshing = false;
window.addEventListener('beforeunload', function (event) {
    isRefreshing = true; // Set the flag when the page is about to unload
    // This will show a generic message in most browsers
    event.returnValue = 'Are you sure you want to leave?'; // Most browsers will ignore this message
});
// Check if the page was refreshed
window.addEventListener('load', function () {
    if (isRefreshing) {
        alert("The page has been refreshed!");
    }
});
