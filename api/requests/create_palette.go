package requests

type CreatePalettePayload struct {
	Name   string   `json:"name" validate:"required,unique_field=palettes,min=3,max=64"`
	Colors []string `json:"colors" validate:"required,min=1,unique,dive,hexadecimal,min=6,max=6"`
}
