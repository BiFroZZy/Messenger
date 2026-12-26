package websocket
import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

// Определение структуры сообщения
type Message struct{ 
	Username string `json:"username"`
	Content string 	`json:"content"`
	Time string 	`json:"time"`
}
// Определяем структуру клиента 
type Client struct { 
	conn 		*websocket.Conn
	send 		chan models.Message
	stopPing 	chan bool
}
var (
	clients    = make(map[*Client]bool)
	clientsMux = &sync.Mutex{}
	broadcast  = make(chan models.Message, 100) 

	redisClient *redis.Client
	maxMessages int64 = 250 // Максимальное количество сообщений, которое можно сохранить в Redis 
)
// Инициальзация Redis через переменные окружения 
func init(){
	// address := fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT"))
	password := os.Getenv("REDIS_PASSWORD")
	redisClient = redis.NewClient(&redis.Options{
		// Addr: "localhost:6379",
		Addr: "redis:6379",
		Password: password,
		DB: 0,
	})
	_, err := redisClient.Ping(context.Background()).Result()
	if err != nil{
		log.Printf("Невозможно подключиться к Redis!%v", err)
	}else{
		log.Println("Победа! Подключение к Redis!")
	}
}
// Сохранение сообщений в Redis
func SaveMessages(msg Message){
	// Сначала преобразуем сообщение в JSON
	msgJSON, err := json.Marshal(msg) 
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}
	// Затем закидываем сериализованнное сообщение в Redis
	if err := redisClient.LPush(context.Background(), os.Getenv("REDIS_KEY"), msgJSON).Err(); err != nil{
		logger.Err(err).Msg("Error occured")
	} 
	if err := redisClient.LTrim(context.Background(), os.Getenv("REDIS_KEY"), 0, maxMessages-1).Err(); err != nil{
		logger.Err(err).Msg("Error occured")
	}
}

func SendHistory(ws *websocket.Conn){
	messages, err := redisClient.LRange(context.Background(), os.Getenv("REDIS_KEY"), 0, maxMessages-1).Result()
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}
	if len(messages) == 0 {
		logger.Err(err).Msg("Error occured")
	}
	for i := len(messages)-1; i >= 0; i--{
		var msg models.Message
		if err := json.Unmarshal([]byte(messages[i]), &msg); err != nil{
			logger.Err(err).Msg("Error occured")
		}
		if err := ws.WriteJSON(msg); err != nil{
			logger.Err(err).Msg("Error occured")
		}
	}
}

// Функция, сохраняющая историю чата
func GetHistory(c echo.Context){
	messages, err := redisClient.LRange(context.Background(), os.Getenv("REDIS_KEY"), 0, maxMessages-1).Result()
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}  
	var res []models.Message
	for i := len(messages)-1; i >=0; i--{
		var msg models.Message
		if err := json.Unmarshal([]byte(messages[i]), &msg); err != nil{
			logger.Err(err).Msg("Error occured")
			continue
		}
		res = append(res, msg)
	} 
	c.Response().Header().Set("Content-Type", "application/json")
	json.NewEncoder(c.Response()).Encode(res)
}
func HandleConnections(c echo.Context) error {
	upgrader := websocket.Upgrader{
		ReadBufferSize: 1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool{
			return true
	},}
	ws, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		logger.Err(err).Msg("Error occured")
		return nil
	}
	defer ws.Close()
	ws.SetReadDeadline(time.Now().Add(180 * time.Second)) 
    ws.SetPongHandler(func(string) error { 
        ws.SetReadDeadline(time.Now().Add(180 * time.Second)) 
        return nil 
    })	
	client := &Client{ 
		conn: ws,
		send: make(chan models.Message, 100),
		stopPing: make(chan bool),
	}
	go PingClient(client)
	
	RegisterClient(client) // Регистрируем клиента
	defer UnregisterClient(client) // Удаляем клиента при отключении
	SendHistory(ws)

// Читаем сообщения от клиента
	for { 
		var msg models.Message
		err := ws.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Err(err).Msg("Error occured")
			}
			break
		}
		msg.Time = time.Now().Format("15:04") 
		logger.Info().Msg(msg.Content)

		SaveMessages(msg)
		broadcast <- msg 
	}
	return nil
}
func PingClient(client *Client){
	ticker := time.NewTicker(30 * time.Second) 
    defer ticker.Stop()
    for { 
        select {
        case <-ticker.C:
            client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
            if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                logger.Err(err).Msg("Error occured")
                return
            }
        case <-client.stopPing: 
            return
        }
    }
}
// Регистрация клиента
func RegisterClient(client *Client) { 
	clientsMux.Lock()
	defer clientsMux.Unlock()
	clients[client] = true
	newClientMessage := models.Message{ 
		Username: "System",
		Content: "Пользователь зашел в чат",
		Time: 	time.Now().Format("15:04"),
	}	
	broadcast <- newClientMessage // Отправка сообщения в общий канал
	logger.Info().Msg("clients in here: "+string(len(clients)))
	go client.WritePump() 
}

func UnregisterClient(client *Client) { 
	clientsMux.Lock()
	defer clientsMux.Unlock()

	close(client.stopPing)

	delete(clients, client)
	logger.Info().Msg("Клиент отключен. Осталось клиентов: "+string(len(clients)))

	leaveMsg := models.Message{ 
		Username: "System",
		Content:  "Пользователь вышел из чата",
		Time:     time.Now().Format("15:04"),
	}
	broadcast <- leaveMsg 
	close(client.send)
}
// Отправка сообщений клиенту
func (c *Client) WritePump() { 
	for {
		msg, ok := <-c.send
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})  
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			err := c.conn.WriteJSON(msg)
			if err != nil {
				logger.Err(err).Msg("Error occured")
				return
			}
	}
}

func HandleMessages() {  
	for {
		msg := <- broadcast
		clientsMux.Lock()
		for client := range clients {
			select {
				case client.send <- msg:  
				default:
					logger.Info().Msg("Канал клиента переполнен, сообщение пропущено")
			}
		}
		clientsMux.Unlock()
	}
}