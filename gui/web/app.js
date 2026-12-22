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
const viewport = document.getElementById("viewport");
const roomEntities = document.getElementById("room-entities");
const roomCount = document.getElementById("room-count");
const roomPlayers = document.getElementById("room-players");

const roomBackgrounds = {
    "loc.inn": "assets/inn.jpg",
    "loc.market": "assets/market.jpg",
    "loc.northern_gate": "assets/northern_gate.jpg",
    "loc.city_square": "assets/city_square.jpg",
    "loc.tavern": "assets/tavern.jpg",
    "loc.eastern_gate": "assets/east_gate.jpg",
    "loc.alleys": "assets/alleys.jpg",
    "loc.guild": "assets/guild.jpg",

    "loc.z1_north_outskirts_1": "assets/village.jpg",
    "loc.z1_north_outskirts_2": "assets/prairie.jpg",
    "loc.z1_north_branch_1": "assets/cave.jpg",
    "loc.z1_north_branch_2": "assets/goblin_camp.jpg",
    "loc.z1_east_outskirts_1": "assets/road.jpg",
    "loc.z1_east_outskirts_2": "assets/wall.jpg",
    "loc.z1_east_branch_1": "assets/cabin.jpg",

    "loc.z2_forest_1": "assets/forest_nwe.jpg",
    "loc.z2_forest_2": "assets/forest_nwe.jpg",
    "loc.z2_forest_3": "assets/forest_nw.jpg",
    "loc.z2_forest_5": "assets/forest_nw.jpg",
    "loc.z2_forest_4": "assets/forest_ne.jpg",
    "loc.z2_forest_6": "assets/forest_ew.jpg",
    "loc.z2_ent_village": "assets/ent_village.jpg",
    "loc.z2_forest_7": "assets/corrupted_forest_1.jpg",
    "loc.z2_forest_8": "assets/corrupted_forest_2.jpg",
    "loc.z2_forest_9": "assets/corrupted_forest_3.jpg",

    "loc.z3_ruins_1": "assets/ancient_ruins_1.jpg",
    "loc.z3_ruins_2": "assets/ancient_ruins_2.jpg",
    "loc.z3_ruins_3": "assets/ancient_ruins_3.jpg",
    "loc.z3_ruins_4": "assets/ancient_ruins_4.jpg",
    "loc.z3_ruins_5": "assets/sky_perch.jpg",
    "loc.z3_ruins_6": "assets/ancient_ruins_2.jpg",
    "loc.z3_ruins_7": "assets/ancient_ruins_3.jpg",
    "loc.z3_ruins_8": "assets/ancient_ruins_4.jpg",
    "loc.z3_ruins_9": "assets/ancient_ruins_1.jpg",
    "loc.z3_ruins_10": "assets/ancient_ruins_boss.jpg",
    "loc.z3_floating_island_1": "assets/sky_island_1.jpg",
    "loc.z3_floating_island_2": "assets/sky_island_2.jpg",
    "loc.z3_floating_island_3": "assets/sky_island_3.jpg",

    "loc.z4_dark_1": "assets/dark_area_1.jpg",
    "loc.z4_dark_2": "assets/dark_area_2.jpg",
    "loc.z4_dark_3": "assets/dark_area_3.jpg",
    "loc.z4_dark_4": "assets/dark_area_4.jpg",
    "loc.z4_boss_room": "assets/dark_area_5.jpg",
};

const npcSprites = {
    "Innkeeper Martha": "assets/innkeeper.png",
    "npc.innkeeper": "assets/innkeeper.png",
    "Fletcher Rowan": "assets/fletcher.png",
    "npc.bow_maker": "assets/fletcher.png",
    "Alchemist Pip": "assets/alchemist.png",
    "npc.potion_brewer": "assets/alchemist.png",
    "Seamstress Tessa": "assets/seamstress.png",
    "npc.armorer": "assets/seamstress.png",
    "Master Gorin": "assets/smith.png",
    "npc.bladesmith": "assets/smith.png",
    "Arch-Peddler Zephyr": "assets/peddler.png",
    "npc.wizard": "assets/peddler.png",
    "Guard Captain Hal": "assets/guard.png",
    "npc.north_gate_guard": "assets/guard.png",
    "High Greeter Aldric": "assets/greeter.png",
    "npc.greeter": "assets/greeter.png",
    "Barkeep Bram": "assets/barkeeper.png",
    "npc.barkeep": "assets/barkeeper.png",
    "Old Barnacle": "assets/old_drunk.png",
    "npc.drunkard": "assets/old_drunk.png",
    "Warden Lyra": "assets/east_guard.png",
    "npc.east_gate_guard": "assets/east_guard.png",
    "Barnaby the Goblin-Hater": "assets/goblin_hater.png",
    "npc.goblin_hater": "assets/goblin_hater.png",
    "Guild Clerk Mira": "assets/guild_receptionist.png",
    "npc.guild_receptionist": "assets/guild_receptionist.png",
    '"Honest" Vex': "assets/shady_merchant.png",
    "npc.shady_merchant": "assets/shady_merchant.png",
    "Innkeeper Oren": "assets/village_innkeeper.png",
    "npc.village_innkeeper": "assets/village_innkeeper.png",
    "Farmer Ned": "assets/farmer.png",
    "npc.troll_quest_villager": "assets/farmer.png",
    "Goblin": "assets/goblin.png",
    "npc.goblin": "assets/goblin.png",
    "Cave Troll": "assets/troll.png",
    "npc.troll": "assets/troll.png",
    "Ruin Scavenger": "assets/scavenger.png",
    "npc.ruin_scavenger": "assets/scavenger.png",
    "Blighted Sprite": "assets/sprite.png",
    "npc.blighted_sprite": "assets/sprite.png",
    "Hermit Silas": "assets/scholar.png",
    "npc.shack_old_man": "assets/scholar.png",
    "Trapper Corvus": "assets/trapper.png",
    "npc.forest_hunter": "assets/trapper.png",
    "Glowstag": "assets/glowstag.png",
    "npc.glowstag": "assets/glowstag.png",
    "Elder Rootweaver": "assets/old_ent.png",
    "npc.ent_elder": "assets/old_ent.png",
    "Sapling Peddler Moss": "assets/young_ent.png",
    "npc.ent_merchant": "assets/young_ent.png",
    "Sky Griffin": "assets/griffin.png",
    "npc.sky_griffin": "assets/griffin.png",
    "Twisted Treant": "assets/treant.png",
    "npc.twisted_treant": "assets/treant.png",
    "Rusted Sentinel": "assets/sentinel.png",
    "npc.rusted_sentinel": "assets/sentinel.png",
    "Arcane Construct": "assets/construct.png",
    "npc.arcane_construct": "assets/construct.png",
    "Void Hound": "assets/hound.png",
    "npc.void_hound": "assets/hound.png",
    "Rift Stalker": "assets/stalker.png",
    "npc.rift_stalker": "assets/stalker.png",
    "Ancient Automaton": "assets/ancient_automaton.png",
    "npc.ancient_automaton": "assets/ancient_automaton.png",
    "Corrupted Automaton": "assets/corrupted_automaton.png",
    "npc.corrupted_automaton": "assets/corrupted_automaton.png",
    "The Unbound": "assets/unbound.png",
    "npc.the_unbound": "assets/unbound.png",
};

const npcCustomClasses = {
    "High Greeter Aldric": "greeter-card",
    "npc.greeter": "greeter-card",
    "Master Gorin": "smith-card",
    "npc.bladesmith": "smith-card",
    "Arch-Peddler Zephyr": "peddler-card",
    "npc.wizard": "peddler-card",
    "Old Barnacle": "drunk-card",
    "npc.drunkard": "drunk-card",
    "Warden Lyra": "east-guard-card",
    "npc.east_gate_guard": "east-guard-card",
    "Goblin": "goblin-card",
    "npc.goblin": "goblin-card",
    "Cave Troll": "troll-card",
    "npc.troll": "troll-card",
    "Blighted Sprite": "sprite-card",
    "npc.blighted_sprite": "sprite-card",
    "Sapling Peddler Moss": "young-ent-card",
    "npc.ent_merchant": "young-ent-card",
    "Elder Rootweaver": "tall-card",
    "npc.ent_elder": "tall-card",
    "Twisted Treant": "tall-card",
    "npc.twisted_treant": "tall-card",
    "Rift Stalker": "tall-card",
    "npc.rift_stalker": "tall-card",
    "Arcane Construct": "construct-card",
    "npc.arcane_construct": "construct-card",
    "Ancient Automaton": "boss-card",
    "npc.ancient_automaton": "boss-card",
    "Corrupted Automaton": "boss-card",
    "npc.corrupted_automaton": "boss-card",
    "The Unbound": "boss-card",
    "npc.the_unbound": "boss-card",
};

const roomNpcOrder = {
    "loc.market": [
        "Fletcher Rowan", "npc.bow_maker",
        "Alchemist Pip", "npc.potion_brewer",
        "Seamstress Tessa", "npc.armorer",
        "Master Gorin", "npc.bladesmith",
        "Arch-Peddler Zephyr", "npc.wizard",
    ],
};

const itemSprites = {
    "Ancient Summoning Monument": "assets/summoning_monument.png",
    "item.ancient_monument": "assets/summoning_monument.png",
    "Iron Shortsword": "assets/items/iron_shortsword.png",
    "item.iron_shortsword": "assets/items/iron_shortsword.png",
    "Tempered Steel Sword": "assets/items/tempered_steel_sword.png",
    "item.tempered_steel_sword": "assets/items/tempered_steel_sword.png",
    "Hummingblade": "assets/items/humming_blade.png",
    "item.humming_blade": "assets/items/humming_blade.png",
    "Excalibur": "assets/items/excalibur.png",
    "item.excalibur": "assets/items/excalibur.png",
    "Maple Shortbow": "assets/items/oak_shortbow.png",
    "item.maple_shortbow": "assets/items/oak_shortbow.png",
    "Recurve Hunting Bow": "assets/items/recurve_hunting_bow.png",
    "item.recurve_hunting_bow": "assets/items/recurve_hunting_bow.png",
    "Kestrel": "assets/items/kestrel.png",
    "item.kestrel": "assets/items/kestrel.png",
    "Oak Staff": "assets/items/oak_staff.png",
    "item.oak_staff": "assets/items/oak_staff.png",
    "Runed Willow Staff": "assets/items/runed_willow_staff.png",
    "item.runed_willow_staff": "assets/items/runed_willow_staff.png",
    "Starlight Branch": "assets/items/starlight_branch.png",
    "item.starlight_branch": "assets/items/starlight_branch.png",
    "Odd Attire": "assets/items/odd_attire.png",
    "item.odd_attire": "assets/items/odd_attire.png",
    "Traveler's Tunic": "assets/items/travelers_tunic.png",
    "item.travelers_tunic": "assets/items/travelers_tunic.png",
    "Wayfarer's Garb": "assets/items/wayfarers_garb.png",
    "item.wayfarers_garb": "assets/items/wayfarers_garb.png",
    "Hero's Clothes": "assets/items/heros_clothes.png",
    "item.heros_clothes": "assets/items/heros_clothes.png",
    "Wolf Fang": "assets/items/wolf_fang.png",
    "item.wolf_fang": "assets/items/wolf_fang.png",
    "Poor Man's Shield": "assets/items/poor_mans_shield.png",
    "item.poor_mans_shield": "assets/items/poor_mans_shield.png",
    "Lion Heart": "assets/items/lion_heart.png",
    "item.lion_heart": "assets/items/lion_heart.png",
    "Ancient Core": "assets/items/ancient_core.png",
    "item.ancient_core": "assets/items/ancient_core.png",
    "Minor Healing Potion": "assets/items/minor_healing_potion.png",
    "item.minor_healing_potion": "assets/items/minor_healing_potion.png",
    "Healing Potion": "assets/items/healing_potion.png",
    "item.healing_potion": "assets/items/healing_potion.png",
    "Greater Healing Potion": "assets/items/greater_healing_potion.png",
    "item.greater_healing_potion": "assets/items/greater_healing_potion.png",
    "Heeling Potion": "assets/items/heeling_potion.png",
    "item.heeling_potion": "assets/items/heeling_potion.png",
    "Goblin Ear": "assets/items/goblin_ear.png",
    "item.goblin_ear": "assets/items/goblin_ear.png",
    "Stolen Tavern Ledger": "assets/items/stolen_ledger.png",
    "item.stolen_ledger": "assets/items/stolen_ledger.png",
    "Sky Berry": "assets/items/sky_berry.png",
    "item.sky_berry": "assets/items/sky_berry.png",
    "Weathered Stone Tablet": "assets/items/stone_tablet.png",
    "item.stone_tablet": "assets/items/stone_tablet.png",
    "Shattered Containment Seal": "assets/items/shattered_seal.png",
    "item.shattered_seal": "assets/items/shattered_seal.png",
};

const itemCustomClasses = {
    "Ancient Summoning Monument": "monument-card",
    "item.ancient_monument": "monument-card",
};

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
const atkText = document.getElementById("atk-text");
const defText = document.getElementById("def-text");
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
const inspectItemBtn = document.getElementById("inspect-item-btn");
const inspectTargetBtn = document.getElementById("inspect-target-btn");

let pendingShopNpc = "";
let questProgress = {};
let lastQuests = [];
let roomPollTimer = null;
let silentLookPending = false;
let lastRoomSig = "";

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

function updateViewportBackground(roomId) {
    const img = roomBackgrounds[roomId];
    viewport.style.backgroundImage = img ? `url("${img}")` : "";
}

function roomSignature(data) {
    return JSON.stringify({
        id: data.room ? data.room.id : "",
        players: data.players || [],
        npcs: data.npcs || [],
        items: data.items || [],
    });
}

function stopRoomPoll() {
    if (roomPollTimer !== null) {
        clearInterval(roomPollTimer);
        roomPollTimer = null;
    }
    silentLookPending = false;
}

function startRoomPoll() {
    stopRoomPoll();
    roomPollTimer = setInterval(() => {
        if (ws && ws.readyState === WebSocket.OPEN && !silentLookPending) {
            silentLookPending = true;
            sendCmd("LOOK");
        }
    }, 2500);
}

function renderRoom(data) {
    currentRoomData = data;
    lastRoomSig = roomSignature(data);
    roomName.textContent = data.room.name;
    roomDesc.textContent = data.room.description;
    updateViewportBackground(data.room.id);
    for (const [dir, btn] of Object.entries(exitButtons)) {
        const hasExit = Boolean(data.room.exits && data.room.exits[dir]);
        btn.hidden = !hasExit;
    }
    roomEntities.textContent = "";
    roomPlayers.textContent = (data.players || []).join(", ") || "none";
    if ((data.npcs || []).length > 0) {
        const order = roomNpcOrder[data.room.id] || [];
        const sortedNpcs = [...data.npcs].sort((a, b) => {
            const ia = order.indexOf(a);
            const ib = order.indexOf(b);
            return (ia === -1 ? 999 : ia) - (ib === -1 ? 999 : ib);
        });
        const entity = document.createElement("div");
        entity.classList.add("entity-group");
        if (sortedNpcs.length >= 4) {
            entity.classList.add("crowded");
        }
        for (const npc of sortedNpcs) {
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
            slot.title = item;
            const iconSrc = itemSprites[item];
            if (iconSrc) {
                const img = document.createElement("img");
                img.src = iconSrc;
                img.alt = item;
                img.classList.add("inv-icon");
                slot.appendChild(img);
            } else {
                slot.textContent = item;
            }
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

inspectItemBtn.addEventListener("click", () => {
    const name = itemInput.value.trim();
    if (name) {
        sendCmd("INSPECT " + name);
    }
})

refreshInvBtn.addEventListener("click", () => {
    requestInventory()
})

refreshEquipBtn.addEventListener("click", () => {
    sendCmd("EQUIPMENT");
})

function renderStatus(hp, maxHp, status, inCombatFlag, attack, defense) {
    hpText.textContent = hp + " / " + maxHp;
    if (attack !== undefined) { atkText.textContent = attack; }
    if (defense !== undefined) { defText.textContent = defense; }
    const baseStatus = status || "healthy";
    const nowInCombat = Boolean(inCombatFlag) || baseStatus.toLowerCase().includes("combat") || baseStatus.toLowerCase() === "ongoing";
    if (nowInCombat && !baseStatus.toLowerCase().includes("combat")) {
        combatStatus.textContent = baseStatus.toLowerCase() === "ongoing" ? "In combat" : `${baseStatus} | In combat`;
    } else {
        combatStatus.textContent = baseStatus;
    }
    const pct = maxHp > 0 ? Math.max(0, Math.min(100, (hp / maxHp) * 100)) : 0;
    hpBarFill.style.width = pct + "%";
    if (pct <= 10) {hpBarFill.style.background = "#e74c3c";}
    else if (pct <= 30) {hpBarFill.style.background = "#e7a03c";}
    else {hpBarFill.style.background = "#2ecc71";}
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

inspectTargetBtn.addEventListener("click", () => {
    const target = targetInput.value.trim();
    if (target) {
        sendCmd("INSPECT " + target);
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

function formatInspection(data) {
    const lines = [];
    if (data.description) {
        lines.push(data.description);
    }
    if (data.item) {
        const it = data.item;
        const meta = [it.quality, it.type, it.value !== undefined ? `${it.value}g` : ""].filter(Boolean);
        if (meta.length > 0) {
            lines.push(`Info: ${meta.join(" | ")}`);
        }
        if (it.stats) {
            const stats = [];
            if (it.stats.attack) stats.push(`ATK +${it.stats.attack}`);
            if (it.stats.defense) stats.push(`DEF +${it.stats.defense}`);
            if (it.stats.max_hp) stats.push(`Max HP +${it.stats.max_hp}`);
            if (it.stats.heal) stats.push(`Heal +${it.stats.heal}`);
            if (stats.length > 0) {
                lines.push(`Stats: ${stats.join(" | ")}`);
            }
        }
    }
    if (data.npc) {
        const n = data.npc;
        const tags = [n.behavior];
        if (n.is_boss) tags.push("Boss");
        if (n.is_merchant) tags.push("Merchant");
        lines.push(`Info: ${tags.filter(Boolean).join(" | ")}`);
        if (n.stats) {
            lines.push(`Stats: HP ${n.stats.current_hp}/${n.stats.max_hp} | ATK ${n.stats.attack} | DEF ${n.stats.defense}`);
        }
    }
    return lines.join("\n") || "Nothing notable.";
}

function createItemCard(item) {
    const card = document.createElement("div");
    card.classList.add("entity-card");
    if (itemCustomClasses[item]) {
        card.classList.add(itemCustomClasses[item]);
    }

    const sprite = document.createElement("div");
    sprite.classList.add("entity-sprite");
    const spriteSrc = itemSprites[item];
    if (spriteSrc) {
        sprite.classList.add("has-image");
        const img = document.createElement("img");
        img.src = spriteSrc;
        img.alt = item;
        img.classList.add("item-img");
        const label = document.createElement("span");
        label.classList.add("entity-label");
        label.textContent = item;
        sprite.appendChild(img);
        sprite.appendChild(label);
    } else {
        sprite.textContent = item;
    }

    const actions = document.createElement("div");
    actions.classList.add("entity-actions");
    actions.hidden = true;

    const takeBtn = document.createElement("button");
    takeBtn.textContent = "Take";
    takeBtn.addEventListener("click", () => {
        sendCmd("TAKE " + item);
        actions.hidden = true;
    });
    actions.appendChild(takeBtn);

    const inspectBtn = document.createElement("button");
    inspectBtn.textContent = "Inspect";
    inspectBtn.addEventListener("click", () => {
        sendCmd("INSPECT " + item);
        actions.hidden = true;
    });
    actions.appendChild(inspectBtn);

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
    if (npcCustomClasses[npc]) {
        card.classList.add(npcCustomClasses[npc]);
    }

    const sprite = document.createElement("div");
    sprite.classList.add("entity-sprite");
    const spriteSrc = npcSprites[npc];
    if (spriteSrc) {
        sprite.classList.add("has-image");
        const img = document.createElement("img");
        img.src = spriteSrc;
        img.alt = npc;
        img.classList.add("npc-img");
        const label = document.createElement("span");
        label.classList.add("entity-label");
        label.textContent = npc;
        sprite.appendChild(img);
        sprite.appendChild(label);
    } else {
        sprite.textContent = npc;
    }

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

    const inspectBtn = document.createElement("button");
    inspectBtn.textContent = "Inspect";
    inspectBtn.addEventListener("click", () => {
        sendCmd("INSPECT " + npc);
        actions.hidden = true;
    });
    actions.appendChild(inspectBtn);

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
    lastQuests = quests || [];
    questsList.textContent = "";
    if (lastQuests.length === 0) {
        questsList.textContent = "No active quests.";
        return ;
    }
    for (const q of lastQuests) {
        const questRow = document.createElement("div");
        questRow.classList.add("quest-row");
        if (typeof q === "string") {
            const label = document.createElement("span");
            const prog = questProgress[q];
            label.textContent = prog ? `${q} (${prog})` : q;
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

    stopRoomPoll();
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
        if (silentLookPending && event.data.startsWith("OK {")) {
            try {
                const data = JSON.parse(event.data.slice(3));
                if (data.room && !Array.isArray(data.room)) {
                    silentLookPending = false;
                    if (roomSignature(data) !== lastRoomSig) {
                        renderRoom(data);
                    }
                    return;
                }
            } catch {}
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
            startRoomPoll();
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
                    renderStatus(data.hp, data.max_hp, data.status, data.in_combat, data.attack, data.defense);
                    return ;
                }
                if (data.combat_status !== undefined || data.damage !== undefined) {
                    const pHp = data.player_hp ?? data.attacker_hp;
                    const pMax = data.player_max_hp ?? 100;
                    const status = data.combat_status || data.status || "combat";
                    const dealt = data.damage_dealt ?? data.damage ?? 0;
                    const taken = data.damage_received ?? 0;
                    const stillFighting = status === "ongoing" || status === "combat";
                    if (pHp !== undefined) {
                        renderStatus(pHp, pMax, status, stillFighting);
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
                if (data.target_type !== undefined) {
                    showDialogue(data.name || data.id || "Inspect", formatInspection(data));
                    return ;
                }
                if (data.quest_id !== undefined) {
                    if (data.reward_items !== undefined || data.reward_currency !== undefined) {
                        showDialogue("Quest Complete!", `${data.quest_name || data.quest_id} (+${data.reward_currency ?? 0}g)`);
                        delete questProgress[data.quest_name];
                        delete questProgress[data.quest_id];
                        requestQuests();
                        requestInventory();
                        sendCmd("BALANCE");
                    } else if (data.target_requirement !== undefined) {
                        const prog = `${data.current_progress ?? 0} / ${data.target_requirement}`;
                        const key = data.quest_name || data.quest_id;
                        questProgress[key] = prog;
                        const targetLine = data.target ? `Target: ${data.target}\n` : "";
                        showDialogue(key, `${targetLine}Progress: ${prog}`);
                        if (lastQuests.length > 0) {
                            renderQuests(lastQuests);
                        }
                        if (!lastQuests.includes(key)) {
                            requestQuests();
                        }
                    } else {
                        showDialogue("Quest", `${data.quest_name || data.quest_id}: ${data.description || data.target || ""}`);
                        requestQuests();
                    }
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
            silentLookPending = false;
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
        if (event.data === "OK enemies") {
            showDialogue("ENCOUNTER!", "Hostile enemies are here! Use Attack, Defend, or Flee.");
            sendCmd("STATUS");
            return;
        }
        if (event.data.startsWith("EVT ROOM COMBAT ")) {
            sendCmd("STATUS");
            sendCmd("LOOK");
            return;
        }
        if (event.data.endsWith(" equipped") || event.data.endsWith(" unequipped")) {
            requestInventory();
            sendCmd("EQUIPMENT");
            sendCmd("STATUS");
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
            atkText.textContent = "--";
            defText.textContent = "--";
            dialogueBox.hidden = true;
            lastTalkTarget = "";
            inCombat = false;
            pendingInvite = "";
            invitePopup.hidden = true
            renderEquipment({});
            renderQuests([]);
            goldText.textContent = "--";
            roomPlayers.textContent = "none";
            shopBox.hidden = true;
            pendingShopNpc = "";
            pendingLists.length = 0;
            questProgress = {};
            lastQuests = [];
            stopRoomPoll();
            lastRoomSig = "";
            viewport.style.backgroundImage = "";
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
