package socket

import (
	"artboard-v2/api/responses"
	"artboard-v2/log"
	"artboard-v2/models"
	"artboard-v2/socket/events"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

var (
	logger         *log.Logger
	clients        = make(map[*websocket.Conn]bool)
	registerChan   = make(chan *websocket.Conn)
	unregisterChan = make(chan *websocket.Conn)
	broadcastChan  = make(chan []byte)
)

func RegisterSocket(app *fiber.App, parentLogger *log.Logger) {
	logger = parentLogger.CreateChild("Socket")

	app.Get("/ws", websocket.New(func(ctx *websocket.Conn) {
		logger.Info("New connection from: %s", ctx.RemoteAddr().String())
		registerChan <- ctx

		defer func() {
			logger.Info("Closing connection to: %s", ctx.RemoteAddr().String())
			unregisterChan <- ctx
		}()

		for {
			_, _, err := ctx.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					logger.Warn("Connection to %s unexpectedly closed: %s", ctx.RemoteAddr().String(), err.Error())
				}
				break
			}
		}
	}))

	go handleEvents()
}

func handleEvents() {
	for {
		select {
		case ctx := <-registerChan:
			clients[ctx] = true
		case ctx := <-unregisterChan:
			if _, ok := clients[ctx]; ok {
				delete(clients, ctx)
			}
		case msg := <-broadcastChan:
			for ctx := range clients {
				if err := ctx.WriteMessage(websocket.TextMessage, msg); err != nil {
					logger.Error("Failed to send message to %s: %s", ctx.RemoteAddr().String(), err.Error())
				}
			}
		}
	}
}

func broadcast(event interface{}) {
	if data, err := json.Marshal(event); err != nil {
		logger.Error("Failed to serialise event into JSON: %s", err.Error())
	} else {
		broadcastChan <- data
	}
}

func UpdateBoard(board *models.Board, palette *models.Palette) {
	broadcast(events.BoardUpdateEvent{
		Event: "board_update",
		Board: &responses.ActiveBoardPayload{
			Id:          *board.Id,
			Width:       board.Width,
			Height:      board.Height,
			ChunkWidth:  board.ChunkWidth,
			ChunkHeight: board.ChunkHeight,
			Palette:     palette.ToPayload().(*models.PalettePayload),
			CreatedAt:   board.CreatedAt,
		},
	})
}

func UpdateChunk(x uint16, y uint16) {
	broadcast(events.ChunkUpdateEvent{
		Event: "chunk_update",
		X:     x,
		Y:     y,
	})
}
