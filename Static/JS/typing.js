function initializeTypingHandler(receiverId) {
    const chatMessageInput = document.getElementById("chatMessage");
    const receiver = receiverId;
    let typingTimeout;
    let isTyping = false;

    chatMessageInput.addEventListener("keydown", () => {
        if (!isTyping) {
            sendTypingStatus(true, receiver);
            isTyping = true;
        }

        clearTimeout(typingTimeout);
    });

    chatMessageInput.addEventListener("keyup", () => {
        clearTimeout(typingTimeout);
        typingTimeout = setTimeout(() => {
            sendTypingStatus(false, receiver);
            isTyping = false;
        }, 1000);
    });

    function resetTimingTypingStatus() {
        sendTypingStatus(false, receiver);
        isTyping = false;
        clearTimeout(typingTimeout);
    };

    function sendTypingStatus(typing, receiver) {
        const typingMessage = {
            message: true,
            "is-typing": typing,
            receiver: receiver
        };

        fetch("/typingInProgress", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify(typingMessage)
        })
        .then(response => {
            if (!response.ok) {
                console.log(response);
                console.error("Failed to send typing status");
            }
        })
        .catch(error => {
            console.error("Error sending typing status:", error);
        });
    }

    return resetTimingTypingStatus;
}
