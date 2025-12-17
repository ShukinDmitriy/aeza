package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var (
	port     = flag.Int("port", 3000, "Port to listen on")
	upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true // Разрешаем все origin для теста
		},
	}
)

// HTML страница с JavaScript
const indexHTML = `
<!DOCTYPE html>
<html>
<head>
    <title>WebSocket Test</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        #status { padding: 10px; margin: 10px 0; border-radius: 5px; }
        .connected { background: #d4edda; color: #155724; }
        .disconnected { background: #f8d7da; color: #721c24; }
        #messages { 
            height: 300px; 
            overflow-y: auto; 
            border: 1px solid #ccc; 
            padding: 10px; 
            margin: 10px 0;
            font-family: monospace;
        }
        .message { margin: 5px 0; }
        .sent { color: blue; }
        .received { color: green; }
    </style>
</head>
<body>
    <h1>WebSocket Connection Test</h1>
    <div id="status" class="disconnected">Disconnected</div>
    
    <button onclick="connect()">Connect</button>
    <button onclick="disconnect()">Disconnect</button>
    <button onclick="clearMessages()">Clear</button>
    
    <div id="messages"></div>
    
    <script>
        let ws = null;
        let reconnectAttempts = 0;
        const maxReconnectAttempts = 10;
        
        function addMessage(text, type) {
            const messages = document.getElementById('messages');
            const message = document.createElement('div');
            message.className = 'message ' + type;
            message.textContent = '[' + new Date().toLocaleTimeString() + '] ' + text;
            messages.appendChild(message);
            messages.scrollTop = messages.scrollHeight;
        }
        
        function updateStatus(connected) {
            const status = document.getElementById('status');
            status.textContent = connected ? 'Connected' : 'Disconnected';
            status.className = connected ? 'connected' : 'disconnected';
        }
        
        function connect() {
            if (ws && ws.readyState === WebSocket.OPEN) {
                addMessage('Already connected', 'sent');
                return;
            }
            
            const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
            const wsUrl = protocol + '//' + window.location.host + '/ws';
            
            ws = new WebSocket(wsUrl);
            
            ws.onopen = function() {
                updateStatus(true);
                addMessage('Connected to WebSocket server', 'received');
                reconnectAttempts = 0;
            };
            
            ws.onmessage = function(event) {
                addMessage('Received: ' + event.data, 'received');
            };
            
            ws.onclose = function(event) {
                updateStatus(false);
                addMessage('Disconnected: ' + event.code + ' ' + event.reason, 'sent');
                
                // Автопереподключение с экспоненциальной задержкой
                if (reconnectAttempts < maxReconnectAttempts) {
                    reconnectAttempts++;
                    const delay = Math.min(1000 * Math.pow(1.5, reconnectAttempts), 10000);
                    addMessage('Reconnecting in ' + Math.round(delay/1000) + 's (attempt + ' reconnectAttempts + ')', 'sent');
                    setTimeout(connect, delay);
                }
            };

            ws.onerror = function(error) {
                addMessage('WebSocket error: ' + JSON.stringify(error), 'sent');
            };
        }

        function disconnect() {
            if (ws) {
                ws.close();
                ws = null;
                reconnectAttempts = maxReconnectAttempts;
                addMessage('Manually disconnected', 'sent');
            }
        }

        function clearMessages() {
            document.getElementById('messages').innerHTML = '';
        }

        // Автоподключение при загрузке страницы
        window.onload = function() {
            connect();
        };
    </script>
</body>
</html>
`

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	log.Printf("New WebSocket connection from %s", r.RemoteAddr)

	// Отправляем эхо-сообщения каждую секунду
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			message := fmt.Sprintf("Echo at %s", time.Now().Format("15:04:05"))

			if err := conn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
				log.Printf("Write error: %v", err)
				return
			}

			// Также читаем сообщения от клиента (неблокирующе)
			conn.SetReadDeadline(time.Now().Add(10 * time.Millisecond))
			_, msg, err := conn.ReadMessage()
			if err == nil {
				log.Printf("Received from client: %s", msg)
			}
		}
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, indexHTML)
}

func main() {
	flag.Parse()

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/ws", handleWebSocket)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Starting WebSocket server on %s", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("Server error:", err)
	}
}
