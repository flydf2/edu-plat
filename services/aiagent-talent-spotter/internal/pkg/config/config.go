package config

import (
	"os"
	"github.com/jinzhu/configor"
)

// Config 存储全局参数，供其他模块使用
var Config = struct {
	Base        Base
	Log         Log
	Database    Database
	Slave       Slave
	VersionInfo VersionInfo
	CrontabTime int `default:"60"`

	//网卡相关配置
	Adapter struct {
		AdminPath  string `default:"/etc/sysconfig/network-scripts/ifcfg-eno1"`
		CipherPath string `default:"/etc/sysconfig/network-scripts/ifcfg-eno1"`
	}
	//升级包存放的目录
	UploadPath string `default:"/opt/tnaengine/update/"`
	AssistAddr string `default:"http://172.17.0.1:18998"`
	// Ollama配置
	Ollama      Ollama
}{}

type Base struct {
	DBType          string `default:"mysql"`
	CacheType       string `default:"gcache"`
	Port            string `default:"9680"`
	EnableIntegrity bool   `default:"true"`
	PwdMaxErrNum    int    `default:"5"`
}
type Log struct {
	Output string `default:"std"`  //日志输出，标准输出或文件
	Level  string `default:"info"` //日志等级
	Caller bool   `default:"true"` //是否打印调用者信息
	Dir    string `default:"."`    //存放目录
}

type Database struct {
	Host     string `default:"localhost"`
	UserName string `default:"root"`
	Password string `default:"root"`
	DBName   string `default:"ha"`
	Port     string `default:"3306"`
	MinConns int    `default:"90"`  //连接池最大空闲连接数量 不要太小
	MaxConns int    `default:"120"` //连接池最大连接数量 两者相差不要太大
	SSLMode  string `default:"disable"`
}

type Slave struct {
	Host     string `default:"sample-follower.third"`
	UserName string `default:"super_user"`
	Password string `default:"CSMP@1qaz2wsx"`
	DBName   string `default:"alert"`
	Port     string `default:"3306"`
	MinConns int    `default:"90"`  //连接池最小连接数量 不要太小
	MaxConns int    `default:"120"` //连接池最大连接数量 两者相差不要太大
}
type VersionInfo struct {
	Manufacturer string `default:"xxxx"`
	Serial       string `default:"35D485H3B7Z89N"`
	DeviceModel  string `default:"serial1212345678"`
	Version      string `default:"1.0.0"`
	//Algorithm    string `default:"SM2、SM3、SM4"`
}

// Ollama 配置
type Ollama struct {
	Servers        []string `default:"[http://127.0.0.1:11434]"`
	Models         []string `default:"[qwen3.5:2b,llama3.2:latest]"`
	SpecialModels  []string `default:"[minimax-m2.5:cloud]"`
}

// InitConfig 读取用户的配置文件
func InitConfig() {
	err := configor.Load(&Config, "./configs/config.yml")
	if err != nil {
		// 配置文件加载失败，使用默认值
		Config.Base.DBType = "mysql"
		Config.Base.CacheType = "gcache"
		Config.Base.Port = "9680"
		Config.Database.Host = "localhost"
		Config.Database.UserName = "root"
		Config.Database.Password = "root"
		Config.Database.DBName = "ha"
		Config.Database.Port = "3306"
	}
	
	// 优先使用环境变量中的配置
	if host := getEnv("DB_HOST", ""); host != "" {
		Config.Database.Host = host
	}
	if user := getEnv("DB_USER", ""); user != "" {
		Config.Database.UserName = user
	}
	if password := getEnv("DB_PASSWORD", ""); password != "" {
		Config.Database.Password = password
	}
	if dbname := getEnv("DB_NAME", ""); dbname != "" {
		Config.Database.DBName = dbname
	}
	if port := getEnv("DB_PORT", ""); port != "" {
		Config.Database.Port = port
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
