package config

import (
	"testing"
	"time"
	gormLogger "gorm.io/gorm/logger"
)

func TestNewMySQLQueryLogger(t *testing.T) {
	logger := NewMySQLQueryLogger()
	
	if logger == nil {
		t.Fatal("Expected logger to be created")
	}
	
	if logger.SlowThreshold != time.Second {
		t.Errorf("Expected SlowThreshold to be 1 second, got %v", logger.SlowThreshold)
	}
	
	if logger.LogLevel != gormLogger.Info {
		t.Errorf("Expected LogLevel to be Info, got %v", logger.LogLevel)
	}
	
	if !logger.EnableSQL {
		t.Error("Expected EnableSQL to be true")
	}
	
	if !logger.EnableParams {
		t.Error("Expected EnableParams to be true")
	}
}

func TestMySQLQueryLogger_LogMode(t *testing.T) {
	logger := NewMySQLQueryLogger()
	
	newLogger := logger.LogMode(gormLogger.Warn)
	if newLogger == nil {
		t.Fatal("Expected new logger to be returned")
	}
	
	// 检查是否返回了新的实例
	if newLogger == logger {
		t.Error("Expected new logger instance, got same instance")
	}
}

func TestMySQLQueryLogger_Info(t *testing.T) {
	logger := NewMySQLQueryLogger()
	logger.LogLevel = gormLogger.Info
	
	// 测试Info级别日志记录
	logger.Info(nil, "Test info message")
	// 由于我们使用的是zerolog，这里主要是测试函数调用不会panic
}

func TestMySQLQueryLogger_Warn(t *testing.T) {
	logger := NewMySQLQueryLogger()
	logger.LogLevel = gormLogger.Warn
	
	// 测试Warn级别日志记录
	logger.Warn(nil, "Test warn message")
	// 由于我们使用的是zerolog，这里主要是测试函数调用不会panic
}

func TestMySQLQueryLogger_Error(t *testing.T) {
	logger := NewMySQLQueryLogger()
	logger.LogLevel = gormLogger.Error
	
	// 测试Error级别日志记录
	logger.Error(nil, "Test error message")
	// 由于我们使用的是zerolog，这里主要是测试函数调用不会panic
}

func TestMySQLQueryLogger_Trace(t *testing.T) {
	logger := NewMySQLQueryLogger()
	logger.LogLevel = gormLogger.Info
	
	// 测试Trace级别日志记录
	begin := time.Now()
	fc := func() (string, int64) {
		return "SELECT * FROM test", 10
	}
	
	logger.Trace(nil, begin, fc, nil)
	// 由于我们使用的是zerolog，这里主要是测试函数调用不会panic
}

func TestMySQLQueryLogger_SilentMode(t *testing.T) {
	logger := NewMySQLQueryLogger()
	logger.LogLevel = gormLogger.Silent
	
	// 在静默模式下，Trace应该不记录任何日志
	begin := time.Now()
	fc := func() (string, int64) {
		return "SELECT * FROM test", 10
	}
	
	logger.Trace(nil, begin, fc, nil)
	// 由于我们使用的是zerolog，这里主要是测试函数调用不会panic
}
