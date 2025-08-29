# Gomoku WebSocket Game

A real-time multiplayer Gomoku (Five in a Row) game built with Go and WebSocket technology.

## Features

- 🎮 Real-time multiplayer gameplay
- 🏠 Multiple game rooms support
- 💬 In-game chat functionality
- ♟️ 15×15 game board
- ⚫⚪ Black and white pieces
- 🔄 Game restart capability
- 🌐 WebSocket-based real-time communication

## Technology Stack

- **Backend**: Go (Golang) with gorilla/websocket
- **Frontend**: HTML5, CSS3, JavaScript
- **Protocol**: WebSocket with JSON messaging
- **Concurrency**: Go routines and mutex for thread safety

## Installation & Setup

### Prerequisites

- Go 1.25 or later
- Web browser with WebSocket support

### Running the Server

1. Clone or download the project
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Start the server:
   ```bash
   go run main.go
   ```
4. Open your browser and navigate to `http://localhost:8080`

## How to Play

1. **Join a Room**: Enter a room name and click "Join Room"
2. **Wait for Opponent**: The first player becomes Black, second becomes White
3. **Take Turns**: Players alternate placing pieces on the 15×15 board
4. **Win Condition**: Connect 5 pieces horizontally, vertically, or diagonally
5. **Chat**: Use the chat feature to communicate with your opponent
6. **Restart**: Click "Restart" to begin a new game

## Game Rules

- Black moves first
- Players alternate turns
- First to form a line of 5 consecutive pieces wins
- Pieces can be placed on any empty intersection
- Games can be restarted at any time

## Project Structure

```
gomoku-websocket/
├── main.go          # Go server with WebSocket handlers
├── go.mod          # Go module definition
├── go.sum          # Dependency checksums
├── public/
│   └── index.html  # Frontend HTML with game UI
└── docs/
    └── api.md      # API documentation (in Chinese)
```

## API Documentation

The WebSocket API uses JSON messages for all communication. For detailed API specifications, see [docs/api.md](docs/api.md).

### Message Types

- `join` - Join a game room
- `move` - Make a move on the board
- `chat` - Send a chat message
- `restart` - Restart the game

## Development

### Building

```bash
go build -o gomoku-server
```

### Testing

Start the server and open multiple browser tabs to test multiplayer functionality.

## License

This project is open source and available under the MIT License.

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.
