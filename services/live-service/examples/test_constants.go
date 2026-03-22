//go:build example

package main

import (
	"fmt"

	"github.com/flydf2/edu-plat/services/live-service/internal/model"
)

func main() {
	fmt.Println("Testing constants:")
	fmt.Println("LiveRoomStatusIdle:", model.LiveRoomStatusIdle)
	fmt.Println("LiveRoomStatusLive:", model.LiveRoomStatusLive)
	fmt.Println("LiveRoomStatusPaused:", model.LiveRoomStatusPaused)
	fmt.Println("LiveRoomStatusEnded:", model.LiveRoomStatusEnded)
}
