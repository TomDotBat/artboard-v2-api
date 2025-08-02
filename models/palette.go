package models

import (
	"fmt"
	"image/color"
)

type PaletteColor struct {
	Id        *uint64 `gorm:"<-:create;primaryKey;autoIncrement:true"`
	PaletteId *uint64 `gorm:"<-:create"`
	Hex       string  `gorm:"<-:create;type:varchar(6)"`
}

type Palette struct {
	Id        *uint64        `gorm:"<-:create;primaryKey;autoIncrement:true"`
	Name      string         `gorm:"<-:create;type:varchar(32);index:,unique"`
	Colors    []PaletteColor `gorm:"<-:create;foreignKey:PaletteId;constraint:OnDelete:CASCADE"`
	CreatedAt uint64         `gorm:"<-:create;autoCreateTime"`
}

func NewPalette(id *uint64, name string, colors []string) *Palette {
	paletteColors := make([]PaletteColor, len(colors))
	for i, col := range colors {
		paletteColors[i] = PaletteColor{
			Hex: col,
		}
	}

	return &Palette{
		Id:     id,
		Name:   name,
		Colors: paletteColors,
	}
}

func (palette *Palette) HexColors() []string {
	hexColors := make([]string, len(palette.Colors))
	for i, col := range palette.Colors {
		hexColors[i] = col.Hex
	}
	return hexColors
}

func hexToColor(hex string) color.RGBA {
	col := color.RGBA{A: 255}
	_, _ = fmt.Sscanf(hex, "%02x%02x%02x", &col.R, &col.G, &col.B)
	return col
}

func (palette *Palette) ToPalette() color.Palette {
	colorPalette := make(color.Palette, len(palette.Colors)+1)
	colorPalette[0] = color.RGBA{A: 0}

	for i, col := range palette.Colors {
		colorPalette[i+1] = hexToColor(col.Hex)
	}

	return colorPalette
}

func (palette *Palette) ToString() string {
	var paletteId uint64 = 0
	if palette.Id != nil {
		paletteId = *palette.Id
	}
	return fmt.Sprintf("Palette[%d](Name: %s, Colors: %v)",
		paletteId, palette.Name, palette.HexColors())
}

type PalettePayload struct {
	Id        uint64   `json:"id"`
	Name      string   `json:"name"`
	Colors    []string `json:"colors"`
	CreatedAt uint64   `json:"created_at"`
}

func (palette *Palette) ToPayload() interface{} {
	return &PalettePayload{
		Id:        *palette.Id,
		Name:      palette.Name,
		Colors:    palette.HexColors(),
		CreatedAt: palette.CreatedAt,
	}
}
