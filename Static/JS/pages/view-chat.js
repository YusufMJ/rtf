let isLoadingMessages = false; 
function viewChat(usernameToBeChattedWith) {
    const contentDiv = document.querySelector('.page-content');
    contentDiv.innerHTML = '';

    // Create a container for the chat
    var chatContainer = document.createElement('div');
    chatContainer.className = 'chat-container post';
    contentDiv.appendChild(chatContainer); 

    
    var chatHeaderDiv = document.createElement('div');
    chatHeaderDiv.className = 'chat-header';
    chatHeaderDiv.innerHTML = `<h2>Chat with ${usernameToBeChattedWith}</h2>`;
    chatContainer.appendChild(chatHeaderDiv); // Append to chat container


    var chatMessagesDiv = document.createElement('div');
    chatMessagesDiv.className = 'chat-messages';
    chatContainer.appendChild(chatMessagesDiv); 
    loadOldMessages(usernameToBeChattedWith, chatMessagesDiv);

    var chatForm = document.createElement('form');
    chatForm.className = 'chat-form'; 

    chatForm.onsubmit = function(event) {
        event.preventDefault(); 
        const message = document.getElementById('chatMessage').value;
        fetch('/sendMessage', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ 
                receiver: usernameToBeChattedWith,
                messageContent: message, 
                type: "chatMessage" 
            })
        }).then(response => {
            if (response.ok) {
                reses();
                document.getElementById('chatMessage').value = ''; 
                return;
            }
            if (response.status === 400) {
                return response.text();
            }
        }).then(errorText => {
            if (errorText) {
                alert('Error sending message: ' + errorText);
            }
        });
    };
    chatForm.innerHTML = `
    <div class="chat-input-container">
        <input type="text" id="chatMessage" placeholder="Type a message..." class="chat-input">
        <button type="submit" class="chat-button">Send</button>
    </div>
    <div class="chat-typing-indicator" id="typing-indicator"></div>
`;



    chatContainer.appendChild(chatForm); 

    let reses = initializeTypingHandler(usernameToBeChattedWith);
    

    chatMessagesDiv.addEventListener('scroll', throttle(function() {
        if (chatMessagesDiv.scrollTop === 0 && !isLoadingMessages) {
            isLoadingMessages = true; 
            loadOldMessages(usernameToBeChattedWith, chatMessagesDiv);
        }
    }, 1000)); 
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
    const lastMessageDiv = chatMessagesDiv.firstChild;
    console.log(lastMessageDiv)
    const lastMessageId = lastMessageDiv ? lastMessageDiv.dataset.messageId : ''; 
    console.log("we want message less than id ", lastMessageId)
    fetch(`/loadOldMessages?receiver=${receiver}&lastMessageId=${lastMessageId}`)
        .then(response => response.json())
        .then(messages => {
            messages.forEach(msg => {
                addChatMessage(msg, chatMessagesDiv, receiver, true);
            });
        })
        .catch(error => console.error('Error loading messages:', error))
        .finally(() => {
            isLoadingMessages = false;
            if (lastMessageDiv==null){
                scrollReset(true);
            } 
        });
}


function scrollReset(top) {
  const chatContainer = document.querySelector(".chat-messages");
  chatContainer.scrollTop = top ? 1 : chatContainer.scrollHeight;
};


function addChatMessage(msg, chatMessagesDiv, receiver, prepend) {
    const messageDiv = document.createElement('div');
    messageDiv.dataset.messageId = msg.id;
    messageDiv.textContent = `${msg.messageContent}`;
    messageDiv.className = 'chat-message';

    const createdDate = new Date(msg.timestamp);
    const options = { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' };
    messageDiv.title = `Sent at: ${createdDate.toLocaleString('en-US', options)} by ${msg.sender}`; 

    if (msg.receiver === receiver) {
        messageDiv.style.alignSelf = "end";
        messageDiv.style.backgroundColor = "rgb(255 241 252 / 80%)";
    }
    prepend ? chatMessagesDiv.prepend(messageDiv) : chatMessagesDiv.appendChild(messageDiv);
}
