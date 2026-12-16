const loginPanel = document.querySelector("#login-panel");
const chatPanel = document.querySelector("#chat-panel");
const serverInput = document.querySelector("#server");
const inviteInput = document.querySelector("#invite");
const nameInput = document.querySelector("#name");
const roomInput = document.querySelector("#room");
const loginButton = document.querySelector("#login-button");
const statusText = document.querySelector("#status");
const messages = document.querySelector("#messages");
const messageForm = document.querySelector("#message-form");
const messageInput = document.querySelector("#message-input");
const roomLabel = document.querySelector("#room-label");
const nameLabel = document.querySelector("#name-label");

let socket = null;

function defaultServerAddress() {
    const params = new URLSearchParams(window.location.search);
    const requested = params.get("server");
    if (requested && requested.trim()) {
        return requested.trim();
    }
    try {
        const saved = window.localStorage.getItem("fgo-chat-server");
        if (saved && saved.trim()) {
            return saved.trim();
        }
    } catch (error) {
        return "";
    }
    return "";
}

function normalizeAPIBase(raw) {
    let value = raw.trim();
    if (!value) {
        return "";
    }
    if (!/^https?:\/\//i.test(value)) {
        value = `http://${value}`;
    }
    try {
        const parsed = new URL(value);
        if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
            return "";
        }
        return `${parsed.protocol}//${parsed.host}`;
    } catch (error) {
        return "";
    }
}

serverInput.value = defaultServerAddress();

function appendMessage(text) {
    const item = document.createElement("div");
    item.className = "message";
    item.textContent = text;
    messages.appendChild(item);
    messages.scrollTop = messages.scrollHeight;
}

function setStatus(text) {
    statusText.textContent = text;
}

async function loginAndJoin() {
    const apiBase = normalizeAPIBase(serverInput.value);
    const invite = inviteInput.value.trim();
    const name = nameInput.value.trim();
    const room = roomInput.value.trim();
    if (!apiBase) {
        setStatus("Server address must be http://host:port or host:port.");
        return;
    }
    if (!invite || !name || !room) {
        setStatus("Invite code, name, and room are required.");
        return;
    }
    loginButton.disabled = true;
    setStatus("Logging in...");
    try {
        const loginResponse = await fetch(`${apiBase}/api/login`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ invite, name }),
        });
        const loginData = await loginResponse.json();
        if (!loginResponse.ok) {
            throw new Error(loginData.error || "login failed");
        }
        const joinResponse = await fetch(`${apiBase}/api/join`, {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
                "Authorization": `Bearer ${loginData.token}`,
            },
            body: JSON.stringify({ room }),
        });
        const joinData = await joinResponse.json();
        if (!joinResponse.ok) {
            throw new Error(joinData.error || "join failed");
        }
        try {
            window.localStorage.setItem("fgo-chat-server", apiBase);
        } catch (error) {
            // localStorage may be unavailable; the address still works for this session.
        }
        const wsBase = apiBase.replace(/^http/, "ws");
        const wsURL = `${wsBase}/ws?token=${encodeURIComponent(loginData.token)}&room=${encodeURIComponent(room)}`;
        socket = new WebSocket(wsURL);
        socket.addEventListener("open", () => {
            setStatus("");
            loginPanel.hidden = true;
            chatPanel.hidden = false;
            roomLabel.textContent = joinData.room;
            nameLabel.textContent = joinData.name;
            messageInput.focus();
        });
        socket.addEventListener("message", (event) => {
            appendMessage(event.data);
        });
        socket.addEventListener("close", () => {
            chatPanel.hidden = true;
            loginPanel.hidden = false;
            loginButton.disabled = false;
            setStatus("Disconnected. You can join again.");
            socket = null;
        });
        socket.addEventListener("error", () => {
            setStatus("WebSocket connection failed.");
        });
    } catch (error) {
        setStatus(error.message || "request failed");
        loginButton.disabled = false;
    }
}

loginButton.addEventListener("click", loginAndJoin);

messageForm.addEventListener("submit", (event) => {
    event.preventDefault();
    const text = messageInput.value.trim();
    if (!text || !socket || socket.readyState !== WebSocket.OPEN) {
        return;
    }
    socket.send(text);
    messageInput.value = "";
    messageInput.focus();
});
