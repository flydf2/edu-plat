package main

import (
	"log"

	"github.com/nareix/joy4/format/rtmp"
)

func main() {
	// 推流到SRS服务器示例
	conn, err := rtmp.Dial("rtmp://localhost:1935/live/test_monibuca")
	if err != nil {
		log.Fatal("连接失败:", err)
	}
	defer conn.Close()

	conn.WriteHeader(rtmp.CommandConnect, rtmp.CommandConnect.Check())
	conn.WriteHeader(rtmp.CommandPublish, "test_monibuca")
	conn.WriteHeader(rtmp.CommandWindowAcknowledgementSize, 0, 10000000)
	conn.WriteHeader(rtmp.CommandSetChunkSize, 128)
	conn.WriteHeader(rtmp.CommandAudio, 1, 1)
	conn.WriteHeader(rtmp.CommandVideo, 1, 1)
	conn.WriteHeader(rtmp.CommandMetadata, 1, 1)
	log.Println("推流成功")
}
