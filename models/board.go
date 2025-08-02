package models

import (
	"fmt"
)

type Board struct {
	Id          *uint64  `gorm:"<-:create;primaryKey;autoIncrement:true"`
	Width       uint16   `gorm:"<-:create"`
	Height      uint16   `gorm:"<-:create"`
	ChunkWidth  uint16   `gorm:"<-:create"`
	ChunkHeight uint16   `gorm:"<-:create"`
	PaletteId   *uint64  `gorm:"<-:create"`
	Palette     *Palette `gorm:"<-:create;foreignKey:PaletteId"`
	CreatedAt   uint64   `gorm:"<-:create;autoCreateTime"`
}

func chunkAxisSize(boardSize uint16) uint16 {
	var chunkSize uint16
	if boardSize >= 512 {
		chunkSize = boardSize / 16
	} else {
		chunkSize = 16
	}

	if chunkSize > boardSize {
		chunkSize = boardSize
	}

	return chunkSize
}

func NewBoard(id *uint64, width uint16, height uint16, paletteId uint64) *Board {
	return &Board{
		Id:          id,
		Width:       width,
		Height:      height,
		ChunkWidth:  chunkAxisSize(width),
		ChunkHeight: chunkAxisSize(height),
		PaletteId:   &paletteId,
	}
}

func (board *Board) ToString() string {
	var boardId uint64 = 0
	if board.Id != nil {
		boardId = *board.Id
	}
	var paletteId uint64 = 0
	if board.PaletteId != nil {
		paletteId = *board.PaletteId
	}
	return fmt.Sprintf("Board[%d](Size: %dx%d, ChunkSize: %dx%d, PaletteId: %d)",
		boardId, board.Width, board.Height, board.ChunkWidth, board.ChunkHeight, paletteId)
}

type BoardPayload struct {
	Id          uint64 `json:"id"`
	Width       uint16 `json:"width"`
	Height      uint16 `json:"height"`
	ChunkWidth  uint16 `json:"chunk_width"`
	ChunkHeight uint16 `json:"chunk_height"`
	PaletteId   uint64 `json:"palette_id"`
	CreatedAt   uint64 `json:"created_at"`
}

func (board *Board) ToPayload() interface{} {
	return &BoardPayload{
		Id:          *board.Id,
		Width:       board.Width,
		Height:      board.Height,
		ChunkWidth:  board.ChunkWidth,
		ChunkHeight: board.ChunkHeight,
		PaletteId:   *board.PaletteId,
		CreatedAt:   board.CreatedAt,
	}
}
