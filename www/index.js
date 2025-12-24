document.getElementById("send_message").addEventListener("click", sendMessage, false);
document.getElementById("message").addEventListener("keyup", event => {
    if (event.key !== "Enter") return;
    document.getElementById("send_message").click();
    event.preventDefault();
});

function appendMessage(userMessage, outside) {
    const message = userMessage.message
    const user = userMessage.user;
    const message_template = `<div class="chat chat-${outside ? 'start' : 'end'} m-2">
                        <div class="chat-header">
                            <div>${user.name}</div>
                        </div>
                        <div class="chat-image avatar">
                            <div class="w-10 rounded-full">
                                <img
                                        src="${user.image}"
                                        alt=""/>
                            </div>
                        </div>
                        <div class="chat-bubble bg-${outside ? 'gray' : 'green'}-200">${message}</div>
                    </div>`;
    let temp = document.createElement('template');
    temp.innerHTML = message_template;

    const messages = document.getElementById("messages");
    messages.appendChild(temp.content.firstChild);
    messages.scrollTo(0, messages.scrollHeight);
}

function appendConnectedUser(user) {
    const message_template = `<li id="user_${user.id}" class="list-row">
                        <div><img class="size-10 rounded-box object-cover"
                                  src="${user.image}" alt=""/></div>
                        <div class="flex items-center">
                            <div>${user.name}</div>
                        </div>
                    </li>`;
    let temp = document.createElement('template');
    temp.innerHTML = message_template;

    const connectedUsers = document.getElementById("connectedUsers");
    connectedUsers.appendChild(temp.content.firstChild);
    connectedUsers.scrollTo(0, connectedUsers.scrollHeight);
}

function clearConnectedUsers() {
    const connectedUsers = document.getElementById("connectedUsers");
    connectedUsers.replaceChildren();
}

function removeConnectedUser(user) {
    document.getElementById("user_" + user.id).remove();
}

// -----------------------------------------------------------------------------------------
class SocketManager {
    constructor() {
        this.instance = null;
        this.reconnectAttempts = 0;
        this.maxReconnectDelay = 30000; // Max 30 seconds

        this.connect();
    }

    connect() {
        this.instance = new WebSocket('/ws');

        this.instance.onopen = () => {
            console.log('Connection established!');
            clearConnectedUsers();
            this.reconnectAttempts = 0;
        };

        this.instance.onclose = (event) => {
            if (event.wasClean) {
                console.log('Connection closed!');
            } else {
                console.log('Connection closed unexpectedly, reconnecting...');
                this.reconnect();
            }

        };

        this.instance.onmessage = (event) => {
            handleWsMessage(event.data);
        }

        this.instance.onerror = (err) => {
            console.error("Socket encountered error: ", err.message, "Closing socket");
            this.instance.close();
        };
    }

    reconnect() {
        this.reconnectAttempts++;

        // Calculate delay: 2^attempts * 1000ms (1s, 2s, 4s, 8s...)
        const delay = Math.min(Math.pow(2, this.reconnectAttempts) * 1000, this.maxReconnectDelay);

        console.log(`Attempting reconnect in ${delay / 1000} seconds...`);

        setTimeout(() => {
            this.connect();
        }, delay);
    }

    send(data) {
        if (this.instance.readyState === WebSocket.OPEN) {
            this.instance.send(data);
        } else {
            console.warn("Socket is not open. Message not sent.");
        }
    }
}

let socket = new SocketManager();

// socket.onopen = function (event) {
//     console.log('Connection established!');
// };
//
// socket.onmessage = function (event) {
//     handleWsMessage(event.data);
//     // var messages = document.getElementById('messages');
//     // messages.innerHTML += '<p>' + event.data + '</p>';
// };
//
// socket.onclose = function (event) {
//     if (event.wasClean) {
//         console.log('Connection closed!');
//     } else {
//         console.log('Connection closed unexpectedly!');
//     }
// }

let currentUser = null;

function handleWsMessage(data) {
    let json_data = JSON.parse(data);
    switch (json_data.command) {
        case 1:
            //connected users
            for (let user of json_data.data) {
                appendConnectedUser(user);
            }
            break;
        case 2:
            //message
            appendMessage(json_data.data, true);
            break;
        case 3:
            //current user
            currentUser = json_data.data;
            break;
        case 4:
            //disconnect user
            let disconnectedUser = json_data.data;
            removeConnectedUser(disconnectedUser);
            break;
    }
}

function sendMessage() {
    let input = document.getElementById("message");
    const text = input.value;
    appendMessage({user: currentUser, message: text}, false);

    socket.send(JSON.stringify({message: text}));
    input.value = '';
}