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

const inventoryList = document.getElementById("inventory-list");
const itemInput = document.getElementById("item-input");
const dropBtn = document.getElementById("drop-btn");
const refreshInvBtn = document.getElementById("refresh-inv-btn");

const pendingLists = [];
let selectedItem = null;

const lookBtn = document.getElementById("look-btn");
const statusBtn = document.getElementById("status-btn");
const whoBtn = document.getElementById("who-btn");
const questsBtn = document.getElementById("quests-btn");
const defendBtn = document.getElementById("defend-btn");
const fleeBtn = document.getElementById("flee-btn");
const groupCreateBtn = document.getElementById("group-create-btn");
const groupLeaveBtn = document.getElementById("group-leave-btn");
const takeTargetBtn = document.getElementById("take-target-btn");
const groupInviteBtn = document.getElementById("group-invite-btn");
const groupJoinBtn = document.getElementById("group-join-btn");

const hpText = document.getElementById("hp-text");
const combatStatus = document.getElementById("combat-status");
const hpBarFill = document.getElementById("hp-bar-fill");
const targetInput = document.getElementById("target-input");

const dialogueBox = document.getElementById("dialogue-box");
const dialogueSpeaker = document.getElementById("dialogue-speaker");
const dialogueText = document.getElementById("dialogue-text");
const dialogueClose = document.getElementById("dialogue-close");

let lastTalkTarget = "";

let inCombat = false;

const invitePopup = document.getElementById("invite-popup");
const inviteText = document.getElementById("invite-text");
const inviteAcceptBtn = document.getElementById("invite-accept-btn");
const inviteDeclineBtn = document.getElementById("invite-decline-btn");

let pendingInvite = "";

const tabBag = document.getElementById("tab-bag");
const tabEquip = document.getElementById("tab-equip");
const bagPane = document.getElementById("bag-pane");
const equipPane = document.getElementById("equip-pane");
const equipmentList = document.getElementById("equipment-list");
const refreshEquipBtn = document.getElementById("refresh-equip-btn");
const equipBtn = document.getElementById("equip-btn");
const useBtn = document.getElementById("use-btn");
const tabActions = document.getElementById("tab-actions");
const tabQuests = document.getElementById("tab-quests");
const actionsPane = document.getElementById("actions-pane");
const questsPane = document.getElementById("quests-pane");
const questsList = document.getElementById("quests-list");

const goldText = document.getElementById("gold-text");
const shopBox = document.getElementById("shop-box");
const shopTitle = document.getElementById("shop-title");
const shopClose = document.getElementById("shop-close");
const shopList = document.getElementById("shop-list");
const sellBtn = document.getElementById("sell-btn");

let pendingShopNpc = "";

function requestInventory() {
    pendingLists.push("INVENTORY");
    sendCmd("INVENTORY");
}

function requestQuests() {
    pendingLists.push("QUESTS");
    sendCmd("QUESTS");
}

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
    if ((data.npcs || []).length > 0) {
        const entity = document.createElement("div");
        entity.classList.add("entity-group");
        for (const npc of data.npcs) {
            entity.appendChild(createNpcCard(npc));
        }
        roomEntities.appendChild(entity);
    }
    if ((data.items || []).length > 0) {
        const itemGroup = document.createElement("div");
        itemGroup.classList.add("entity-group");
        for (const item of data.items) {
            itemGroup.appendChild(createItemCard(item));
        }
        roomEntities.appendChild(itemGroup);
    }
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

function renderInventory(items) {
    inventoryList.textContent = ""
    items = items || [];
    const totalSlots = Math.max(12, items.length);
    for (let i = 0; i < totalSlots; i++) {
        const slot = document.createElement("div");
        slot.classList.add("inv-slot");
        if (i < items.length) {
            const item = items[i];
            slot.textContent = item;
            if (item === selectedItem) {
                slot.classList.add("selected");
            }
            slot.addEventListener("click", () => {
                for (const s of inventoryList.querySelectorAll(".inv-slot")) {
                    s.classList.remove("selected");
                }
                slot.classList.add("selected");
                selectedItem = item;
                itemInput.value = item;
            })
        }
        else {
            slot.classList.add("empty");
        }
        inventoryList.appendChild(slot);
    }
}

renderInventory([]);
renderEquipment({})

dropBtn.addEventListener("click", () => {
    const name = itemInput.value.trim();
    if (name) {
        sendCmd("DROP " + name);
        itemInput.value = "";
        selectedItem = null
    }
})

equipBtn.addEventListener("click", () => {
    const name = itemInput.value.trim();
    if (name) {
        sendCmd("EQUIP " + name);
        itemInput.value = "";
        selectedItem = null
    }
})

useBtn.addEventListener("click", () => {
    const name = itemInput.value.trim();
    if (name) {
        sendCmd("USE " + name);
        itemInput.value = "";
        selectedItem = null
    }
})

sellBtn.addEventListener("click", () => {
    const name = itemInput.value.trim();
    if (name) {
        sendCmd("SELL " + name);
        itemInput.value = "";
        selectedItem = null
    }
})

refreshInvBtn.addEventListener("click", () => {
    requestInventory()
})

refreshEquipBtn.addEventListener("click", () => {
    sendCmd("EQUIPMENT");
})

function renderStatus(hp, maxHp, status) {
    hpText.textContent = hp + " / " + maxHp;
    combatStatus.textContent = status || "healthy";
    const pct = maxHp > 0 ? Math.max(0, Math.min(100, (hp / maxHp) * 100)) : 0;
    hpBarFill.style.width = pct + "%";
    if (pct <= 10) {hpBarFill.style.background = "#e74c3c";}
    else if (pct <= 30) {hpBarFill.style.background = "#e7a03c";}
    else {hpBarFill.style.background = "#2ecc71";}
    const nowInCombat = Boolean(status && status.toLowerCase().includes("combat"));
    if (nowInCombat && !inCombat && dialogueBox.hidden) {
        showDialogue("ENCOUNTER!", "Hostile enemies are here! Use Attack, Defend, or Flee.");
    }
    inCombat = nowInCombat;
}

lookBtn.addEventListener("click", () => {sendCmd("LOOK");});
statusBtn.addEventListener("click", () => {sendCmd("STATUS");});
whoBtn.addEventListener("click", () => {sendCmd("WHO");});
questsBtn.addEventListener("click", () => {requestQuests();});
defendBtn.addEventListener("click", () => {sendCmd("DEFEND");});
fleeBtn.addEventListener("click", () => {sendCmd("FLEE");});
groupCreateBtn.addEventListener("click", () => {
    const target = targetInput.value.trim();
    if (target) {
        sendCmd("GROUP CREATE " + target);
        targetInput.value = "";
    } else {
        sendCmd("GROUP CREATE");
    }
});
groupLeaveBtn.addEventListener("click", () => {sendCmd("GROUP LEAVE");});
takeTargetBtn.addEventListener("click", () => {
    const target = targetInput.value.trim();
    if (target) {
        sendCmd("TAKE " + target);
        targetInput.value = ""
    }
});

groupInviteBtn.addEventListener("click", () => {
    const target = targetInput.value.trim();
    if (target) {
        sendCmd("GROUP INVITE " + target);
        targetInput.value = ""
    }
});

groupJoinBtn.addEventListener("click", () => {
    const target = targetInput.value.trim();
    if (target) {
        sendCmd("GROUP JOIN " + target);
        targetInput.value = ""
    }
});

dialogueClose.addEventListener("click", () => { dialogueBox.hidden = true; });

inviteAcceptBtn.addEventListener("click", () => {
    if (pendingInvite) {
        sendCmd("GROUP JOIN " + pendingInvite);
        pendingInvite = "";
        invitePopup.hidden = true;
    }
});

inviteDeclineBtn.addEventListener("click", () => {
    pendingInvite = "";
    invitePopup.hidden = true;
});

tabBag.addEventListener("click", () => {
    bagPane.hidden = false;
    equipPane.hidden = true;
    tabBag.classList.add("active");
    tabEquip.classList.remove("active");
});

tabEquip.addEventListener("click", () => {
    bagPane.hidden = true;
    equipPane.hidden = false;
    tabEquip.classList.add("active");
    tabBag.classList.remove("active");
    sendCmd("EQUIPMENT");
});

tabActions.addEventListener("click", () => {
    actionsPane.hidden = false;
    questsPane.hidden = true;
    tabActions.classList.add("active");
    tabQuests.classList.remove("active");
});

tabQuests.addEventListener("click", () => {
    actionsPane.hidden = true;
    questsPane.hidden = false;
    tabQuests.classList.add("active");
    tabActions.classList.remove("active");
    requestQuests()
});

shopClose.addEventListener("click", () => { shopBox.hidden = true; });

function showDialogue(speaker, text){
    dialogueSpeaker.textContent = speaker;
    dialogueText.textContent = text;
    dialogueBox.hidden = false;
}

function createItemCard(item) {
    const card = document.createElement("div");
    card.classList.add("entity-card");

    const sprite = document.createElement("div");
    sprite.classList.add("entity-sprite");
    sprite.textContent = item;

    const actions = document.createElement("div");
    actions.classList.add("entity-actions");
    actions.hidden = true;

    const takeBtn = document.createElement("button");
    takeBtn.textContent = "Take";
    takeBtn.addEventListener("click", () => {
        sendCmd("TAKE " + item);
    });
    actions.appendChild(takeBtn);

    sprite.addEventListener("click", () => {
        const wasHidden = actions.hidden;
        for (const m of roomEntities.querySelectorAll(".entity-actions")) {
            m.hidden = true;
        }
        actions.hidden = !wasHidden;
    });

    card.appendChild(sprite);
    card.appendChild(actions);
    return card;
}

function createNpcCard(npc) {
    const card = document.createElement("div");
    card.classList.add("entity-card");

    const sprite = document.createElement("div");
    sprite.classList.add("entity-sprite");
    sprite.textContent = npc;

    const actions = document.createElement("div");
    actions.classList.add("entity-actions");
    actions.hidden = true;

    const talkBtn = document.createElement("button");
    talkBtn.textContent = "Talk";
    talkBtn.addEventListener("click", () => {
        lastTalkTarget = npc;
        sendCmd("TALK " + npc);
        actions.hidden = true;
    });
    actions.appendChild(talkBtn);

    const questBtn = document.createElement("button");
    questBtn.textContent = "Quest";
    questBtn.addEventListener("click", () => {
        sendCmd("QUEST ACCEPT " + npc);
        actions.hidden = true;
    });
    actions.appendChild(questBtn);

    const turnInBtn = document.createElement("button");
    turnInBtn.textContent = "Quest Submit";
    turnInBtn.addEventListener("click", () => {
        sendCmd("QUEST SUBMIT " + npc);
        actions.hidden = true;
    });
    actions.appendChild(turnInBtn);

    const attackBtn = document.createElement("button");
    attackBtn.textContent = "Attack";
    attackBtn.addEventListener("click", () => {
        sendCmd("ATTACK " + npc);
        actions.hidden = true;
    });
    actions.appendChild(attackBtn);

    const shopBtn = document.createElement("button");
    shopBtn.textContent = "Shop";
    shopBtn.addEventListener("click", () => {
        pendingShopNpc = npc;
        sendCmd("SHOP " + npc);
        actions.hidden = true;
    });
    actions.appendChild(shopBtn);

    sprite.addEventListener("click", () => {
        const wasHidden = actions.hidden;
        for (const m of roomEntities.querySelectorAll(".entity-actions")) {
            m.hidden = true;
        }
        actions.hidden = !wasHidden;
    });

    card.appendChild(sprite);
    card.appendChild(actions);
    return card;
}

function renderEquipment(eq) {
    equipmentList.textContent = "";
    for (const slot of ["weapon", "armor", "trinket"]) {
        const name = eq[slot];
        const equipRow = document.createElement("div");
        equipRow.classList.add("equip-row");
        const label = document.createElement("span");
        label.textContent = `${slot}: ${name || "Empty"}`;
        equipRow.appendChild(label);
        if (name) {
            const unequipBtn = document.createElement("button");
            unequipBtn.textContent = "Unequip";
            unequipBtn.addEventListener("click", () => {
                sendCmd("UNEQUIP " + name);
            });
            equipRow.appendChild(unequipBtn);
        }
        equipmentList.appendChild(equipRow);
    }
}

function renderQuests(quests) {
    questsList.textContent = "";
    if (!quests || quests.length === 0) {
        questsList.textContent = "No active quests.";
        return ;
    }
    for (const q of quests) {
        const questRow = document.createElement("div");
        questRow.classList.add("quest-row");
        if (typeof q === "string") {
            const label = document.createElement("span");
            label.textContent = q;
            const infoBtn = document.createElement("button");
            infoBtn.textContent = "Info";
            infoBtn.addEventListener("click", () => {
                sendCmd("QUEST STATUS " + q);
            });
            questRow.appendChild(label);
            questRow.appendChild(infoBtn);
        } else {
            const title = q.quest_name || q.quest_id || "Quest";
            let progress;
            if (q.target_requirement !== undefined) {
                progress = (q.current_progress ?? 0) + "/" + q.target_requirement;
            } else {
                progress = q.progress || q.status || "active";
            }
            questRow.textContent = title + " — " + progress;
        }
        questsList.append(questRow);
    }
}

function renderShop(npcName, wares) {
    shopTitle.textContent = npcName + " — Shop";
    shopList.textContent = "";
    for (const [itemName, price] of Object.entries(wares)) {
        const equipRow = document.createElement("div");
        equipRow.classList.add("equip-row");
        const label = document.createElement("span");
        label.textContent = `${itemName} — ${price}g`;
        equipRow.appendChild(label);
        const buyBtn = document.createElement("button");
        buyBtn.textContent = "Buy";
        buyBtn.addEventListener("click", () => {
            sendCmd("BUY " + itemName);
        });
        equipRow.appendChild(buyBtn);
        shopList.append(equipRow)
    }
    shopBox.hidden = false;
}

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
            return;
        }
        if (event.data === "OK connected") {
            sendCmd("LOOK");
            sendCmd("WHO");
            requestInventory();
            sendCmd("STATUS");
            sendCmd("EQUIPMENT");
            requestQuests();
            sendCmd("BALANCE");
            return;
        }
        if (event.data.startsWith("OK room=")) {
            dialogueBox.hidden = true;
            sendCmd("STATUS");
            sendCmd("LOOK");
            shopBox.hidden = true;
            pendingShopNpc = "";
            return;
        }
        if (event.data.startsWith("OK {")) {
            try {
                const data = JSON.parse(event.data.slice(3));
                if (data.room && !Array.isArray(data.room)) {
                    renderRoom(data); 
                    return ;
                }
                if (data.server !== undefined) {
                    serverCount.textContent = data.server;
                    return ;
                }
                if (data.hp !== undefined && data.max_hp !== undefined) {
                    renderStatus(data.hp, data.max_hp, data.status);
                    return ;
                }
                if (data.combat_status !== undefined || data.damage !== undefined) {
                    const pHp = data.player_hp ?? data.attacker_hp;
                    const pMax = data.player_max_hp ?? 100;
                    const status = data.combat_status || data.status || "combat";
                    const dealt = data.damage_dealt ?? data.damage ?? 0;
                    const taken = data.damage_received ?? 0;
                    if (pHp !== undefined) {
                        renderStatus(pHp, pMax, status);
                    }
                    showDialogue("Combat", `Dealt: ${dealt} | Target HP: ${data.target_hp ?? "?"} | Taken: ${taken} | Status: ${status}`);
                    if (status === "victory" || status === "defeat" || status === "escaped" || data.target_killed) {
                        sendCmd("LOOK");
                        sendCmd("STATUS");
                        requestQuests();
                    }
                    if (status === "defeat") {
                        setTimeout(() => { dialogueBox.hidden = true; }, 3000);
                    }
                    return ;
                }
                if (data.dialogue !== undefined) {
                    showDialogue(data.npc || lastTalkTarget || "NPC", data.dialogue);
                    lastTalkTarget = "";
                    return ;
                }
                if (data.weapon !== undefined || data.armor !== undefined || data.trinket !== undefined) {
                    renderEquipment(data);
                    return ;
                }
                if (data.quest_id !== undefined) {
                    if (data.reward_items !== undefined || data.reward_currency !== undefined) {
                        showDialogue("Quest Complete!", `${data.quest_name || data.quest_id} (+${data.reward_currency ?? 0}g)`);
                    } else {
                        showDialogue("Quest", `${data.quest_name || data.quest_id}: ${data.description || data.target || ""}`);
                    }
                    requestQuests();
                    requestInventory();
                    sendCmd("BALANCE");
                    return ;
                }
                if (data.player_balance !== undefined) {
                    goldText.textContent = data.player_balance;
                    showDialogue(data.merchant_name || "Merchant", `${data.merchant_dialogue} (${data.item_name})`);
                    requestInventory();
                    return;
                }
                if (pendingShopNpc !== "") {
                    renderShop(pendingShopNpc, data);
                    pendingShopNpc = "";
                    return ;
                }
            } catch {}
            return;
        }
        if (event.data.startsWith("ERR ")) {
            lastTalkTarget = "";
            pendingShopNpc = "";
            return;
        }
        if (event.data.startsWith("OK players=")) {
            serverCount.textContent = event.data.slice("OK players=".length).trim();
            return;
        }
        if (event.data.startsWith("EVT STATS players=")) {
            serverCount.textContent = event.data.slice("EVT STATS players=".length).trim();
            return;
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
            return;
        }
        if (event.data.startsWith("EVT ROOM PRESENCE LEAVE ")) {
            const name = event.data.slice("EVT ROOM PRESENCE LEAVE ".length).trim();
            if (currentRoomData != null) {
                currentRoomData.players = (currentRoomData.players || []).filter((p) => p !== name);
                renderRoom(currentRoomData);
            }
            return;
        }
        if (event.data.startsWith("OK taken=") || event.data.startsWith("OK dropped=")) {
            sendCmd("LOOK");
            requestInventory();
            return;
        }
        if (event.data.startsWith("OK [")) {
            try {
                const arr = JSON.parse(event.data.slice(3));
                if (Array.isArray(arr)) {
                    const kind = pendingLists.shift();
                    if (kind === "QUESTS") {
                        renderQuests(arr);
                    } else {
                        renderInventory(arr);
                    }
                }
            } catch {}
            return;
        }
        if (event.data === "OK ambush") {
            showDialogue("AMBUSH!", "An enemy ambushed you! Use Attack, Defend, or Flee.")
            sendCmd("LOOK");
            sendCmd("STATUS");
            return;
        }
        if (event.data.endsWith(" equipped") || event.data.endsWith(" unequipped")) {
            requestInventory();
            sendCmd("EQUIPMENT");
            return;
        }
        if (event.data.includes(" HP restored")) {
            requestInventory();
            sendCmd("STATUS");
            return;
        }
        if (/^OK \d+$/.test(event.data.trim())) {
            goldText.textContent = event.data.slice(3).trim();
            return;
        }
        if (lastTalkTarget !== "" && event.data.startsWith("OK ") && event.data !== "OK bye") {
            showDialogue(lastTalkTarget, event.data.slice(3));
            lastTalkTarget = "";
            return;
        }
        if (event.data.startsWith("EVT GROUP INVITE ")) {
            const parts = event.data.slice("EVT GROUP INVITE ".length).trim().split(" ");
            const leader = parts[0];
            const groupName = parts.slice(1).join(" ");
            pendingInvite = groupName || leader;
            inviteText.textContent = groupName
                ? `${leader} invited you to "${groupName}"`
                : `Group invite from ${leader}`;
            invitePopup.hidden = false;
            return;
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
            selectedItem = null;
            renderInventory([]);
            hpText.textContent = "-- / --";
            combatStatus.textContent = "idle";
            hpBarFill.style.width = "0%";
            dialogueBox.hidden = true;
            lastTalkTarget = "";
            inCombat = false;
            pendingInvite = "";
            invitePopup.hidden = true
            renderEquipment({});
            renderQuests([]);
            goldText.textContent = "--";
            shopBox.hidden = true;
            pendingShopNpc = "";
            pendingLists.length = 0;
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
