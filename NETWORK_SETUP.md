# 🌐 Network Setup Guide

## Playing Across Multiple Computers

### Quick Start (Local Network)

#### On the Server Computer:

1. **Find your local IP address:**
   ```bash
   # macOS/Linux
   ifconfig | grep "inet " | grep -v 127.0.0.1
   
   # Windows
   ipconfig | findstr IPv4
   ```
   
   Example output: `inet 192.168.1.100`

2. **Start the server:**
   ```bash
   go run main.go
   ```

3. **Check firewall settings:**
   ```bash
   # macOS - Allow incoming connections on port 8080
   # System Preferences → Security & Privacy → Firewall → Firewall Options
   # Add Go to allowed applications
   ```

#### On Player Computers:

1. **Open browser and navigate to:**
   ```
   http://192.168.1.100:8080
   ```
   (Replace `192.168.1.100` with your server's actual IP)

2. **Enter your name and start playing!**

### Troubleshooting

#### "Can't connect" from other computers:

1. **Verify server is running:**
   - Check terminal shows: "Server running at: http://localhost:8080"

2. **Test from server computer first:**
   - Open `http://localhost:8080` on the server computer
   - If this doesn't work, server isn't running properly

3. **Ping test from player computer:**
   ```bash
   ping 192.168.1.100
   ```
   - If ping fails, network connectivity issue

4. **Check firewall:**
   ```bash
   # macOS - Temporarily disable to test
   sudo /usr/libexec/ApplicationFirewall/socketfilterfw --setglobalstate off
   
   # Re-enable after testing
   sudo /usr/libexec/ApplicationFirewall/socketfilterfw --setglobalstate on
   ```

5. **Verify port is listening:**
   ```bash
   # On server computer
   lsof -i :8080
   ```
   Should show the Go process

#### WebSocket connection fails:

- Check browser console (F12) for errors
- Ensure using `http://` not `https://` (unless you've added SSL)
- Some corporate networks block WebSocket connections

### Advanced: Internet Access (Port Forwarding)

⚠️ **Warning:** This exposes your computer to the internet. Only do this if you understand the security implications.

1. **Find your public IP:**
   - Visit https://whatismyip.com

2. **Configure router port forwarding:**
   - Log into your router (usually 192.168.1.1 or 192.168.0.1)
   - Find "Port Forwarding" or "Virtual Server" settings
   - Forward external port 8080 to internal IP 192.168.1.100:8080

3. **Players connect using:**
   ```
   http://YOUR_PUBLIC_IP:8080
   ```

4. **Security recommendations:**
   - Only keep server running when playing
   - Use a non-standard port (e.g., 8765 instead of 8080)
   - Consider adding basic authentication
   - Monitor server logs for suspicious activity

### Cloud Deployment (Recommended for Internet Play)

Deploy to a cloud platform for reliable internet access:

#### Option 1: Railway.app (Easiest)
```bash
# Install Railway CLI
npm i -g @railway/cli

# Login and deploy
railway login
railway init
railway up
```

#### Option 2: Fly.io
```bash
# Install flyctl
curl -L https://fly.io/install.sh | sh

# Deploy
fly launch
fly deploy
```

#### Option 3: Heroku
```bash
# Install Heroku CLI
brew tap heroku/brew && brew install heroku

# Deploy
heroku create the-unfair-race
git push heroku main
```

### Network Performance Tips

- **Latency:** WebSocket updates every 100ms. On LAN: ~1-5ms delay. Over internet: ~20-100ms.
- **Bandwidth:** Very low! ~1-2 KB/s per player for game state updates.
- **Recommended:** 5-20 simultaneous players on a typical home network.

### Testing Multi-Computer Setup

1. **Test with multiple browser tabs first** (same computer)
2. **Test with phone on same WiFi** (different device, same network)
3. **Test with another computer on LAN**
4. **Only then try internet access** (if needed)
