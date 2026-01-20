package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ============================================================================
// GAME STATE & TYPES
// ============================================================================

type Player struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type ChaosEvent struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Time    int64  `json:"time"`
}

type GameState struct {
	sync.RWMutex
	Players       map[string]*Player    `json:"players"`
	ChaosEvents   []ChaosEvent          `json:"chaosEvents"`
	CurrentChaos  string                `json:"currentChaos"`
	PacketLoss    bool                  `json:"-"`
	Connections   map[string]*websocket.Conn `json:"-"`
}

type ClientMessage struct {
	Type string `json:"type"`
	Name string `json:"name,omitempty"`
}

type ServerMessage struct {
	Type         string       `json:"type"`
	Players      []*Player    `json:"players,omitempty"`
	ChaosEvents  []ChaosEvent `json:"chaosEvents,omitempty"`
	CurrentChaos string       `json:"currentChaos,omitempty"`
	PlayerID     string       `json:"playerId,omitempty"`
}

var (
	game = &GameState{
		Players:     make(map[string]*Player),
		ChaosEvents: make([]ChaosEvent, 0),
		Connections: make(map[string]*websocket.Conn),
	}

	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	chaosMessages = map[string]string{
		"tax_audit":  "💸 TAX AUDIT! The leader just got audited! -20% score!",
		"packet_loss": "📡 PACKET LOSS! All clicks ignored for 1 second!",
		"socialism":  "⚖️ SOCIALISM! Points redistributed from rich to poor!",
		"boost":      "🚀 BOOST! Random player got 50 free clicks!",
		"quiet":      "😈 The server is plotting something...",
	}
)

// ============================================================================
// CHAOS ENGINE - The Heart of Unfairness
// ============================================================================

func chaosEngine() {
	for {
		// Random delay between 2-5 seconds
		delay := time.Duration(2000+rand.Intn(3000)) * time.Millisecond
		time.Sleep(delay)

		game.Lock()
		if len(game.Players) == 0 {
			game.CurrentChaos = chaosMessages["quiet"]
			game.Unlock()
			continue
		}

		// Pick a random chaos event
		events := []string{"tax_audit", "packet_loss", "socialism", "boost"}
		event := events[rand.Intn(len(events))]

		var eventMsg string

		switch event {
		case "tax_audit":
			eventMsg = executeTaxAudit()
		case "packet_loss":
			eventMsg = executePacketLoss()
		case "socialism":
			eventMsg = executeSocialism()
		case "boost":
			eventMsg = executeBoost()
		}

		if eventMsg != "" {
			game.CurrentChaos = eventMsg
			game.ChaosEvents = append(game.ChaosEvents, ChaosEvent{
				Type:    event,
				Message: eventMsg,
				Time:    time.Now().UnixMilli(),
			})
			// Keep only last 10 events
			if len(game.ChaosEvents) > 10 {
				game.ChaosEvents = game.ChaosEvents[len(game.ChaosEvents)-10:]
			}
		}
		game.Unlock()
	}
}

func executeTaxAudit() string {
	leader := findLeader()
	if leader == nil || leader.Score == 0 {
		return ""
	}
	taxAmount := leader.Score / 5 // 20%
	leader.Score -= taxAmount
	return fmt.Sprintf("💸 TAX AUDIT! %s got audited and lost %d points!", leader.Name, taxAmount)
}

func executePacketLoss() string {
	game.PacketLoss = true
	go func() {
		time.Sleep(1 * time.Second)
		game.Lock()
		game.PacketLoss = false
		game.Unlock()
	}()
	return "📡 PACKET LOSS! All clicks ignored for 1 second!"
}

func executeSocialism() string {
	if len(game.Players) < 2 {
		return ""
	}
	
	rich := findLeader()
	poor := findLoser()
	
	if rich == nil || poor == nil || rich.ID == poor.ID || rich.Score == 0 {
		return ""
	}
	
	transfer := rich.Score / 4 // 25% transfer
	rich.Score -= transfer
	poor.Score += transfer
	
	return fmt.Sprintf("⚖️ SOCIALISM! Took %d points from %s and gave them to %s!", transfer, rich.Name, poor.Name)
}

func executeBoost() string {
	players := getPlayerSlice()
	if len(players) == 0 {
		return ""
	}
	lucky := players[rand.Intn(len(players))]
	lucky.Score += 50
	return fmt.Sprintf("🚀 BOOST! %s got 50 free clicks from the server!", lucky.Name)
}

func findLeader() *Player {
	var leader *Player
	for _, p := range game.Players {
		if leader == nil || p.Score > leader.Score {
			leader = p
		}
	}
	return leader
}

func findLoser() *Player {
	var loser *Player
	for _, p := range game.Players {
		if loser == nil || p.Score < loser.Score {
			loser = p
		}
	}
	return loser
}

func getPlayerSlice() []*Player {
	players := make([]*Player, 0, len(game.Players))
	for _, p := range game.Players {
		players = append(players, p)
	}
	return players
}

// ============================================================================
// BROADCAST ENGINE
// ============================================================================

func broadcastEngine() {
	ticker := time.NewTicker(100 * time.Millisecond)
	for range ticker.C {
		game.RLock()
		msg := ServerMessage{
			Type:         "state",
			Players:      getPlayerSlice(),
			ChaosEvents:  game.ChaosEvents,
			CurrentChaos: game.CurrentChaos,
		}
		data, _ := json.Marshal(msg)
		
		for id, conn := range game.Connections {
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				log.Printf("Error writing to %s: %v", id, err)
			}
		}
		game.RUnlock()
	}
}

// ============================================================================
// WEBSOCKET HANDLER
// ============================================================================

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	playerID := fmt.Sprintf("player_%d", time.Now().UnixNano())
	
	// Add connection and player
	game.Lock()
	game.Connections[playerID] = conn
	game.Players[playerID] = &Player{
		ID:    playerID,
		Name:  fmt.Sprintf("Racer%d", rand.Intn(9999)),
		Score: 0,
	}
	game.Unlock()

	// Send player their ID
	welcome := ServerMessage{
		Type:     "welcome",
		PlayerID: playerID,
	}
	welcomeData, _ := json.Marshal(welcome)
	conn.WriteMessage(websocket.TextMessage, welcomeData)

	log.Printf("Player %s connected", playerID)

	// Handle messages
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Player %s disconnected: %v", playerID, err)
			break
		}

		var msg ClientMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		game.Lock()
		switch msg.Type {
		case "click":
			if !game.PacketLoss {
				if player, ok := game.Players[playerID]; ok {
					player.Score++
				}
			}
		case "setName":
			if player, ok := game.Players[playerID]; ok && msg.Name != "" {
				player.Name = msg.Name
			}
		}
		game.Unlock()
	}

	// Cleanup
	game.Lock()
	delete(game.Connections, playerID)
	delete(game.Players, playerID)
	game.Unlock()

	conn.Close()
}

// ============================================================================
// HTML TEMPLATE
// ============================================================================

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>⚡ The Unfair Race</title>
    <link href="https://fonts.googleapis.com/css2?family=Orbitron:wght@400;700;900&family=Rajdhani:wght@400;500;700&display=swap" rel="stylesheet">
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        :root {
            --neon-pink: #ff006e;
            --neon-cyan: #00f5ff;
            --neon-purple: #8b00ff;
            --neon-green: #00ff88;
            --neon-yellow: #ffff00;
            --dark-bg: #0a0a0f;
            --dark-surface: #12121a;
            --dark-border: #1a1a2e;
        }

        body {
            font-family: 'Rajdhani', sans-serif;
            background: var(--dark-bg);
            color: #fff;
            min-height: 100vh;
            overflow-x: hidden;
        }

        /* Animated Background */
        body::before {
            content: '';
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: 
                radial-gradient(ellipse at 50% 0%, rgba(139, 0, 255, 0.15) 0%, transparent 50%),
                radial-gradient(ellipse at 100% 100%, rgba(0, 245, 255, 0.1) 0%, transparent 50%),
                radial-gradient(ellipse at 0% 100%, rgba(255, 0, 110, 0.1) 0%, transparent 50%);
            pointer-events: none;
            z-index: -1;
        }

        /* Grid Lines */
        body::after {
            content: '';
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background-image: 
                linear-gradient(rgba(0, 245, 255, 0.03) 1px, transparent 1px),
                linear-gradient(90deg, rgba(0, 245, 255, 0.03) 1px, transparent 1px);
            background-size: 50px 50px;
            pointer-events: none;
            z-index: -1;
        }

        .container {
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
        }

        /* Header */
        .header {
            text-align: center;
            padding: 40px 20px;
            position: relative;
        }

        .title {
            font-family: 'Orbitron', sans-serif;
            font-size: 3.5rem;
            font-weight: 900;
            text-transform: uppercase;
            background: linear-gradient(135deg, var(--neon-cyan), var(--neon-pink), var(--neon-purple));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
            text-shadow: 0 0 40px rgba(0, 245, 255, 0.5);
            animation: titleGlow 3s ease-in-out infinite;
            letter-spacing: 4px;
        }

        @keyframes titleGlow {
            0%, 100% { filter: drop-shadow(0 0 20px rgba(0, 245, 255, 0.8)); }
            50% { filter: drop-shadow(0 0 40px rgba(255, 0, 110, 0.8)); }
        }

        .subtitle {
            font-size: 1.2rem;
            color: var(--neon-cyan);
            margin-top: 10px;
            opacity: 0.8;
            letter-spacing: 8px;
            text-transform: uppercase;
        }

        /* Main Layout */
        .game-grid {
            display: grid;
            grid-template-columns: 1fr 350px;
            gap: 30px;
            margin-top: 30px;
        }

        @media (max-width: 900px) {
            .game-grid {
                grid-template-columns: 1fr;
            }
        }

        /* Cards */
        .card {
            background: linear-gradient(135deg, rgba(18, 18, 26, 0.9), rgba(26, 26, 46, 0.9));
            border: 1px solid var(--dark-border);
            border-radius: 16px;
            padding: 24px;
            position: relative;
            overflow: hidden;
        }

        .card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            height: 2px;
            background: linear-gradient(90deg, var(--neon-cyan), var(--neon-pink), var(--neon-purple));
        }

        .card-title {
            font-family: 'Orbitron', sans-serif;
            font-size: 1.1rem;
            color: var(--neon-cyan);
            margin-bottom: 20px;
            display: flex;
            align-items: center;
            gap: 10px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }

        /* Click Area */
        .click-area {
            text-align: center;
            padding: 40px;
        }

        .click-btn {
            width: 200px;
            height: 200px;
            border-radius: 50%;
            background: linear-gradient(145deg, var(--neon-purple), var(--neon-pink));
            border: none;
            cursor: pointer;
            position: relative;
            font-family: 'Orbitron', sans-serif;
            font-size: 1.5rem;
            color: white;
            text-transform: uppercase;
            letter-spacing: 2px;
            transition: all 0.1s ease;
            box-shadow: 
                0 0 30px rgba(139, 0, 255, 0.5),
                0 0 60px rgba(255, 0, 110, 0.3),
                inset 0 0 30px rgba(255, 255, 255, 0.1);
        }

        .click-btn:hover {
            transform: scale(1.05);
            box-shadow: 
                0 0 50px rgba(139, 0, 255, 0.7),
                0 0 100px rgba(255, 0, 110, 0.5),
                inset 0 0 40px rgba(255, 255, 255, 0.2);
        }

        .click-btn:active {
            transform: scale(0.95);
        }

        .click-btn::before {
            content: '';
            position: absolute;
            top: -5px;
            left: -5px;
            right: -5px;
            bottom: -5px;
            border-radius: 50%;
            border: 2px solid var(--neon-cyan);
            opacity: 0.5;
            animation: pulse 2s ease-in-out infinite;
        }

        @keyframes pulse {
            0%, 100% { transform: scale(1); opacity: 0.5; }
            50% { transform: scale(1.1); opacity: 0; }
        }

        .your-score {
            font-family: 'Orbitron', sans-serif;
            font-size: 4rem;
            background: linear-gradient(135deg, var(--neon-cyan), var(--neon-green));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            margin-top: 30px;
        }

        .score-label {
            color: rgba(255, 255, 255, 0.5);
            font-size: 0.9rem;
            text-transform: uppercase;
            letter-spacing: 4px;
        }

        /* Name Input */
        .name-input-wrapper {
            margin-top: 20px;
        }

        .name-input {
            background: rgba(0, 0, 0, 0.3);
            border: 1px solid var(--dark-border);
            border-radius: 8px;
            padding: 12px 20px;
            color: white;
            font-family: 'Rajdhani', sans-serif;
            font-size: 1rem;
            text-align: center;
            width: 200px;
            transition: all 0.3s ease;
        }

        .name-input:focus {
            outline: none;
            border-color: var(--neon-cyan);
            box-shadow: 0 0 20px rgba(0, 245, 255, 0.3);
        }

        /* Leaderboard */
        .leaderboard {
            list-style: none;
        }

        .leaderboard-item {
            display: flex;
            align-items: center;
            gap: 15px;
            padding: 15px;
            margin-bottom: 10px;
            background: rgba(0, 0, 0, 0.3);
            border-radius: 12px;
            border: 1px solid var(--dark-border);
            transition: all 0.3s ease;
        }

        .leaderboard-item.you {
            border-color: var(--neon-cyan);
            background: rgba(0, 245, 255, 0.1);
        }

        .leaderboard-item:first-child {
            border-color: var(--neon-yellow);
            background: rgba(255, 255, 0, 0.1);
        }

        .rank {
            width: 35px;
            height: 35px;
            display: flex;
            align-items: center;
            justify-content: center;
            background: linear-gradient(135deg, var(--neon-purple), var(--neon-pink));
            border-radius: 8px;
            font-family: 'Orbitron', sans-serif;
            font-weight: bold;
        }

        .leaderboard-item:first-child .rank {
            background: linear-gradient(135deg, #ffd700, #ffaa00);
        }

        .player-info {
            flex: 1;
        }

        .player-name {
            font-weight: 600;
            color: white;
        }

        .player-score {
            font-family: 'Orbitron', sans-serif;
            color: var(--neon-cyan);
            font-size: 1.2rem;
        }

        .progress-bar-wrapper {
            width: 100%;
            height: 6px;
            background: rgba(0, 0, 0, 0.3);
            border-radius: 3px;
            margin-top: 8px;
            overflow: hidden;
        }

        .progress-bar {
            height: 100%;
            background: linear-gradient(90deg, var(--neon-cyan), var(--neon-green));
            border-radius: 3px;
            transition: width 0.1s ease;
        }

        /* Chaos Panel */
        .chaos-current {
            background: linear-gradient(135deg, rgba(139, 0, 255, 0.2), rgba(255, 0, 110, 0.2));
            border: 1px solid var(--neon-purple);
            border-radius: 12px;
            padding: 20px;
            text-align: center;
            margin-bottom: 20px;
            font-size: 1.1rem;
            animation: chaosPulse 2s ease-in-out infinite;
        }

        @keyframes chaosPulse {
            0%, 100% { box-shadow: 0 0 20px rgba(139, 0, 255, 0.3); }
            50% { box-shadow: 0 0 40px rgba(255, 0, 110, 0.5); }
        }

        .chaos-log {
            max-height: 300px;
            overflow-y: auto;
        }

        .chaos-log::-webkit-scrollbar {
            width: 6px;
        }

        .chaos-log::-webkit-scrollbar-track {
            background: rgba(0, 0, 0, 0.3);
            border-radius: 3px;
        }

        .chaos-log::-webkit-scrollbar-thumb {
            background: var(--neon-purple);
            border-radius: 3px;
        }

        .chaos-event {
            padding: 12px;
            margin-bottom: 8px;
            background: rgba(0, 0, 0, 0.3);
            border-radius: 8px;
            border-left: 3px solid var(--neon-pink);
            font-size: 0.9rem;
            animation: fadeIn 0.3s ease;
        }

        @keyframes fadeIn {
            from { opacity: 0; transform: translateX(-10px); }
            to { opacity: 1; transform: translateX(0); }
        }

        .chaos-time {
            font-size: 0.75rem;
            color: rgba(255, 255, 255, 0.4);
            margin-top: 5px;
        }

        /* Connection Status */
        .status {
            position: fixed;
            bottom: 20px;
            right: 20px;
            display: flex;
            align-items: center;
            gap: 8px;
            background: rgba(0, 0, 0, 0.8);
            padding: 10px 16px;
            border-radius: 20px;
            font-size: 0.85rem;
        }

        .status-dot {
            width: 8px;
            height: 8px;
            border-radius: 50%;
            background: var(--neon-green);
            animation: statusPulse 1.5s ease-in-out infinite;
        }

        .status-dot.disconnected {
            background: var(--neon-pink);
            animation: none;
        }

        @keyframes statusPulse {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.5; }
        }

        /* Packet Loss Overlay */
        .packet-loss-overlay {
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(255, 0, 0, 0.1);
            pointer-events: none;
            z-index: 1000;
            display: none;
        }

        .packet-loss-overlay.active {
            display: block;
            animation: glitch 0.1s infinite;
        }

        @keyframes glitch {
            0% { transform: translate(0); }
            25% { transform: translate(-2px, 2px); }
            50% { transform: translate(2px, -2px); }
            75% { transform: translate(-2px, -2px); }
            100% { transform: translate(2px, 2px); }
        }

        /* Floating Particles */
        .particles {
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            pointer-events: none;
            z-index: -1;
            overflow: hidden;
        }

        .particle {
            position: absolute;
            width: 4px;
            height: 4px;
            background: var(--neon-cyan);
            border-radius: 50%;
            animation: float 15s infinite linear;
            opacity: 0.6;
        }

        @keyframes float {
            0% {
                transform: translateY(100vh) translateX(0);
                opacity: 0;
            }
            10% {
                opacity: 0.6;
            }
            90% {
                opacity: 0.6;
            }
            100% {
                transform: translateY(-100vh) translateX(100px);
                opacity: 0;
            }
        }
    </style>
</head>
<body>
    <div class="particles" id="particles"></div>
    <div class="packet-loss-overlay" id="packetLossOverlay"></div>

    <div class="container">
        <header class="header">
            <h1 class="title">⚡ The Unfair Race</h1>
            <p class="subtitle">Adaletsiz Yarış</p>
        </header>

        <div class="game-grid">
            <div class="main-area">
                <div class="card click-area">
                    <button class="click-btn" id="clickBtn">
                        CLICK!
                    </button>
                    <div class="your-score" id="yourScore">0</div>
                    <div class="score-label">Your Score</div>
                    <div class="name-input-wrapper">
                        <input type="text" class="name-input" id="nameInput" placeholder="Enter your name..." maxlength="20">
                    </div>
                </div>

                <div class="card">
                    <div class="card-title">🏆 Leaderboard</div>
                    <ul class="leaderboard" id="leaderboard">
                        <!-- Dynamically populated -->
                    </ul>
                </div>
            </div>

            <div class="sidebar">
                <div class="card">
                    <div class="card-title">😈 Chaos Engine</div>
                    <div class="chaos-current" id="currentChaos">
                        Initializing chaos...
                    </div>
                    <div class="chaos-log" id="chaosLog">
                        <!-- Dynamically populated -->
                    </div>
                </div>
            </div>
        </div>
    </div>

    <div class="status">
        <div class="status-dot" id="statusDot"></div>
        <span id="statusText">Connecting...</span>
    </div>

    <script>
        // Generate floating particles
        const particlesContainer = document.getElementById('particles');
        for (let i = 0; i < 30; i++) {
            const particle = document.createElement('div');
            particle.className = 'particle';
            particle.style.left = Math.random() * 100 + '%';
            particle.style.animationDelay = Math.random() * 15 + 's';
            particle.style.animationDuration = (10 + Math.random() * 10) + 's';
            const colors = ['#00f5ff', '#ff006e', '#8b00ff', '#00ff88'];
            particle.style.background = colors[Math.floor(Math.random() * colors.length)];
            particlesContainer.appendChild(particle);
        }

        let ws;
        let myPlayerId = null;
        let reconnectAttempts = 0;
        const maxReconnectAttempts = 5;

        const clickBtn = document.getElementById('clickBtn');
        const yourScore = document.getElementById('yourScore');
        const leaderboard = document.getElementById('leaderboard');
        const currentChaos = document.getElementById('currentChaos');
        const chaosLog = document.getElementById('chaosLog');
        const nameInput = document.getElementById('nameInput');
        const statusDot = document.getElementById('statusDot');
        const statusText = document.getElementById('statusText');
        const packetLossOverlay = document.getElementById('packetLossOverlay');

        let lastEventCount = 0;

        function connect() {
            const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
            ws = new WebSocket(protocol + '//' + window.location.host + '/ws');

            ws.onopen = () => {
                console.log('Connected to server');
                statusDot.classList.remove('disconnected');
                statusText.textContent = 'Connected';
                reconnectAttempts = 0;
            };

            ws.onclose = () => {
                console.log('Disconnected from server');
                statusDot.classList.add('disconnected');
                statusText.textContent = 'Disconnected';
                
                if (reconnectAttempts < maxReconnectAttempts) {
                    reconnectAttempts++;
                    setTimeout(connect, 2000);
                    statusText.textContent = 'Reconnecting...';
                }
            };

            ws.onerror = (error) => {
                console.error('WebSocket error:', error);
            };

            ws.onmessage = (event) => {
                const data = JSON.parse(event.data);
                
                if (data.type === 'welcome') {
                    myPlayerId = data.playerId;
                    console.log('My player ID:', myPlayerId);
                } else if (data.type === 'state') {
                    updateGameState(data);
                }
            };
        }

        function updateGameState(state) {
            // Update current chaos message
            if (state.currentChaos) {
                currentChaos.textContent = state.currentChaos;
                
                // Check for packet loss
                if (state.currentChaos.includes('PACKET LOSS')) {
                    packetLossOverlay.classList.add('active');
                    setTimeout(() => {
                        packetLossOverlay.classList.remove('active');
                    }, 1000);
                }
            }

            // Update chaos log
            if (state.chaosEvents && state.chaosEvents.length > lastEventCount) {
                chaosLog.innerHTML = '';
                state.chaosEvents.slice().reverse().forEach(event => {
                    const eventEl = document.createElement('div');
                    eventEl.className = 'chaos-event';
                    eventEl.innerHTML = ` + "`" + `
                        <div>${event.message}</div>
                        <div class="chaos-time">${new Date(event.time).toLocaleTimeString()}</div>
                    ` + "`" + `;
                    chaosLog.appendChild(eventEl);
                });
                lastEventCount = state.chaosEvents.length;
            }

            // Update leaderboard
            if (state.players) {
                // Sort by score descending
                const sortedPlayers = state.players.sort((a, b) => b.score - a.score);
                const maxScore = Math.max(...sortedPlayers.map(p => p.score), 100);

                leaderboard.innerHTML = '';
                sortedPlayers.forEach((player, index) => {
                    const isYou = player.id === myPlayerId;
                    if (isYou) {
                        yourScore.textContent = player.score;
                    }

                    const li = document.createElement('li');
                    li.className = 'leaderboard-item' + (isYou ? ' you' : '');
                    li.innerHTML = ` + "`" + `
                        <div class="rank">${index + 1}</div>
                        <div class="player-info">
                            <div class="player-name">${player.name}${isYou ? ' (YOU)' : ''}</div>
                            <div class="progress-bar-wrapper">
                                <div class="progress-bar" style="width: ${(player.score / maxScore) * 100}%"></div>
                            </div>
                        </div>
                        <div class="player-score">${player.score}</div>
                    ` + "`" + `;
                    leaderboard.appendChild(li);
                });
            }
        }

        // Click handler
        clickBtn.addEventListener('click', () => {
            if (ws && ws.readyState === WebSocket.OPEN) {
                ws.send(JSON.stringify({ type: 'click' }));
                
                // Visual feedback
                clickBtn.style.transform = 'scale(0.9)';
                setTimeout(() => {
                    clickBtn.style.transform = '';
                }, 50);
            }
        });

        // Keyboard support (spacebar to click)
        document.addEventListener('keydown', (e) => {
            if (e.code === 'Space' && document.activeElement !== nameInput) {
                e.preventDefault();
                clickBtn.click();
            }
        });

        // Name change
        let nameTimeout;
        nameInput.addEventListener('input', () => {
            clearTimeout(nameTimeout);
            nameTimeout = setTimeout(() => {
                if (ws && ws.readyState === WebSocket.OPEN && nameInput.value.trim()) {
                    ws.send(JSON.stringify({ type: 'setName', name: nameInput.value.trim() }));
                }
            }, 300);
        });

        // Start connection
        connect();
    </script>
</body>
</html>`

// ============================================================================
// HTTP HANDLERS
// ============================================================================

func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("game").Parse(htmlTemplate))
	tmpl.Execute(w, nil)
}

// ============================================================================
// MAIN
// ============================================================================

func main() {
	rand.Seed(time.Now().UnixNano())

	// Start the chaos engine
	go chaosEngine()

	// Start the broadcast engine
	go broadcastEngine()

	// Routes
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/ws", handleWebSocket)

	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println("  ⚡ THE UNFAIR RACE ⚡")
	fmt.Println("  Server running at: http://localhost:8080")
	fmt.Println("  Open multiple browser tabs to play!")
	fmt.Println("═══════════════════════════════════════════════════════")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
