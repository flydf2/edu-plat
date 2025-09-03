package ossrs

import (
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

// StreamManager streaming manager
// manages multiple streaming providers and provides unified streaming interface
type StreamManager interface {
	// provider management
	AddProvider(provider ProviderInterface) error
	RemoveProvider(streamKey string) error
	GetProvider(streamKey string) (ProviderInterface, bool)
	GetAllProviders() map[string]ProviderInterface

	// streaming operations
	StartStream(streamKey string) error
	StopStream(streamKey string) error
	PushData(streamKey string, data []byte) error

	// status queries
	GetStreamStatus(streamKey string) (StreamingStatus, bool)
	GetAllStreamStatus() map[string]StreamingStatus

	// statistics
	GetStats() map[string]interface{}

	// resource cleanup
	Close() error
}

// StreamManagerImpl concrete implementation of StreamManager interface
type StreamManagerImpl struct {
	providers map[string]ProviderInterface // streamKey -> provider
	mutex     sync.RWMutex
	logger    *zap.Logger

	// statistics
	stats map[string]interface{}
}

// NewStreamManager creates a new streaming manager
func NewStreamManager(logger *zap.Logger) StreamManager {
	return &StreamManagerImpl{
		providers: make(map[string]ProviderInterface),
		logger:    logger,
		stats:     make(map[string]interface{}),
	}
}

// AddProvider adds a streaming provider
func (m *StreamManagerImpl) AddProvider(provider ProviderInterface) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	streamKey := provider.GetStreamKey()
	if _, exists := m.providers[streamKey]; exists {
		return fmt.Errorf("streaming provider already exists: %s", streamKey)
	}

	m.providers[streamKey] = provider
	m.logger.Info("added streaming provider",
		zap.String("streamKey", streamKey),
		zap.String("providerName", provider.GetProviderName()))

	return nil
}

// RemoveProvider removes a streaming provider
func (m *StreamManagerImpl) RemoveProvider(streamKey string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	provider, exists := m.providers[streamKey]
	if !exists {
		return fmt.Errorf("streaming provider not found: %s", streamKey)
	}

	// stop streaming
	if err := provider.Stop(); err != nil {
		m.logger.Error("failed to stop streaming provider",
			zap.Error(err),
			zap.String("streamKey", streamKey))
	}

	// cleanup resources
	if err := provider.Close(); err != nil {
		m.logger.Error("failed to close streaming provider",
			zap.Error(err),
			zap.String("streamKey", streamKey))
	}

	delete(m.providers, streamKey)
	m.logger.Info("removed streaming provider", zap.String("streamKey", streamKey))

	return nil
}

// GetProvider gets a streaming provider
func (m *StreamManagerImpl) GetProvider(streamKey string) (ProviderInterface, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	provider, exists := m.providers[streamKey]
	return provider, exists
}

// GetAllProviders gets all streaming providers
func (m *StreamManagerImpl) GetAllProviders() map[string]ProviderInterface {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	providers := make(map[string]ProviderInterface)
	for k, v := range m.providers {
		providers[k] = v
	}

	return providers
}

// StartStream starts streaming
func (m *StreamManagerImpl) StartStream(streamKey string) error {
	provider, exists := m.GetProvider(streamKey)
	if !exists {
		return fmt.Errorf("streaming provider not found: %s", streamKey)
	}

	if err := provider.Start(); err != nil {
		return fmt.Errorf("failed to start streaming: %v", err)
	}

	m.logger.Info("streaming started",
		zap.String("streamKey", streamKey),
		zap.String("providerName", provider.GetProviderName()))

	return nil
}

// StopStream stops streaming
func (m *StreamManagerImpl) StopStream(streamKey string) error {
	provider, exists := m.GetProvider(streamKey)
	if !exists {
		return fmt.Errorf("streaming provider not found: %s", streamKey)
	}

	if err := provider.Stop(); err != nil {
		return fmt.Errorf("failed to stop streaming: %v", err)
	}

	m.logger.Info("streaming stopped",
		zap.String("streamKey", streamKey),
		zap.String("providerName", provider.GetProviderName()))

	return nil
}

// PushData pushes data
func (m *StreamManagerImpl) PushData(streamKey string, data []byte) error {
	provider, exists := m.GetProvider(streamKey)
	if !exists {
		return fmt.Errorf("streaming provider not found: %s", streamKey)
	}

	if err := provider.PushData(data); err != nil {
		return fmt.Errorf("failed to push data: %v", err)
	}

	return nil
}

// GetStreamStatus gets streaming status
func (m *StreamManagerImpl) GetStreamStatus(streamKey string) (StreamingStatus, bool) {
	provider, exists := m.GetProvider(streamKey)
	if !exists {
		return StreamingStatus{}, false
	}

	return provider.GetStatus(), true
}

// GetAllStreamStatus gets all streaming statuses
func (m *StreamManagerImpl) GetAllStreamStatus() map[string]StreamingStatus {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	statuses := make(map[string]StreamingStatus)
	for streamKey, provider := range m.providers {
		statuses[streamKey] = provider.GetStatus()
	}

	return statuses
}

// GetStats gets statistics
func (m *StreamManagerImpl) GetStats() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := make(map[string]interface{})

	// basic statistics
	stats["total_providers"] = len(m.providers)
	stats["timestamp"] = time.Now().Unix()

	// provider statistics
	providerStats := make(map[string]interface{})
	for streamKey, provider := range m.providers {
		providerStats[streamKey] = map[string]interface{}{
			"provider_name": provider.GetProviderName(),
			"status":        provider.GetStatus(),
			"stats":         provider.GetStats(),
		}
	}
	stats["providers"] = providerStats

	// status statistics
	runningCount := 0
	stoppedCount := 0
	errorCount := 0

	for _, provider := range m.providers {
		status := provider.GetStatus()
		switch status.Status {
		case StatusRunning:
			runningCount++
		case StatusStopped:
			stoppedCount++
		case StatusError:
			errorCount++
		}
	}

	stats["status_summary"] = map[string]interface{}{
		"running": runningCount,
		"stopped": stoppedCount,
		"error":   errorCount,
	}

	return stats
}

// Close closes and cleans up resources
func (m *StreamManagerImpl) Close() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for streamKey, provider := range m.providers {
		m.logger.Info("closing streaming provider", zap.String("streamKey", streamKey))

		if err := provider.Stop(); err != nil {
			m.logger.Error("failed to stop streaming provider",
				zap.Error(err),
				zap.String("streamKey", streamKey))
		}

		if err := provider.Close(); err != nil {
			m.logger.Error("failed to close streaming provider",
				zap.Error(err),
				zap.String("streamKey", streamKey))
		}
	}

	m.providers = make(map[string]ProviderInterface)
	m.logger.Info("stream manager closed")

	return nil
}
