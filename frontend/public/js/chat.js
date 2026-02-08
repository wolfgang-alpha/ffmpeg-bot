// Chat and WebSocket handling

class ChatManager {
    constructor() {
        this.chatMessages = document.getElementById('chat-messages');
        this.chatInput = document.getElementById('chat-input');
        this.sendBtn = document.getElementById('send-btn');
        this.ws = null;
        this.currentCommand = null;

        this.setupEventListeners();
    }

    setupEventListeners() {
        this.sendBtn.addEventListener('click', () => {
            this.sendMessage();
        });

        this.chatInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault();
                this.sendMessage();
            }
        });
    }

    connectWebSocket() {
        const wsUrl = apiClient.getWebSocketUrl();
        console.log('Connecting to WebSocket:', wsUrl);

        this.ws = new WebSocket(wsUrl);

        this.ws.onopen = () => {
            console.log('WebSocket connected');
            this.addSystemMessage('Connected to FFmpeg Bot');
        };

        this.ws.onmessage = (event) => {
            try {
                const message = JSON.parse(event.data);
                this.handleWebSocketMessage(message);
            } catch (error) {
                console.error('Failed to parse WebSocket message:', error);
            }
        };

        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error);
            this.addErrorMessage('WebSocket connection error');
        };

        this.ws.onclose = () => {
            console.log('WebSocket closed');
            // Attempt to reconnect after 3 seconds
            setTimeout(() => {
                if (apiClient.sessionId) {
                    this.connectWebSocket();
                }
            }, 3000);
        };
    }

    handleWebSocketMessage(message) {
        console.log('WebSocket message:', message);

        switch (message.type) {
            case 'connected':
                // Connection confirmed
                break;

            case 'llm_response':
                // Stream LLM response
                if (message.data && message.data.chunk) {
                    this.appendToLastMessage(message.data.chunk);
                }
                break;

            case 'command_ready':
                // Command extracted and validated
                if (message.data) {
                    this.currentCommand = message.data.command;
                    this.addCommandBlock(message.data.command, message.data.description);
                }
                break;

            case 'command_invalid':
                this.addErrorMessage(`Invalid command: ${message.error}`);
                break;

            case 'progress':
                // FFmpeg execution progress
                this.updateExecutionProgress(message.data);
                break;

            case 'execution_complete':
                this.handleExecutionComplete(message.data);
                break;

            case 'execution_failed':
                this.addErrorMessage(`Execution failed: ${message.error}`);
                this.hideExecutionProgress();
                break;

            case 'error':
                this.addErrorMessage(message.error || message.message);
                break;

            default:
                console.log('Unknown message type:', message.type);
        }
    }

    async sendMessage() {
        const message = this.chatInput.value.trim();
        if (!message) return;

        // Clear input
        this.chatInput.value = '';

        // Add user message to chat
        this.addUserMessage(message);

        // Disable send button
        this.sendBtn.disabled = true;

        try {
            // Create assistant message placeholder
            this.addAssistantMessage('');

            // Send to backend (response will stream via WebSocket)
            await apiClient.sendChatMessage(message);

        } catch (error) {
            console.error('Chat error:', error);
            this.addErrorMessage(`Failed to send message: ${error.message}`);
        } finally {
            this.sendBtn.disabled = false;
        }
    }

    addUserMessage(text) {
        const div = document.createElement('div');
        div.className = 'message user';
        div.textContent = text;
        this.chatMessages.appendChild(div);
        this.scrollToBottom();
    }

    addAssistantMessage(text) {
        const div = document.createElement('div');
        div.className = 'message assistant';
        div.textContent = text;
        this.chatMessages.appendChild(div);
        this.scrollToBottom();
        return div;
    }

    appendToLastMessage(text) {
        const messages = this.chatMessages.querySelectorAll('.message.assistant');
        if (messages.length > 0) {
            const lastMessage = messages[messages.length - 1];
            lastMessage.textContent += text;
            this.scrollToBottom();
        }
    }

    addCommandBlock(command, description) {
        const div = document.createElement('div');
        div.className = 'message assistant';
        div.innerHTML = `
            <p>${description || 'Command ready to execute:'}</p>
            <div class="command-block">${this.escapeHtml(command)}</div>
            <button class="execute-btn" onclick="chatManager.executeCommand('${this.escapeHtml(command)}')">
                ▶️ Execute Command
            </button>
        `;
        this.chatMessages.appendChild(div);
        this.scrollToBottom();
    }

    addSystemMessage(text) {
        const div = document.createElement('div');
        div.className = 'message system';
        div.textContent = text;
        this.chatMessages.appendChild(div);
        this.scrollToBottom();
    }

    addErrorMessage(text) {
        const div = document.createElement('div');
        div.className = 'message error';
        div.textContent = '❌ ' + text;
        this.chatMessages.appendChild(div);
        this.scrollToBottom();
    }

    async executeCommand(command) {
        this.addSystemMessage('Executing FFmpeg command...');
        this.showExecutionProgress();

        try {
            await apiClient.executeCommand(command);
        } catch (error) {
            console.error('Execution error:', error);
            this.addErrorMessage(`Execution failed: ${error.message}`);
            this.hideExecutionProgress();
        }
    }

    showExecutionProgress() {
        const statusDiv = document.getElementById('execution-status');
        statusDiv.style.display = 'block';
        document.getElementById('execution-progress-bar').style.width = '0%';
        document.getElementById('execution-status-text').textContent = 'Starting...';
    }

    updateExecutionProgress(progress) {
        const statusText = document.getElementById('execution-status-text');

        if (progress.frame && progress.fps) {
            statusText.textContent = `Frame: ${progress.frame} | FPS: ${progress.fps} | Time: ${progress.time || 'N/A'}`;
        }

        // Simple progress animation
        const progressBar = document.getElementById('execution-progress-bar');
        const currentWidth = parseFloat(progressBar.style.width) || 0;
        progressBar.style.width = Math.min(currentWidth + 5, 90) + '%';
    }

    hideExecutionProgress() {
        setTimeout(() => {
            document.getElementById('execution-status').style.display = 'none';
        }, 2000);
    }

    handleExecutionComplete(data) {
        this.addSystemMessage('✅ Execution complete!');
        document.getElementById('execution-progress-bar').style.width = '100%';
        this.hideExecutionProgress();

        // Refresh output files list
        if (window.app) {
            window.app.loadOutputFiles();
        }
    }

    scrollToBottom() {
        this.chatMessages.scrollTop = this.chatMessages.scrollHeight;
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
}

let chatManager;
