# ⚡ The Unfair Race (Adaletsiz Yarış)

A chaotic real-time multiplayer clicker game where the server actively sabotages players. Built with Go and raw HTML/JS.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![WebSocket](https://img.shields.io/badge/WebSocket-Real--time-purple)

## 🎮 What is this?

This is a multiplayer clicker game with a twist: **the server is alive and chaotic**. 

Players connect via WebSockets and spam a button to increase their progress bar. But every 2-5 seconds, the "Chaos Engine" kicks in and randomly sabotages everyone.

## 🌀 Chaos Events

| Event | Effect |
|-------|--------|
| 💸 **Tax Audit** | The leader loses 20% of their score |
| 📡 **Packet Loss** | All clicks are ignored for 1 second |
| ⚖️ **Socialism** | Points transferred from the richest to the poorest player |
| 🚀 **Boost** | A random player receives 50 free clicks |

## 🛠️ Tech Stack

- **Backend:** Go (Standard `net/http` + `gorilla/websocket`)
- **Frontend:** Vanilla HTML5, CSS3, JavaScript
- **Architecture:** Single-file application with embedded frontend
- **Concurrency:** `sync.RWMutex` for thread-safe game state

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher

### Run the Game

```bash
# Clone the repository
git clone https://github.com/YOUR_USERNAME/the-unfair-race.git
cd the-unfair-race

# Install dependencies
go mod tidy

# Run the server
go run main.go
```

Then open **http://localhost:8080** in multiple browser tabs to play!

## 🎯 How to Play

1. Open the game in your browser
2. Enter your name (optional)
3. **Click the button** or press **SPACEBAR** to score points
4. Watch the chaos unfold as the server messes with everyone
5. Try to stay on top of the leaderboard!

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      main.go                            │
├─────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────┐  │
│  │   HTTP      │  │  WebSocket  │  │  Chaos Engine   │  │
│  │   Handler   │  │   Handler   │  │   (Goroutine)   │  │
│  └─────────────┘  └─────────────┘  └─────────────────┘  │
│         │                │                  │           │
│         ▼                ▼                  ▼           │
│  ┌──────────────────────────────────────────────────┐   │
│  │              Game State (sync.RWMutex)           │   │
│  │  - Players map                                   │   │
│  │  - Connections map                               │   │
│  │  - Chaos Events log                              │   │
│  └──────────────────────────────────────────────────┘   │
│                          │                              │
│                          ▼                              │
│  ┌──────────────────────────────────────────────────┐   │
│  │         Broadcast Engine (100ms ticker)          │   │
│  └──────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

### Key Components

- **HTTP Handler:** Serves the embedded HTML/CSS/JS frontend
- **WebSocket Handler:** Manages player connections and click events
- **Chaos Engine:** Background goroutine that triggers random events every 2-5 seconds
- **Broadcast Engine:** Sends game state to all connected clients every 100ms
- **Game State:** Thread-safe state managed with `sync.RWMutex`

## 🎨 Features

- 🌙 **Dark Mode** with cyberpunk aesthetics
- 🔥 **Real-time** updates via WebSocket
- 📊 **Live leaderboard** with progress bars
- 📜 **Chaos event log** showing recent server actions
- ⌨️ **Keyboard support** (Spacebar to click)
- 🔗 **Single-file deployment** - everything in `main.go`

## 📁 Project Structure

```
the-unfair-race/
├── main.go          # Complete application (server + frontend)
├── go.mod           # Go module definition
├── go.sum           # Dependency checksums
└── README.md        # This file
```

## 🤝 Contributing

Feel free to open issues or submit pull requests! Some ideas:

- [ ] Add more chaos events
- [ ] Implement player avatars
- [ ] Add sound effects
- [ ] Create a "spectator" mode
- [ ] Add game rounds with winners

## 📄 License

MIT License - feel free to use this for learning, fun, or chaos!

---

**Made with 💜 and a bit of chaos**
