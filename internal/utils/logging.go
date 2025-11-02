package utils

import (
	"encoding/json"

	"log"
	"os"
	"sync"
	"time"
	
	"github.com/jackc/pgx/v4/pgxpool"
)

// PerformanceMetrics 性能指标结构体
type PerformanceMetrics struct {
	Timestamp     time.Time              `json:"timestamp"`
	Operation     string                 `json:"operation"`
	Duration      int64                  `json:"duration_ms"`
	Success       bool                   `json:"success"`
	Error         string                 `json:"error,omitempty"`
	CustomMetrics map[string]interface{} `json:"custom_metrics,omitempty"`
}

// PerformanceMonitor 性能监控器
type PerformanceMonitor struct {
	mu      sync.Mutex
	metrics []PerformanceMetrics
	logFile *os.File
	logger  *log.Logger
	enabled bool
}

var globalMonitor *PerformanceMonitor

func init() {
	globalMonitor = NewPerformanceMonitor("performance.log")
}

// NewPerformanceMonitor 创建性能监控器
func NewPerformanceMonitor(logPath string) *PerformanceMonitor {
	file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open performance log file: %v", err)
		return &PerformanceMonitor{
			enabled: false,
		}
	}

	return &PerformanceMonitor{
		logFile: file,
		logger:  log.New(file, "", log.LstdFlags),
		enabled: true,
	}
}

// Measure 测量操作执行时间
func (pm *PerformanceMonitor) Measure(operation string, fn func() error) error {
	if !pm.enabled {
		return fn()
	}

	start := time.Now()
	err := fn()
	duration := time.Since(start)

	metrics := PerformanceMetrics{
		Timestamp: start,
		Operation: operation,
		Duration:  duration.Milliseconds(),
		Success:   err == nil,
	}

	if err != nil {
		metrics.Error = err.Error()
	}

	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.metrics = append(pm.metrics, metrics)

	// 记录到文件
	if data, err := json.Marshal(metrics); err == nil {
		pm.logger.Println(string(data))
	}

	return err
}

// GetMetrics 获取所有性能指标
func (pm *PerformanceMonitor) GetMetrics() []PerformanceMetrics {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	return append([]PerformanceMetrics{}, pm.metrics...)
}

// GetMetricsByOperation 按操作类型获取指标
func (pm *PerformanceMonitor) GetMetricsByOperation(operation string) []PerformanceMetrics {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	var result []PerformanceMetrics
	for _, metric := range pm.metrics {
		if metric.Operation == operation {
			result = append(result, metric)
		}
	}

	return result
}

// GenerateReport 生成性能报告
func (pm *PerformanceMonitor) GenerateReport() map[string]interface{} {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	report := make(map[string]interface{})
	operationStats := make(map[string]map[string]interface{})

	for _, metric := range pm.metrics {
		if _, exists := operationStats[metric.Operation]; !exists {
			operationStats[metric.Operation] = make(map[string]interface{})
			operationStats[metric.Operation]["count"] = 0
			operationStats[metric.Operation]["total_duration"] = int64(0)
			operationStats[metric.Operation]["success_count"] = 0
			operationStats[metric.Operation]["durations"] = []int64{}
		}

		stats := operationStats[metric.Operation]
		stats["count"] = stats["count"].(int) + 1
		stats["total_duration"] = stats["total_duration"].(int64) + metric.Duration
		stats["durations"] = append(stats["durations"].([]int64), metric.Duration)

		if metric.Success {
			stats["success_count"] = stats["success_count"].(int) + 1
		}
	}

	// 计算统计信息
	for op, stats := range operationStats {
		count := stats["count"].(int)
		totalDuration := stats["total_duration"].(int64)
		successCount := stats["success_count"].(int)
		durations := stats["durations"].([]int64)

		operationStats[op]["avg_duration"] = float64(totalDuration) / float64(count)
		operationStats[op]["success_rate"] = float64(successCount) / float64(count) * 100

		// 计算P50, P90, P95
		if len(durations) > 0 {
			operationStats[op]["p50"] = calculatePercentile(durations, 50)
			operationStats[op]["p90"] = calculatePercentile(durations, 90)
			operationStats[op]["p95"] = calculatePercentile(durations, 95)
		}
	}

	report["total_operations"] = len(pm.metrics)
	report["operation_stats"] = operationStats
	report["generated_at"] = time.Now()

	return report
}

// LogConnectionPoolStats 记录数据库连接池状态
func LogConnectionPoolStats(pool *pgxpool.Pool) {
	stats := pool.Stat()
	
	log.Printf("=== 数据库连接池状态 ===")
	log.Printf("总连接数: %d", stats.TotalConns())
	log.Printf("空闲连接数: %d", stats.IdleConns())
	log.Printf("正在使用的连接数: %d", stats.AcquiredConns())
	log.Printf("最大连接数: %d", stats.MaxConns())
	
	// 计算连接池使用率
	if stats.MaxConns() > 0 {
		usageRate := float64(stats.AcquiredConns()) / float64(stats.MaxConns()) * 100
		log.Printf("连接池使用率: %.2f%%", usageRate)
		
		// 如果使用率过高，记录警告
		if usageRate > 80 {
			log.Printf("警告: 数据库连接池使用率过高 (%.2f%%)，建议增加最大连接数", usageRate)
		}
	}
}

// calculatePercentile 计算百分位数
func calculatePercentile(data []int64, percentile int) int64 {
	// 简化实现，实际应该使用更精确的算法
	if len(data) == 0 {
		return 0
	}

	index := (percentile * len(data)) / 100
	if index >= len(data) {
		index = len(data) - 1
	}

	return data[index]
}

// GlobalMeasure 全局性能测量函数
func GlobalMeasure(operation string, fn func() error) error {
	return globalMonitor.Measure(operation, fn)
}

// GetGlobalReport 获取全局性能报告
func GetGlobalReport() map[string]interface{} {
	return globalMonitor.GenerateReport()
}
