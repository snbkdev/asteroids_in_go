package main

import (
	"cosmo_epic/goasteroids"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowTitle("Go Asteroids")
	ebiten.SetWindowSize(goasteroids.ScreenWidth, goasteroids.ScreenHeight)

	// Hide cursor
	ebiten.SetCursorMode(ebiten.CursorModeHidden)

	// set to full screen
	ebiten.SetFullscreen(true)

	err := ebiten.RunGame(&goasteroids.Game{})
	if err != nil {
		panic(err)
	}
}
