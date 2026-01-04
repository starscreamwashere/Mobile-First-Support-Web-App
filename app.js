// app.js

// Dummy Data
const dummyTickets = [
    { id: 101, subject: "App crashing on start", status: "open", date: "2023-10-24", preview: "Whenever I open the app..." },
    { id: 102, subject: "Billing Inquiry", status: "pending", date: "2023-10-23", preview: "I was charged twice for..." }
];

const dummyUsers = [
    { id: 1, name: "John Doe", email: "john@example.com" },
    { id: 2, name: "Jane Smith", email: "jane@example.com" }
];

// Helper to show Toast (Bonus)
function showToast(message) {
    const toast = document.createElement('div');
    toast.style.cssText = `
        position: absolute; top: 20px; left: 50%; transform: translateX(-50%);
        background: #333; color: white; padding: 10px 20px; border-radius: 20px;
        z-index: 100; font-size: 0.9rem;
    `;
    toast.innerText = message;
    document.querySelector('.app-container').appendChild(toast);
    setTimeout(() => toast.remove(), 3000);
}

// Chat Logic
function initChat() {
    const chatForm = document.getElementById('chat-form');
    const msgList = document.getElementById('message-list');

    if (!chatForm) return;

    chatForm.onsubmit = (e) => {
        e.preventDefault();
        const input = document.getElementById('chat-input');
        if (!input.value) return;

        appendMessage('user', input.value);
        const text = input.value;
        input.value = '';

        setTimeout(() => {
            appendMessage('bot', "Thanks, we are looking into it.");
        }, 500);
    };

    function appendMessage(sender, text) {
        const div = document.createElement('div');
        div.style.margin = "10px 0";
        div.style.textAlign = sender === 'user' ? 'right' : 'left';
        div.innerHTML = `<span style="display:inline-block; padding:10px; border-radius:10px; background:${sender === 'user' ? '#2563eb' : '#e2e8f0'}; color:${sender === 'user' ? 'white' : 'black'}">${text}</span>`;
        msgList.appendChild(div);
        msgList.scrollTop = msgList.scrollHeight;
    }
}

// Ticket Form Logic
function initTicketForm() {
    const form = document.getElementById('ticket-form');
    if(form) {
        form.onsubmit = (e) => {
            e.preventDefault();
            showToast("Ticket Created Successfully!");
            form.reset();
        }
    }
}

document.addEventListener('DOMContentLoaded', () => {
    initChat();
    initTicketForm();
});