
function notification(sender){
    const notification = document.createElement('div');
    notification.classList.add('notification');
    notification.innerHTML = `${sender} has sent you a message!`;

    document.body.appendChild(notification);
    setTimeout(() => {
      notification.remove();
    }, 3000);
}
