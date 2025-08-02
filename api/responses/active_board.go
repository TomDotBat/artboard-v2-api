package responses

import "artboard-v2/models"

type ActiveBoardPayload struct {
	Id          uint64                 `json:"id"`
	Width       uint16                 `json:"width"`
	Height      uint16                 `json:"height"`
	ChunkWidth  uint16                 `json:"chunk_width"`
	ChunkHeight uint16                 `json:"chunk_height"`
	Palette     *models.PalettePayload `json:"palette"`
	CreatedAt   uint64                 `json:"created_at"`
}
