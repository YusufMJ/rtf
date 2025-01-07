let isLoadingMessages = false; // Flag to prevent multiple loads
function viewChat(usernameToBeChattedWith) {
    // Clear the content div to prepare for new chat content
    const contentDiv = document.querySelector('.page-content');
    contentDiv.innerHTML = '';
    // Create a container for the chat
    var chatContainer = document.createElement('div');
    chatContainer.className = 'chat-container'; // Add class for styling
    contentDiv.appendChild(chatContainer); // Append the chat container to the content div
    // Create a div for the chat header
    var chatHeaderDiv = document.createElement('div');
    chatHeaderDiv.className = 'chat-header';
    chatHeaderDiv.innerHTML = `<h2>Chat with ${usernameToBeChattedWith}</h2>`;
    chatContainer.appendChild(chatHeaderDiv); // Append to chat container
    // Create a div for the online users
    var onlineUsersDiv = document.createElement('div');
    onlineUsersDiv.id = 'onlineUsersContainer'; // Set ID for styling
    onlineUsersDiv.innerHTML = '<h3>Online Users:</h3><ul id="onlineUsersList"></ul>'; // Add a header and list
    chatContainer.appendChild(onlineUsersDiv); // Append to chat container
    // Create a div for the chat messages
    var chatMessagesDiv = document.createElement('div');
    chatMessagesDiv.className = 'chat-messages';
    chatContainer.appendChild(chatMessagesDiv); // Append to chat container
    // Load initial messages
    loadOldMessages(usernameToBeChattedWith, chatMessagesDiv);
    // Create a form for sending messages
    var chatForm = document.createElement('form');
    chatForm.className = 'chat-form'; // Add class for styling
    chatForm.onsubmit = function(event) {
        event.preventDefault(); // Prevent the default form submission
        const message = document.getElementById('chatMessage').value;
        fetch('/sendMessage', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ 
                receiver: usernameToBeChattedWith, // Add receiver
                messageContent: message, 
                type: "chatMessage" 
            })
        }).then(response => {
            if (response.ok) {
                document.getElementById('chatMessage').value = ''; // Clear the input field
            }
        });
    };
    chatForm.innerHTML = `
        <input type="text" id="chatMessage" placeholder="Type a message...">
        <button type="submit">Send</button>
    `;
    chatContainer.appendChild(chatForm); // Append to chat container
    // Add scroll event to load more messages with throttling
    chatMessagesDiv.addEventListener('scroll', throttle(function() {
        if (chatMessagesDiv.scrollTop === 0 && !isLoadingMessages) {
            isLoadingMessages = true; // Set loading flag
            loadOldMessages(usernameToBeChattedWith, chatMessagesDiv);
        }
    }, 1000)); // Throttle to 1 second
}
// Throttle function to limit the rate of function execution
function throttle(func, limit) {
    let lastFunc;
    let lastRan;
    return function() {
        const context = this;
        const args = arguments;
        if (!lastRan) {
            func.apply(context, args);
            lastRan = Date.now();
        } else {
            clearTimeout(lastFunc);
            lastFunc = setTimeout(function() {
                if ((Date.now() - lastRan) >= limit) {
                    func.apply(context, args);
                    lastRan = Date.now();
                }
            }, limit - (Date.now() - lastRan));
        }
    };
}

function loadOldMessages(receiver, chatMessagesDiv) {
    // Get the ID of the last message displayed
    const lastMessageDiv = chatMessagesDiv.firstChild;
    const lastMessageId = lastMessageDiv ? lastMessageDiv.dataset.messageId : ''; // Assuming each message div has a data attribute for ID
    console.log("we want message less than id ", lastMessageId)
    fetch(`/loadOldMessages?receiver=${receiver}&lastMessageId=${lastMessageId}`)
        .then(response => response.json())
        .then(messages => {
            messages.forEach(msg => {
                const messageDiv = document.createElement('div');
                messageDiv.dataset.messageId = msg.id; // Set the message ID as a data attribute
                messageDiv.textContent = `${msg.sender} (${new Date(msg.timestamp).toLocaleString()}): ${msg.messageContent}`;
                chatMessagesDiv.prepend(messageDiv); // Add new messages at the top
                console.log("we got these", msg)
            });
        })
        .catch(error => console.error('Error loading messages:', error))
        .finally(() => {
            isLoadingMessages = false; // Reset loading flag after messages are loaded
        });
}
