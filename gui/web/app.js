const logs = document.getElementById("logs");
const server = document.getElementById("server-input");
const username_input = document.getElementById("username-input");
const connect = document.getElementById("connect-btn");
const quit = document.getElementById("quit-btn");

const sidebar = document.getElementById("sidebar");
const toggleSidebar = document.getElementById("toggle-sidebar");
const bottomBar = document.getElementById("bottom-bar");
const toggleBottom = document.getElementById("toggle-bottom");

const roomName = document.getElementById("room-name");
const roomDesc = document.getElementById("room-desc");
const roomEntities = document.getElementById("room-entities");
const roomCount = document.getElementById("room-count");

const serverCount = document.getElementById("server-count");

let currentRoomData = null;

const exitButtons = {
    north: document.getElementById("exit-north"),
    south: document.getElementById("exit-south"),
    east: document.getElementById("exit-east"),
    west: document.getElementById("exit-west"),
};

const chatMessages = document.getElementById("chat-messages");
const chatInput = document.getElementById("chat-input");
const sendBtn = document.getElementById("send-btn");
const chatTabs = document.querySelectorAll(".chat-tab");

let currentScope = "GLOBAL";

const chatHistory = { GLOBAL: [], ROOM: [], GROUP: [] };

for (const [dir, btn] of Object.entries(exitButtons)) {
    btn.hidden = true;
    btn.addEventListener("click", () => {
        sendCmd("MOVE " + dir);
    });
}

function addEntityLine(text) {
    const line = document.createElement("div");
    line.textContent = text;
    roomEntities.appendChild(line)
}

function renderRoom(data) {
    currentRoomData = data;
    roomName.textContent = data.room.name;
    roomDesc.textContent = data.room.description;
    for (const [dir, btn] of Object.entries(exitButtons)) {
        const hasExit = Boolean(data.room.exits && data.room.exits[dir]);
        btn.hidden = !hasExit;
    }
    roomEntities.textContent = "";
    addEntityLine("Players: " + ((data.players || []).join(", ") || "none"));
    addEntityLine("NPCs: " + ((data.npcs || []).join(", ") || "none"));
    addEntityLine("Items: " + ((data.items || []).join(", ") || "none"));
    roomCount.textContent = (data.players || []).length;
}

for (const tab of chatTabs) {
    tab.addEventListener("click", () => {
        for (const t of chatTabs) {
            t.classList.remove("active");
        }
        tab.classList.add("active");
        currentScope = tab.dataset.scope;
        renderChat();
    });
}

function addChat(text) {
    const line = document.createElement("div");
    line.textContent = text;
    chatMessages.appendChild(line);
}

function renderChat() {
    chatMessages.textContent = "";
    for (const line of chatHistory[currentScope]) {
        addChat(line)
    }
    chatMessages.scrollTop = chatMessages.scrollHeight;
}

function sendChat() {
    const msg = chatInput.value.trim();
    if (!msg) {
        return;
    }
    sendCmd("CHAT " + currentScope + " " + msg);
    chatInput.value = "";
}
sendBtn.addEventListener("click", sendChat);
chatInput.addEventListener("keydown", (e) => { if (e.key === "Enter") { sendChat(); } });

function addLog(text) {
    const line = document.createElement("div");
    line.textContent = text;
    logs.appendChild(line);
    logs.scrollTop = logs.scrollHeight;
}

let ws = null;

function sendCmd(cmd) {
    if (ws && ws.readyState === WebSocket.OPEN) { 
        ws.send(cmd); }
}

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
        if (event.data.startsWith("EVT GLOBAL CHAT ") ||
            event.data.startsWith("EVT ROOM CHAT ") ||
            event.data.startsWith("EVT GROUP CHAT ")) {
            const parts = event.data.split(" ");
            const scope = parts[1];
            const sender = parts[3];
            const text = parts.slice(4).join(" ");
            chatHistory[scope].push(sender + ": " + text)
            if (scope === currentScope) {
                renderChat();
            }
            return;
        }
        addLog(event.data);
        if (event.data.startsWith("OK hello")) {
            socket.send("CONNECT " + username);
        }
        if (event.data === "OK connected") {
            sendCmd("LOOK");
            sendCmd("WHO");
        }
        if (event.data.startsWith("OK room=")) {
            sendCmd("LOOK");
        }
        if (event.data.startsWith("OK {")) {
            try {
                const data = JSON.parse(event.data.slice(3));
                if (data.room && !Array.isArray(data.room)) {
                    renderRoom(data); 
                }
                if (data.server !== undefined) {
                    serverCount.textContent = data.server;
                }
            } catch {}
        }
        if (event.data.startsWith("OK players=")) {
            serverCount.textContent = event.data.slice("OK players=".length).trim();
        }
        if (event.data.startsWith("EVT STATS players=")) {
            serverCount.textContent = event.data.slice("EVT STATS players=".length).trim();
        }
        if (event.data.startsWith("EVT ROOM PRESENCE ENTER ")) {
            const name = event.data.slice("EVT ROOM PRESENCE ENTER ".length).trim();
            if (currentRoomData != null) {
                currentRoomData.players = currentRoomData.players || [];
                if (!currentRoomData.players.includes(name)) {
                    currentRoomData.players.push(name);
                }
                renderRoom(currentRoomData);
            }
        }
        if (event.data.startsWith("EVT ROOM PRESENCE LEAVE ")) {
            const name = event.data.slice("EVT ROOM PRESENCE LEAVE ".length).trim();
            if (currentRoomData != null) {
                currentRoomData.players = (currentRoomData.players || []).filter((p) => p !== name);
                renderRoom(currentRoomData);
            }
        }
    }

    socket.onclose = () => {
        addLog("Disconnected.");
        if (ws === socket) {
            ws = null;
            currentRoomData = null;
            roomCount.textContent = "0";
            serverCount.textContent = "0";
            for (const btn of Object.values(exitButtons)) { btn.hidden = true; }
        }
    }
});

quit.addEventListener("click", () => {
    sendCmd("QUIT");
});


toggleSidebar.addEventListener("click", () => {
    const folded = sidebar.classList.toggle("folded");
    toggleSidebar.textContent = folded ? "◀" : "▶";
});

toggleBottom.addEventListener("click", () => {
    const folded = bottomBar.classList.toggle("folded");
    toggleBottom.textContent = folded ? "▲" : "▼";
});
