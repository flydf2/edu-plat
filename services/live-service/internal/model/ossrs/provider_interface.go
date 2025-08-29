// Package ossrs 提供了与OSSRS流媒体服务器交互的接口和实现
// 该包定义了推流提供者的标准接口，支持多种推流方式和协议
package ossrs

// ProviderInterface 定义了推流到OSSRS服务的标准接口
// 该接口抽象了不同推流提供者的共同行为，包括：
// - 基础信息获取（名称、流密钥、状态等）
// - 生命周期管理（初始化、启动、停止、重启）
// - 数据推流操作（推送原始数据、推送帧数据）
// - 连接状态管理（连接检查、重连机制）
// - 资源清理（关闭连接、释放资源）
//
// 实现该接口的提供者可以支持不同的推流协议，如RTMP、HLS、WebRTC等
type ProviderInterface interface {
	// ==================== 基础信息获取 ====================

	// GetProviderName 返回推流提供者的唯一标识名称
	// 返回值：提供者名称，用于日志记录和调试
	GetProviderName() string

	// GetStreamKey 返回当前推流的流密钥
	// 返回值：流密钥字符串，用于标识特定的推流会话
	GetStreamKey() string

	// GetStatus 返回当前推流的状态信息
	// 返回值：StreamingStatus 枚举值，表示推流的当前状态
	GetStatus() StreamingStatus

	// GetStats 返回推流的详细统计信息
	// 返回值：包含各种统计数据的键值对映射，如比特率、帧率、丢包率等
	GetStats() map[string]interface{}

	// ==================== 生命周期管理 ====================

	// Initialize 初始化推流提供者，配置必要的参数
	// 参数：
	//   - config: 配置参数映射，包含推流所需的配置信息
	// 返回值：初始化成功返回nil，失败返回错误信息
	Initialize(config map[string]interface{}) error

	// Start 开始推流操作
	// 该方法会建立与OSSRS服务器的连接并开始推送流数据
	// 返回值：启动成功返回nil，失败返回错误信息
	Start() error

	// Stop 停止推流操作
	// 该方法会优雅地停止推流，关闭连接并清理相关资源
	// 返回值：停止成功返回nil，失败返回错误信息
	Stop() error

	// Restart 重启推流操作
	// 该方法会先停止当前推流，然后重新开始推流
	// 返回值：重启成功返回nil，失败返回错误信息
	Restart() error

	// ==================== 数据推流操作 ====================

	// PushData 推送原始字节数据到OSSRS服务器
	// 参数：
	//   - data: 要推送的原始字节数据
	// 返回值：推送成功返回nil，失败返回错误信息
	PushData(data []byte) error

	// PushFrame 推送结构化的帧数据到OSSRS服务器
	// 参数：
	//   - frame: 包含帧信息和数据的StreamFrame结构体
	// 返回值：推送成功返回nil，失败返回错误信息
	PushFrame(frame *StreamFrame) error

	// ==================== 连接状态管理 ====================

	// IsConnected 检查推流提供者是否已连接到OSSRS服务器
	// 返回值：已连接返回true，未连接返回false
	IsConnected() bool

	// Reconnect 尝试重新连接到OSSRS服务器
	// 该方法用于处理网络中断或连接丢失的情况
	// 返回值：重连成功返回nil，失败返回错误信息
	Reconnect() error

	// ==================== 资源清理 ====================

	// Close 关闭推流提供者并清理所有相关资源
	// 该方法会关闭网络连接、释放内存资源、清理临时文件等
	// 注意：调用此方法后，提供者实例将无法再次使用
	// 返回值：清理成功返回nil，失败返回错误信息
	Close() error
}
