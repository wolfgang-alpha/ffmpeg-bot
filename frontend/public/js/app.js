// Main application

class App {
    constructor() {
        this.sessionStatus = document.getElementById('session-status');
        this.outputFilesList = document.getElementById('output-files-list');
        this.emptyOutput = document.getElementById('empty-output');
    }

    async init() {
        try {
            // Update status
            this.updateStatus('Creating session...', 'loading');

            // Create session
            const session = await apiClient.createSession();
            console.log('Session created:', session);

            this.updateStatus(`Session active (ID: ${session.session_id.substring(0, 8)}...)`, 'success');

            // Initialize managers
            window.uploadManager = uploadManager = new UploadManager();
            window.chatManager = chatManager = new ChatManager();

            // Connect WebSocket
            chatManager.connectWebSocket();

            // Add welcome message
            chatManager.addSystemMessage('Welcome! Upload a media file and ask me to process it.');
            chatManager.addAssistantMessage('I can help you with video conversion, audio extraction, compression, and more. Just upload your files and tell me what you need!');

        } catch (error) {
            console.error('Initialization error:', error);
            this.updateStatus('Failed to initialize session', 'error');
            alert('Failed to start application. Please refresh the page.');
        }
    }

    updateStatus(text, type = 'info') {
        this.sessionStatus.textContent = text;
        this.sessionStatus.className = type;
    }

    async loadOutputFiles() {
        try {
            const data = await apiClient.listFiles('outputs');
            const files = data.files || [];

            this.outputFilesList.innerHTML = '';

            if (files.length === 0) {
                this.emptyOutput.style.display = 'block';
            } else {
                this.emptyOutput.style.display = 'none';

                files.forEach(file => {
                    const li = document.createElement('li');
                    li.innerHTML = `
                        <div>
                            <strong>${file.name}</strong><br>
                            <small>${this.formatFileSize(file.size)}</small>
                        </div>
                        <a href="${apiClient.getDownloadUrl(file.name, 'outputs')}"
                           class="btn btn-success"
                           download="${file.name}">
                            📥 Download
                        </a>
                    `;
                    this.outputFilesList.appendChild(li);
                });
            }
        } catch (error) {
            console.error('Failed to load output files:', error);
        }
    }

    formatFileSize(bytes) {
        if (bytes === 0) return '0 Bytes';
        const k = 1024;
        const sizes = ['Bytes', 'KB', 'MB', 'GB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
    }
}

// Initialize app when DOM is ready
let app;
document.addEventListener('DOMContentLoaded', () => {
    app = new App();
    window.app = app;
    app.init();
});
