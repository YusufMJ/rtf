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
                updateOnlineUsersList(msg["cw-user-list"], msg["ncw-user-list"]); 
                return;
            }

            if (msg.type === 'chatMessage') {
                const chatMessagesDiv = document.querySelector('.chat-messages'); 
                if (chatMessagesDiv && (window.location.pathname === '/chat/' + msg.sender || window.location.pathname === '/chat/' + msg.receiver)) { 
                    addChatMessage(msg, chatMessagesDiv, window.location.pathname.split('/').pop(), false);
                    scrollReset(false);
                } else {
                    if (msg.receiver != window.location.pathname.split('/').pop()) {
                        // alert("You have a new message from " + msg.sender);
                        notification(msg.sender);
                        return;
                    }
                    console.error('chatMessagesDiv not found'); 
                }
                return;
            }

            if (msg.type === 'typing') {
                const typingUser = document.getElementById(msg.sender);
                if (typingUser) {
                    if (msg['is-typing']) {
                        typingUser.classList.add('typing-indicator');
                    } else {
                        typingUser.classList.remove('typing-indicator');
                    }
                }
                const chatMessagesTypingDiv = document.getElementById('typing-indicator'); 
                if (chatMessagesTypingDiv && (window.location.pathname === '/chat/' + msg.sender)) { 
                    if (msg['is-typing']) {
                        typingDiv(chatMessagesTypingDiv, msg.sender);
                    } else {
                        removeTypingDiv(chatMessagesTypingDiv);
                    }
                } else {
                    if (msg.sender != window.location.pathname.split('/').pop()) {
                        console.log('we are outside typing so we dont care');
                        return;
                    }
                    console.error('chatMessagesTypingDiv not found'); 
                }

                console.log(chatMessagesTypingDiv && (window.location.pathname === '/chat/' + msg.receiver));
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

        // setTimeout(initializeWebSocket, 5000); 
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

function updateOnlineUsersList(users, users2) {
    const userListElement = document.getElementById('chatListContainer'); 
    userListElement.innerHTML = '';

    if (Array.isArray(users)) {
        users.forEach((username) => {
            const userElement = createUserElement(username.username);
            if (username.online) {
                userElement.classList.add("online");
            }
            userListElement.appendChild(userElement);
        });
    }

    if (Array.isArray(users2)) {
        users2.forEach((username) => {
            const userElement = createUserElement(username.username);
            if (username.online) {
                userElement.classList.add("online");
            }
            userListElement.appendChild(userElement);
        });
    }
    UpdateClickListeners();
}

function createUserElement(username) {
    const userDiv = document.createElement("div");
  
    const userLink = document.createElement("a");
    userLink.href = `/chat/${username}`;
    userLink.dataset.link = "";
    userLink.className = "links userlist";
    userLink.textContent = username;
    userLink.id = username;
  
    userDiv.appendChild(userLink);
    return userDiv;
}


function urlContainsKeyword(keyword) {
    return window.location.href.includes(keyword);
}

function typingDiv(div, sender){
    div.innerText = sender + " is typing";
    div.classList.add('typing-dots');
    div.classList.add('typing-indicator');
}

function removeTypingDiv(div){
    div.innerText = "";
    div.classList.remove('typing-dots');
    div.classList.remove('typing-indicator');
}