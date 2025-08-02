package requests

type CreateBoardPayload struct {
	Width     uint16 `json:"width" validate:"required,min=16,power_of_2=2"`
	Height    uint16 `json:"height" validate:"required,min=16,power_of_2=2"`
	PaletteId uint64 `json:"palette_id" validate:"required"`
}
