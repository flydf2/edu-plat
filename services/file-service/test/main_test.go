package test

import (
	"testing"

	// 导入所有测试包以确保它们被执行
	_ "github.com/flydf2/edu-plat/services/file-service/test/handler"
	_ "github.com/flydf2/edu-plat/services/file-service/test/service"
)

// TestMain 是测试的入口点
func TestMain(m *testing.M) {
	// 可以在这里添加测试前的初始化代码

	// 运行所有测试
	m.Run()

	// 可以在这里添加测试后的清理代码
}
