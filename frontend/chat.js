class ChatApp {
    constructor() {
        this.socket = null;
        this.username = localStorage.getItem('chatUsername') || '';
        this.roomId = 'general';
        this.isConnected = false;
        
        this.initializeElements();
        this.attachEventListeners();
        this.requestNotificationPermission();
        
        // Auto-fill username
        if (this.username) {
            this.usernameInput.value = this.username;
        }
    }

    initializeElements() {
        this.usernameInput = document.getElementById('usernameInput');
        this.connectBtn = document.getElementById('connectBtn');
        this.messageInput = document.getElementById('messageInput');
        this.sendBtn = document.getElementById('sendBtn');
        this.messagesContainer = document.getElementById('messagesContainer');
        this.statusDot = document.getElementById('statusDot');
        this.statusText = document.getElementById('statusText');
        this.userCount = document.getElementById('userCount');
        this.notification = document.getElementById('notification');
    }

    attachEventListeners() {
        this.connectBtn.addEventListener('click', () => this.connect());
        this.usernameInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') this.connect();
        });
        this.messageInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') this.sendMessage();
        });
        this.sendBtn.addEventListener('click', () => this.sendMessage());
    }

    handleUsernameChange() {
        const username = this.usernameInput.value.trim();
        this.sendBtn.disabled = !username || !this.isConnected;
    }

    async connect() {
        const username = this.usernameInput.value.trim();
        if (!username || this.isConnected || this.socket) return;

        this.username = username;
        
        try {
            const wsEndpoint = 'wss://7yviz57693.execute-api.us-east-1.amazonaws.com/prod';
            this.socket = new WebSocket(`${wsEndpoint}?username=${encodeURIComponent(username)}`);
            
            this.socket.onopen = () => this.handleConnect();
            this.socket.onmessage = (event) => this.handleMessage(event);
            this.socket.onclose = () => this.handleDisconnect();
            this.socket.onerror = (error) => this.handleError(error);
            
        } catch (error) {
            this.socket = null;
            this.showNotification('Connection failed', 'error');
        }
    }

    handleConnect() {
        if (this.isConnected) return;
        
        this.isConnected = true;
        this.statusDot.classList.add('connected');
        this.statusText.textContent = 'Connected';
        this.sendBtn.disabled = false;
        this.messageInput.disabled = false;
        this.usernameInput.disabled = true;
        this.connectBtn.disabled = true;
        
        this.addSystemMessage(`Connected as ${this.username}`);
        this.showNotification('Connected to chat!', 'success');
    }

    handleMessage(event) {
        try {
            const data = JSON.parse(event.data);
            
            // Handle user count updates
            if (data.type === 'userCount') {
                this.userCount.textContent = data.count;
                return;
            }
            
            // Validate message data
            if (!data.username || !data.message || !data.timestamp) {
                return;
            }
            
            // Only display messages from others
            if (data.username !== this.username) {
                this.displayMessage(data);
                
                // Show browser notification
                if ('Notification' in window && Notification.permission === 'granted') {
                    new Notification(`${data.username}:`, {
                        body: data.message,
                        icon: '/favicon.ico'
                    });
                }
            }
        } catch (error) {
            console.error('Error parsing message:', error);
        }
    }

    handleDisconnect() {
        this.isConnected = false;
        this.socket = null;
        this.statusDot.classList.remove('connected');
        this.statusText.textContent = 'Disconnected';
        this.sendBtn.disabled = true;
        this.messageInput.disabled = true;
        this.usernameInput.disabled = false;
        this.connectBtn.disabled = false;
        
        this.addSystemMessage('Disconnected from chat');
    }

    handleError(error) {
        console.error('WebSocket error:', error);
        this.showNotification('Connection error occurred', 'error');
    }

    sendMessage() {
        const message = this.messageInput.value.trim();
        if (!message || !this.isConnected) return;

        const messageData = {
            action: 'sendMessage',
            room_id: this.roomId,
            username: this.username,
            message: message,
            timestamp: Date.now()
        };

        try {
            // Show own message immediately
            this.displayMessage(messageData);
            // Send to server
            this.socket.send(JSON.stringify(messageData));
            this.messageInput.value = '';
        } catch (error) {
            this.showNotification('Failed to send message', 'error');
        }
    }

    displayMessage(data) {
        const messageDiv = document.createElement('div');
        messageDiv.className = `message ${data.username === this.username ? 'own' : 'other'}`;
        
        const timestamp = new Date(data.timestamp).toLocaleTimeString();
        
        messageDiv.innerHTML = `
            <div class="message-info">${data.username} • ${timestamp}</div>
            ${this.escapeHtml(data.message)}
        `;
        
        this.messagesContainer.appendChild(messageDiv);
        this.scrollToBottom();
    }

    addSystemMessage(message) {
        const messageDiv = document.createElement('div');
        messageDiv.className = 'message other';
        messageDiv.innerHTML = `
            <div class="message-info">System</div>
            ${this.escapeHtml(message)}
        `;
        
        this.messagesContainer.appendChild(messageDiv);
        this.scrollToBottom();
    }

    scrollToBottom() {
        this.messagesContainer.scrollTop = this.messagesContainer.scrollHeight;
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    showNotification(message, type = 'info') {
        this.notification.textContent = message;
        this.notification.className = `notification ${type}`;
        this.notification.style.display = 'block';
        
        setTimeout(() => {
            this.notification.style.display = 'none';
        }, 3000);
    }

    requestNotificationPermission() {
        if ('Notification' in window && Notification.permission === 'default') {
            Notification.requestPermission();
        }
    }
}

// Main app initialization
document.addEventListener('DOMContentLoaded', () => {
    const token = localStorage.getItem('chatToken');
    const username = localStorage.getItem('chatUsername');
    
    if (!token || !username) {
        // Show auth section
        document.getElementById('authSection').style.display = 'flex';
        document.getElementById('chatSection').style.display = 'none';
    } else {
        // Show chat section and initialize
        document.getElementById('authSection').style.display = 'none';
        document.getElementById('chatSection').style.display = 'flex';
        new ChatApp();
    }
});

// Auth functions
function switchTab(tab) {
    document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
    document.querySelector(`[onclick="switchTab('${tab}')"]`).classList.add('active');
    
    document.querySelectorAll('.form-section').forEach(f => f.classList.remove('active'));
    document.getElementById(tab + 'Form').classList.add('active');
}

async function signup() {
    const username = document.getElementById('signupUsername').value.trim();
    const email = document.getElementById('signupEmail').value.trim();
    const password = document.getElementById('signupPassword').value.trim();
    const messageDiv = document.getElementById('signupMessage');

    if (!username || !email || !password) {
        messageDiv.innerHTML = '<div class="error">All fields are required</div>';
        return;
    }

    try {
        const response = await fetch('https://mbx9dxar46.execute-api.us-east-1.amazonaws.com/prod/signup', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, email, password })
        });

        const result = await response.json();
        
        if (response.ok) {
            messageDiv.innerHTML = '<div class="success">Account created! Please login.</div>';
            setTimeout(() => switchTab('login'), 2000);
        } else {
            messageDiv.innerHTML = `<div class="error">${result.message}</div>`;
        }
    } catch (error) {
        messageDiv.innerHTML = '<div class="error">Network error. Please try again.</div>';
    }
}

async function login() {
    const username = document.getElementById('loginUsername').value.trim();
    const password = document.getElementById('loginPassword').value.trim();
    const messageDiv = document.getElementById('loginMessage');

    if (!username || !password) {
        messageDiv.innerHTML = '<div class="error">Username and password are required</div>';
        return;
    }

    try {
        const response = await fetch('https://mbx9dxar46.execute-api.us-east-1.amazonaws.com/prod/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        const result = await response.json();
        
        if (response.ok) {
            localStorage.setItem('chatToken', result.token);
            localStorage.setItem('chatUsername', username);
            
            // Switch to chat view
            document.getElementById('authSection').style.display = 'none';
            document.getElementById('chatSection').style.display = 'flex';
            new ChatApp();
        } else {
            messageDiv.innerHTML = `<div class="error">${result.message}</div>`;
        }
    } catch (error) {
        messageDiv.innerHTML = '<div class="error">Network error. Please try again.</div>';
    }
}

// Logout function
function logout() {
    localStorage.removeItem('chatToken');
    localStorage.removeItem('chatUsername');
    location.reload();
}

// Enter key support for auth forms
document.addEventListener('keypress', (e) => {
    if (e.key === 'Enter') {
        const authSection = document.getElementById('authSection');
        if (authSection.style.display !== 'none') {
            const activeForm = document.querySelector('.form-section.active');
            if (activeForm && activeForm.id === 'loginForm') {
                login();
            } else if (activeForm && activeForm.id === 'signupForm') {
                signup();
            }
        }
    }
});