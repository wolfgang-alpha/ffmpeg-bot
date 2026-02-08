# FFmpeg Bot

AI-powered media processing system that allows users to interact with FFmpeg through natural language using an LLM (Ollama). Each user session runs in an isolated Docker container for safe execution.

## Features

- 🤖 **Natural Language Interface**: Describe what you want in plain English
- 🔒 **Isolated Execution**: Each session runs in its own Docker container
- 📤 **Drag & Drop Upload**: Easy file upload interface
- 💬 **Real-time Chat**: WebSocket-based communication with the LLM
- 📊 **Progress Tracking**: See FFmpeg execution progress in real-time
- 📥 **Easy Downloads**: Download processed files with one click
- 🧹 **Auto Cleanup**: Sessions and containers automatically cleaned after 30 minutes of inactivity

## Architecture

```
[User Browser] → [Nginx] → [Go Backend] → [Docker Daemon]
                                ↓              ↓
                        [Ollama LLM]    [FFmpeg Containers]
```

## Prerequisites

- Docker and Docker Compose
- Ollama running at `192.168.0.60:11424` (or update in docker-compose.yml)
- Sufficient disk space for media files

## Quick Start

1. **Clone/navigate to the project directory**:
   ```bash
   cd /home/kasm-user/share/docker/ffmpeg-bot
   ```

2. **Start the services**:
   ```bash
   docker-compose up -d
   ```

3. **Check logs**:
   ```bash
   docker-compose logs -f
   ```

4. **Open in browser**:
   ```
   http://localhost:8080
   ```

## Usage

1. **Upload a File**: Drag and drop or click to browse for media files
2. **Ask the Assistant**: Type what you want to do (e.g., "Convert to GIF", "Extract audio", "Compress video")
3. **Review the Command**: The LLM will generate an FFmpeg command
4. **Execute**: Click the execute button to run the command
5. **Download**: Download your processed file from the outputs section

## Example Queries

- "Convert my video to GIF at 10fps"
- "Extract the audio as MP3"
- "Compress the video to 720p"
- "Trim the first 30 seconds"
- "Create a thumbnail at 5 seconds"
- "Convert to WebM format"
- "Add a fade in effect"

## Configuration

Edit `docker-compose.yml` to change:

- **OLLAMA_URL**: Ollama server address
- **SESSION_TIMEOUT**: How long sessions stay alive (default: 30m)
- **MAX_FILE_SIZE**: Maximum upload size (default: 500MB)
- **CONTAINER_CPUS**: CPU limit per container (default: 2)
- **CONTAINER_MEMORY**: Memory limit per container (default: 2g)
- **MAX_CONTAINERS**: Maximum concurrent containers (default: 50)
- **FFMPEG_TIMEOUT**: Maximum execution time (default: 10m)

## Project Structure

```
ffmpeg-bot/
├── backend/                 # Go backend service
│   ├── internal/
│   │   ├── api/            # HTTP handlers, routes, WebSocket
│   │   ├── session/        # Session management
│   │   ├── docker/         # Docker client and execution
│   │   ├── llm/            # Ollama integration
│   │   ├── storage/        # File management
│   │   └── config/         # Configuration
│   ├── pkg/
│   │   ├── logger/         # Structured logging
│   │   └── utils/          # Helper functions
│   └── main.go             # Entry point
│
├── frontend/               # Frontend static files
│   ├── public/
│   │   ├── index.html     # Main page
│   │   ├── css/           # Styles
│   │   └── js/            # JavaScript
│   └── nginx.conf         # Nginx config
│
├── sessions/              # Session file storage (auto-created)
└── docker-compose.yml     # Orchestration
```

## API Endpoints

### Session Management
- `POST /api/sessions` - Create new session
- `GET /api/sessions/{id}` - Get session info
- `DELETE /api/sessions/{id}` - Delete session

### File Operations
- `POST /api/sessions/{id}/upload` - Upload file
- `GET /api/sessions/{id}/files?type=uploads|outputs` - List files
- `GET /api/sessions/{id}/download/{filename}?type=uploads|outputs` - Download file

### LLM & Execution
- `POST /api/sessions/{id}/chat` - Send message to LLM
- `POST /api/sessions/{id}/execute` - Execute FFmpeg command
- `GET /ws?session={id}` - WebSocket connection

## Security

- Command validation prevents shell injection
- Containers run with `--network=none` (no network access)
- File paths restricted to `/workspace/`
- Resource limits prevent abuse
- Automatic cleanup prevents resource leaks

## Troubleshooting

### Backend fails to start
```bash
# Check Docker socket permissions
ls -l /var/run/docker.sock

# Check logs
docker-compose logs backend
```

### Cannot connect to Ollama
```bash
# Test Ollama connection
curl http://192.168.0.60:11424/api/tags

# Update OLLAMA_URL in docker-compose.yml if needed
```

### FFmpeg container not starting
```bash
# Check Docker daemon
docker ps

# Manually pull FFmpeg image
docker pull jrottenberg/ffmpeg:latest
```

### File upload fails
- Check `MAX_FILE_SIZE` setting
- Ensure sufficient disk space
- Check nginx client_max_body_size

## Development

### Run backend locally
```bash
cd backend
go mod download
go run main.go
```

### Run frontend locally
```bash
cd frontend/public
python3 -m http.server 8080
```

### Rebuild containers
```bash
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

## Cleanup

```bash
# Stop services
docker-compose down

# Remove volumes and session files
docker-compose down -v
rm -rf sessions/*

# Remove all FFmpeg containers
docker ps -a | grep ffmpeg | awk '{print $1}' | xargs docker rm -f
```

## Future Enhancements

- Azure OpenAI integration
- Redis for session persistence
- User authentication
- Preset command library
- Visual timeline editor
- Batch processing
- Metrics and monitoring

## License

MIT

## Contributing

Contributions welcome! Please open an issue or PR.
