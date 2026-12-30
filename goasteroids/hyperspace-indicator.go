package goasteroids

import (
	"cosmo_epic/assets"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

type HyperspaceIndicator struct {
	position Vector
	rotation float64
	sprite   *ebiten.Image
}

func NewHyperspaceIndicator(pos Vector) *HyperspaceIndicator {
	return &HyperspaceIndicator{
		position: pos,
		sprite:   assets.HyperspaceIndicator,
	}
}

func (h *HyperspaceIndicator) Update() {}

func (h *HyperspaceIndicator) Draw(screen *ebiten.Image) {
	bounds := h.sprite.Bounds()
	halfW := float64(bounds.Dx()) / 2
	halfH := float64(bounds.Dy()) / 2

	op := &colorm.DrawImageOptions{}
	op.GeoM.Translate(halfW, halfH)
	cm := colorm.ColorM{}
	cm.Scale(1.0, 1.0, 1.0, 0.2)
	op.GeoM.Translate(h.position.X, h.position.Y)
	colorm.DrawImage(screen, h.sprite, cm, op)
}
