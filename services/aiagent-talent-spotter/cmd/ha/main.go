// Path: cmd/ha
// FileName: main.go
// Created by bestTeam
// Author: GJing
// Date: 2023/3/28$ 21:03$

package main

import (
	"encoding/json"
	"fmt"

	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/pkg/config"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/version"
)

// @title HertzAdmin
// @version 1.0
// @description This is a demo using Hertz.
// @contact.name gjing1st@gmail.com
// @contact.url http://zdhr.top
// @contact.email gjing1st@gmail.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:9680
// @BasePath /ha/v1
//
//go:generate go env -w GO111MODULE=on
//go:generate go env -w GOPROXY=https://goproxy.cn,direct
//go:generate go mod tidy
func main() {
	v := version.Get()
	y, _ := json.MarshalIndent(&v, "", "  ")
	fmt.Println("ha-version: ", string(y))

	//加载配置文件
	config.Init()
	// 跳过数据库初始化，直接启动 HTTP 服务
	// store.DB = store.GetDB()
	// if store.DB != nil {
	// 	db, _ := store.DB.DB()
	// 	// 程序结束前关闭数据库链接
	// 	defer db.Close()
	// }
	//开启http服务
	apiserver.HttpStart()

}
