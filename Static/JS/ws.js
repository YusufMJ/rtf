let socket; // Declare socket variable

function initializeWebSocket() {
    socket = new WebSocket('ws://localhost:2004/ws');

    socket.onopen = function (event) {
        console.log('Connected to WebSocket Server');
    };

    socket.onmessage = function (event) {
        const msg = JSON.parse(event.data);
        if (msg.message) {

            console.log(msg.type);

            if (msg.type === 'connected') {
                console.log('Successfully connected to the WebSocket server.');
                return; 
            }

            if (msg.type === 'onlineusers') {
                console.log('Online users:', msg);
                updateOnlineUsersList(msg.onlineusers); 
                return;
            }

            if (msg.type === 'chatMessage') {
                console.log(msg)
                console.log("hello")
                const chatMessagesDiv = document.querySelector('.chat-messages'); 
                if (chatMessagesDiv) { 
                    addChatMessage(msg, chatMessagesDiv, window.location.pathname.split('/').pop(), false);
                    scrollReset(false);
                } else {
                    console.error('chatMessagesDiv not found'); 
                }
                return;
            }

            if ((window.location.pathname === '/') && (msg.type == 'post')) {
                setTimeout(function () {
                    createAndAppendPost(msg.post, document.querySelector('.posts-container'));
                    UpdateClickListeners();
                }, 1000);
            }

            if ((msg.type == 'comment') && urlContainsKeyword('post/'+msg.postid)) {
                setTimeout(function () {
                    createAndAppendComment(msg.comment, document.querySelector('.comments-section'));
                }, 100);
            }
        }
    };

    socket.onclose = function (event) {
        console.log('Disconnected from WebSocket server');

        // setTimeout(initializeWebSocket, 5000); // Uncomment to enable auto-reconnect
    };
}

function sendUpdatePostRequest(str) {
    const msg = {
        message: true,
        type: str
    };
    socket.send(JSON.stringify(msg));
}


initializeWebSocket();

function updateOnlineUsersList(users) {
    const userListElement = document.getElementById('chatListContainer'); 
    userListElement.innerHTML = '';

    
    users.forEach((username) => {
    const userDiv = document.createElement("div");
  
    const userLink = document.createElement("a");
    userLink.href = `/chat/${username}`;
    userLink.dataset.link = "";
    userLink.className = "links userlist";
    userLink.textContent = username;
  
    userDiv.appendChild(userLink);
  
    chatListContainer.appendChild(userDiv);
  });

}


function urlContainsKeyword(keyword) {
    return window.location.href.includes(keyword);
}