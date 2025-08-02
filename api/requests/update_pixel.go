package requests

type UpdatePixelPayload struct {
	ColorId uint8 `json:"color_id" validate:"min=0"`
}
