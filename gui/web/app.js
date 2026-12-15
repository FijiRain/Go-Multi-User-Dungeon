const logs = document.getElementById("logs");
const server = document.getElementById("server-input");
const username_input = document.getElementById("username-input");
const connect = document.getElementById("connect-btn");
const quit = document.getElementById("quit-btn");

function addLog(text) {
    const line = document.createElement("div");
    line.textContent = text;
    logs.appendChild(line);
    logs.scrollTop = logs.scrollHeight;
}

let ws = null;

connect.addEventListener("click", () => {
    let addr = server.value.trim();
    const username = username_input.value.trim();

    if (!addr) {
        addr = "localhost:6767";
    }

    if (!username) {
        addLog("Enter a username");
        return;
    }

    if (ws && ws.readyState === WebSocket.OPEN) {
        ws.close();
    }

    const socket = new WebSocket("ws://" + location.host + "/ws?addr=" + encodeURIComponent(addr));
    ws = socket

    socket.onopen = () => {
        addLog("Connected to bridge...");
    }

    socket.onmessage = (event) => {
        addLog(event.data);
        if (event.data.startsWith("OK hello")) {
            socket.send("CONNECT " + username);
        }
    }

    socket.onclose = () => {
        addLog("Disconnected.");
        if (ws === socket) {
            ws = null;
        }
    }
});

quit.addEventListener("click", () => {
    if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send("QUIT");
    }
});