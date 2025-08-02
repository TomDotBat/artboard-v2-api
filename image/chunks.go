package image

import (
	"artboard-v2/models"
	"artboard-v2/socket"
	"image"
	"image/draw"
	"os"
	"path"
	"strconv"
	"sync"
	"time"
)

const delay = 2 * time.Second

var timers = make(map[uint16]*Chunk)
var timersMutex = sync.RWMutex{}

var finalisingUpdates = false

type Chunk struct {
	X          uint16
	Y          uint16
	Image      *image.Paletted
	Data       []byte
	Path       string
	UpdateTime time.Time
	sync.Mutex
}

func updateChunk(chunkId uint16, chunk *Chunk) {
	chunk.Lock()
	if bytes, err := saveImage(chunk.Image, chunk.Path); err == nil {
		logger.Debug("Chunk %d updated successfully.", chunkId)
		chunk.Data = bytes
	} else {
		logger.Error("Failed to save chunk %d, changes will be lost:\n%s", chunkId, err)
	}
	chunk.Unlock()

	timersMutex.Lock()
	delete(timers, chunkId)
	timersMutex.Unlock()

	socket.UpdateChunk(chunk.X, chunk.Y)
}

func FinaliseChunkUpdates() {
	logger.Debug("Requesting finalisation of chunk updates...")
	finalisingUpdates = true
}

func initialiseChunkTimer() {
	for {
		now := time.Now()

		timersMutex.RLock()
		for chunkId, chunk := range timers {
			timersMutex.RUnlock()
			if chunk.UpdateTime.Before(now) {
				logger.Debug("Chunk %d update timer expired, saving changes...", chunkId)
				updateChunk(chunkId, chunk)
			}
			timersMutex.RLock()
		}
		timersMutex.RUnlock()

		if finalisingUpdates {
			logger.Info("Finalising chunk updates...")

			timersMutex.RLock()
			for chunkId, chunk := range timers {
				timersMutex.RUnlock()
				updateChunk(chunkId, chunk)
				timersMutex.RLock()
			}
			timersMutex.RUnlock()

			finalisingUpdates = false
		}
	}
}

func getChunkId(board *models.Board, x uint16, y uint16) uint16 {
	chunkCountX := board.Width / board.ChunkWidth
	return y*chunkCountX + x
}

func getBoardChunkPath(board *models.Board, chunkX uint16, chunkY uint16) string {
	return path.Join(GetBoardPath(board), strconv.Itoa(int(chunkX))+"_"+strconv.Itoa(int(chunkY))+".png")
}

func GetBoardChunkData(board *models.Board, chunkX uint16, chunkY uint16) ([]byte, error) {
	chunk, exists := timers[getChunkId(board, chunkX, chunkY)]
	if exists && chunk.Data != nil {
		return chunk.Data, nil
	}

	_, buffer, err := loadImage(getBoardChunkPath(board, chunkX, chunkY))
	return buffer, err
}

func getPixelChunk(board *models.Board, x uint16, y uint16) (uint16, uint16) {
	return x / board.ChunkWidth, y / board.ChunkHeight
}

func UpdatePixel(board *models.Board, x uint16, y uint16, color uint8) (bool, error) {
	if finalisingUpdates {
		logger.Debug("Ignoring pixel update, chunk updates are being finalised.")
		return true, nil
	}

	logger.Info("Updating pixel of %s at %dx%d to color %d.", board.ToString(), x, y, color)

	chunkX, chunkY := getPixelChunk(board, x, y)
	chunkId := getChunkId(board, chunkX, chunkY)

	timersMutex.RLock()
	chunk, exists := timers[chunkId]
	timersMutex.RUnlock()

	if !exists {
		chunkPath := getBoardChunkPath(board, chunkX, chunkY)

		chunkImage, bytes, err := loadImage(chunkPath)
		if err != nil {
			return false, err
		}
		logger.Debug("Opened chunk image: %s", chunkPath)

		chunk = &Chunk{
			X:          chunkX,
			Y:          chunkY,
			UpdateTime: time.Now().Add(delay),
			Image:      chunkImage,
			Data:       bytes,
			Path:       chunkPath,
		}

		timersMutex.Lock()
		timers[chunkId] = chunk
		timersMutex.Unlock()

		logger.Debug("Chunk %d update timer started.", chunkId)
	}

	chunk.Lock()
	chunk.Image.SetColorIndex(
		int(x-chunkX*board.ChunkWidth),
		int(y-chunkY*board.ChunkHeight),
		color,
	)
	chunk.Unlock()

	logger.Debug("Pixel updated successfully.")
	return false, nil
}

func ArchiveBoard(board *models.Board, palette *models.Palette) error {
	logger.Info("Archiving %s.", board.ToString())
	fullImage := image.NewPaletted(image.Rect(0, 0, int(board.Width), int(board.Height)), palette.ToPalette())

	chunkCountX := board.Width / board.ChunkWidth
	chunkCountY := board.Height / board.ChunkHeight

	var chunkX uint16
	var chunkY uint16

	for chunkX = 0; chunkX < chunkCountX; chunkX++ {
		for chunkY = 0; chunkY < chunkCountY; chunkY++ {
			chunkImage, _, err := loadImage(getBoardChunkPath(board, chunkX, chunkY))
			if err != nil {
				break
			}

			draw.Draw(fullImage, image.Rect(
				int(chunkX*board.ChunkWidth), int(chunkY*board.ChunkHeight),
				int((chunkX+1)*board.ChunkWidth), int((chunkY+1)*board.ChunkHeight)),
				chunkImage, image.Point{}, draw.Src)
		}
	}

	if _, err := saveImage(fullImage, path.Join(GetBoardPath(board), "full.png")); err != nil {
		return err
	}

	logger.Info("Board archived successfully, removing chunk images...")

	for chunkX = 0; chunkX < chunkCountX; chunkX++ {
		for chunkY = 0; chunkY < chunkCountY; chunkY++ {
			if err := os.Remove(getBoardChunkPath(board, chunkX, chunkY)); err != nil {
				return err
			}
		}
	}

	logger.Info("Chunk images removed.")
	return nil
}
