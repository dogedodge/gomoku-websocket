package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有跨域请求
	},
}

// Player 玩家结构
type Player struct {
	Conn *websocket.Conn
	Room string
	Role string // "black" 或 "white"
}

// GameRoom 游戏房间
type GameRoom struct {
	ID      string
	Players map[string]*Player
	Board   [15][15]string // 15x15棋盘
	Turn    string         // 当前轮到谁 "black" 或 "white"
	Mutex   sync.Mutex
}

// Message 消息结构
type Message struct {
	Type     string      `json:"type"` // "join", "move", "chat", "restart"
	Room     string      `json:"room,omitempty"`
	Role     string      `json:"role,omitempty"`
	Position [2]int      `json:"position,omitempty"` // [x, y]
	Content  string      `json:"content,omitempty"`
	Board    [15][15]string `json:"board,omitempty"`
	Turn		 string			 `json:"turn,omitempty"` // "black", "white"
}

var rooms = make(map[string]*GameRoom)
var roomsMutex sync.RWMutex

func main() {
	http.HandleFunc("/ws", handleWebSocket)
	http.Handle("/", http.FileServer(http.Dir("public")))
	
	fmt.Println("服务器启动在 :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket升级失败:", err)
		return
	}
	defer conn.Close()

	// 处理客户端消息
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("读取消息失败:", err)
			break
		}

		var message Message
		if err := json.Unmarshal(msg, &message); err != nil {
			log.Println("解析消息失败:", err)
			continue
		}

		switch message.Type {
		case "join":
			handleJoin(conn, message)
		case "move":
			handleMove(conn, message)
		case "chat":
			handleChat(conn, message)
		case "restart":
			handleRestart(conn, message)
		}
	}
}

func handleJoin(conn *websocket.Conn, msg Message) {
	// 先尝试用读锁获取房间
	roomsMutex.RLock()
	room, exists := rooms[msg.Room]
	roomsMutex.RUnlock()

	if !exists {
		// 房间不存在，需要创建，使用写锁
		roomsMutex.Lock()
		// 再次检查，防止其他goroutine已经创建
		room, exists = rooms[msg.Room]
		if !exists {
			// 创建新房间
			room = &GameRoom{
				ID:      msg.Room,
				Players: make(map[string]*Player),
				Board:   [15][15]string{},
				Turn:    "black",
			}
			rooms[msg.Room] = room
		}
		roomsMutex.Unlock()
	}

	// 使用房间级锁进行操作
	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	// 分配角色
	role := "black"
	if len(room.Players) >= 2 {
		// 房间已满
		response, _ := json.Marshal(Message{Type: "error", Content: "房间已满"})
		conn.WriteMessage(websocket.TextMessage, response)
		return
	} else if len(room.Players) == 1 {
		// 第二个玩家为白子
		role = "white"
	}

	// 创建玩家并加入房间
	player := &Player{Conn: conn, Room: msg.Room, Role: role}
	room.Players[role] = player

	// 发送加入成功消息
	response, _ := json.Marshal(Message{
		Type: "joined",
		Role: role,
		Board: room.Board,
		Content: fmt.Sprintf("你已加入房间 %s 作为 %s 方", msg.Room, role),
	})
	conn.WriteMessage(websocket.TextMessage, response)

	// 通知房间内所有玩家
	broadcastToRoom(room, Message{
		Type: "player_joined",
		Role: role,
		Content: fmt.Sprintf("%s 方玩家已加入", role),
	})

	// 如果房间已满，开始游戏
	if len(room.Players) == 2 {
		broadcastToRoom(room, Message{
			Type: "game_start",
			Content: "游戏开始，黑方先行",
			Turn: "black",
		})
	}
}

func handleMove(conn *websocket.Conn, msg Message) {
	// 使用读锁获取房间引用
	roomsMutex.RLock()
	room, exists := rooms[msg.Room]
	roomsMutex.RUnlock()

	if !exists {
		return
	}

	// 使用房间级锁进行操作
	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	// 检查是否是当前玩家的回合
	player := getPlayerByConn(room, conn)
	if player == nil || player.Role != room.Turn {
		return
	}

	// 检查位置是否有效
	x, y := msg.Position[0], msg.Position[1]
	if x < 0 || x >= 15 || y < 0 || y >= 15 || room.Board[x][y] != "" {
		return
	}

	// 落子
	room.Board[x][y] = player.Role

	// 切换回合
	if room.Turn == "black" {
		room.Turn = "white"
	} else {
		room.Turn = "black"
	}

	// 广播落子信息
	broadcastToRoom(room, Message{
		Type: "moved",
		Role: player.Role,
		Position: msg.Position,
		Turn: room.Turn,
		Board: room.Board,
	})

	// 检查胜利条件
	if checkWin(room.Board, msg.Position, player.Role) {
		broadcastToRoom(room, Message{
			Type: "win",
			Role: player.Role,
			Content: fmt.Sprintf("%s 方获胜!", player.Role),
		})
	}
}

func handleChat(conn *websocket.Conn, msg Message) {
	// 使用读锁获取房间引用
	roomsMutex.RLock()
	room, exists := rooms[msg.Room]
	roomsMutex.RUnlock()

	if !exists {
		return
	}

	// 使用房间级锁进行操作
	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	player := getPlayerByConn(room, conn)
	if player == nil {
		return
	}

	// 广播聊天消息
	broadcastToRoom(room, Message{
		Type: "chat",
		Role: player.Role,
		Content: msg.Content,
	})
}

func handleRestart(_ *websocket.Conn, msg Message) {
	// 使用读锁获取房间引用
	roomsMutex.RLock()
	room, exists := rooms[msg.Room]
	roomsMutex.RUnlock()

	if !exists {
		return
	}

	// 使用房间级锁进行操作
	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	// 重置游戏状态
	room.Board = [15][15]string{}
	room.Turn = "black"

	// 广播重新开始消息
	broadcastToRoom(room, Message{
		Type: "restarted",
		Board: room.Board,
		Turn: room.Turn,
		Content: "游戏已重新开始，黑方先行",
	})
}

func getPlayerByConn(room *GameRoom, conn *websocket.Conn) *Player {
	for _, player := range room.Players {
		if player.Conn == conn {
			return player
		}
	}
	return nil
}

func broadcastToRoom(room *GameRoom, msg Message) {
	data, _ := json.Marshal(msg)
	for _, player := range room.Players {
		player.Conn.WriteMessage(websocket.TextMessage, data)
	}
}

func checkWin(board [15][15]string, position [2]int, role string) bool {
	x, y := position[0], position[1]
	
	// 检查水平方向
	if countContinuous(board, x, y, 1, 0, role) >= 5 {
		return true
	}
	
	// 检查垂直方向
	if countContinuous(board, x, y, 0, 1, role) >= 5 {
		return true
	}
	
	// 检查左上到右下对角线
	if countContinuous(board, x, y, 1, 1, role) >= 5 {
		return true
	}
	
	// 检查右上到左下对角线
	if countContinuous(board, x, y, 1, -1, role) >= 5 {
		return true
	}
	
	return false
}

func countContinuous(board [15][15]string, x, y, dx, dy int, role string) int {
	count := 1 // 起始位置已经有一个棋子
	
	// 正向检查
	for i := 1; i < 5; i++ {
		nx, ny := x+i*dx, y+i*dy
		if nx < 0 || nx >= 15 || ny < 0 || ny >= 15 || board[nx][ny] != role {
			break
		}
		count++
	}
	
	// 反向检查
	for i := 1; i < 5; i++ {
		nx, ny := x-i*dx, y-i*dy
		if nx < 0 || nx >= 15 || ny < 0 || ny >= 15 || board[nx][ny] != role {
			break
		}
		count++
	}
	
	return count
}
