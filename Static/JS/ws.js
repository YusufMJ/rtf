let socket; // Declare socket variable

function initializeWebSocket() {
    socket = new WebSocket('ws://localhost:2004/ws');

    socket.onopen = function (event) {
        console.log('Connected to WebSocket Server');
    };

    socket.onmessage = function (event) {
        const msg = JSON.parse(event.data);
        if (msg.message) {
            // Handle the update post functionality here
            // updatePosts();

            console.log(msg.type);

            // Check for the connection message
            if (msg.type === 'connected') {
                console.log('Successfully connected to the WebSocket server.');
                return; // Exit early if it's just a connection message
            }

            // Handle online users list
            if (msg.type === 'onlineusers') {
                console.log('Online users:', msg);
                updateOnlineUsersList(msg.onlineusers); // Call function to update the UI
                return;
            }

            // Handle chat messages
            if (msg.type === 'chatMessage') {
                console.log(msg)
                console.log("hello")
                const chatMessagesDiv = document.querySelector('.chat-messages'); // Get the chat messages div
                if (chatMessagesDiv) { // Check if the element exists
                    addChatMessage(msg, chatMessagesDiv, window.location.pathname.split('/').pop(), false);
                    scrollReset(false);
                } else {
                    console.error('chatMessagesDiv not found'); // Log an error if the element is not found
                }
                return;
            }

            let pageIna = localStorage.getItem("pageIn");
            if (pageIna == null) {
                pageIna = 'home';
            }

            if ((pageIna == 'home') && (msg.type == 'home')) {
                setTimeout(function () {
                    changeContent('profile');
                    changeContent('home');
                }, 1000);
            }

            if ((msg.type == 'view') && pageIna.includes('viewPost')) {
                setTimeout(function () {
                    viewPost(Number(pageIna.split(' ')[1]), initialPosts);
                    loadFromLocalStorage();
                    document.getElementById("comment").focus();
                }, 100);
            }
        }
    };

    socket.onclose = function (event) {
        console.log('Disconnected from WebSocket server');
        // Optionally, you can try to reconnect here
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

// Call this function to initialize the WebSocket connection
initializeWebSocket();

function updateOnlineUsersList(users) {
    const userListElement = document.getElementById('chatListContainer'); // Get the list element
    userListElement.innerHTML = ''; // Clear existing list

    /// Loop over the fake array and create the HTML structure
    users.forEach((username) => {
    // Create a new div
    const userDiv = document.createElement("div");
  
    // Create an anchor tag
    const userLink = document.createElement("a");
    userLink.href = `/chat/${username}`;
    userLink.dataset.link = "";
    userLink.className = "links userlist";
    userLink.textContent = username;
  
    // Append the link to the div
    userDiv.appendChild(userLink);
  
    // Append the div to the chatListContainer
    chatListContainer.appendChild(userDiv);
  });
  

    // Alert the list of online users for debugging
}