package image

import (
	"artboard-v2/config"
	"artboard-v2/log"
	"artboard-v2/models"
	"bytes"
	"image"
	"image/png"
	"os"
	"path"
	"strconv"
)

var logger *log.Logger
var directoryPath *string

func InitialiseHandler(parentLogger *log.Logger) error {
	logger = parentLogger.CreateChild("Image Handler")
	directoryPath = config.GetString("IMAGE_DIRECTORY", "./images")

	logger.Debug("Creating image directory...")
	if err := os.MkdirAll(*directoryPath, os.ModePerm); err != nil {
		logger.Fatal("Cannot create directory: %s", err)
		return err
	}

	go initialiseChunkTimer()
	return nil
}

func GetBoardPath(board *models.Board) string {
	return path.Join(*directoryPath, strconv.Itoa(int(*board.Id)))
}

func saveImage(image *image.Paletted, filePath string) ([]byte, error) {
	file, err := os.Create(filePath)
	if err == nil {
		buffer := new(bytes.Buffer)
		fileBytes := buffer.Bytes()

		err := png.Encode(buffer, image)
		if err != nil {
			return nil, err
		}

		_, err = file.Write(buffer.Bytes())
		if err != nil {
			return nil, err
		}

		err = file.Close()
		if err != nil {
			return nil, err
		}

		return fileBytes, nil
	}
	return nil, nil
}

func CreateBoard(board *models.Board, palette *models.Palette) error {
	boardPath := GetBoardPath(board)

	logger.Debug("Creating board directory: %s", boardPath)
	if err := os.Mkdir(boardPath, os.ModePerm); err != nil {
		logger.Error("Cannot create directory: %s", err)
		return err
	}

	chunkCountX := board.Width / board.ChunkWidth
	chunkCountY := board.Height / board.ChunkHeight

	var chunkX uint16
	var chunkY uint16
	logger.Debug("Creating chunk images...")

	for chunkX = 0; chunkX < chunkCountX; chunkX++ {
		for chunkY = 0; chunkY < chunkCountY; chunkY++ {
			chunkImage := image.NewPaletted(image.Rect(0, 0, int(board.ChunkWidth), int(board.ChunkHeight)), palette.ToPalette())
			if _, err := saveImage(chunkImage, getBoardChunkPath(board, chunkX, chunkY)); err != nil {
				return err
			}
		}
	}

	logger.Debug("Board images created successfully.")
	return nil
}

func loadImage(filePath string) (*image.Paletted, []byte, error) {
	file, err := os.OpenFile(filePath, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return nil, nil, err
	}

	stats, err := file.Stat()
	if err != nil {
		return nil, nil, err
	}

	fileBytes := make([]byte, stats.Size())

	_, err = file.Read(fileBytes)
	if err != nil {
		return nil, nil, err
	}

	buffer := new(bytes.Buffer)
	buffer.Write(fileBytes)

	pngImage, err := png.Decode(buffer)
	if err != nil {
		return nil, nil, err
	}

	err = file.Close()
	if err != nil {
		return nil, nil, err
	}

	return pngImage.(*image.Paletted), fileBytes, nil
}
