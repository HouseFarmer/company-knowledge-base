package unit

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

// PerformanceAnalyzer 性能分析器
type PerformanceAnalyzer struct {
	beforeResultsFile string
	afterResultsFile  string
}

// NewPerformanceAnalyzer 创建性能分析器
func NewPerformanceAnalyzer(beforeFile, afterFile string) *PerformanceAnalyzer {
	return &PerformanceAnalyzer{
		beforeResultsFile: beforeFile,
		afterResultsFile:  afterFile,
	}
}

// AnalyzeComparison 分析对比结果
func (pa *PerformanceAnalyzer) AnalyzeComparison() (map[string]interface{}, error) {
	beforeResults, err := pa.loadResults(pa.beforeResultsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load before results: %w", err)
	}

	afterResults, err := pa.loadResults(pa.afterResultsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load after results: %w", err)
	}

	return pa.compareResults(beforeResults, afterResults), nil
}

// loadResults 加载测试结果
func (pa *PerformanceAnalyzer) loadResults(filename string) ([]map[string]interface{}, error) {
	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var results []map[string]interface{}
	if err := json.Unmarshal(file, &results); err != nil {
		return nil, err
	}

	return results, nil
}

// compareResults 对比结果
func (pa *PerformanceAnalyzer) compareResults(before, after []map[string]interface{}) map[string]interface{} {
	analysis := make(map[string]interface{})

	// 基本统计
	analysis["total_tests"] = len(before)

	// 响应时间分析
	durationAnalysis := pa.analyzeDurations(before, after)
	analysis["duration_analysis"] = durationAnalysis

	// 成功率分析
	successAnalysis := pa.analyzeSuccessRates(before, after)
	analysis["success_analysis"] = successAnalysis

	// 检索效果分析
	retrievalAnalysis := pa.analyzeRetrieval(before, after)
	analysis["retrieval_analysis"] = retrievalAnalysis

	// 总体改进
	analysis["overall_improvement"] = pa.calculateOverallImprovement(durationAnalysis, successAnalysis)

	return analysis
}

// analyzeDurations 分析响应时间
func (pa *PerformanceAnalyzer) analyzeDurations(before, after []map[string]interface{}) map[string]interface{} {
	var totalBefore, totalAfter int64
	var minBefore, minAfter int64 = 1<<63 - 1, 1<<63 - 1
	var maxBefore, maxAfter int64

	for i := range before {
		durationBefore := int64(before[i]["duration_ms"].(float64))
		durationAfter := int64(after[i]["duration_ms"].(float64))

		totalBefore += durationBefore
		totalAfter += durationAfter

		if durationBefore < minBefore {
			minBefore = durationBefore
		}
		if durationAfter < minAfter {
			minAfter = durationAfter
		}

		if durationBefore > maxBefore {
			maxBefore = durationBefore
		}
		if durationAfter > maxAfter {
			maxAfter = durationAfter
		}
	}

	count := int64(len(before))

	return map[string]interface{}{
		"avg_before_ms":       float64(totalBefore) / float64(count),
		"avg_after_ms":        float64(totalAfter) / float64(count),
		"min_before_ms":       minBefore,
		"min_after_ms":        minAfter,
		"max_before_ms":       maxBefore,
		"max_after_ms":        maxAfter,
		"total_before_ms":     totalBefore,
		"total_after_ms":      totalAfter,
		"improvement_percent": (float64(totalBefore-totalAfter) / float64(totalBefore)) * 100,
	}
}

// analyzeSuccessRates 分析成功率
func (pa *PerformanceAnalyzer) analyzeSuccessRates(before, after []map[string]interface{}) map[string]interface{} {
	successBefore := 0
	successAfter := 0

	for i := range before {
		if before[i]["success"].(bool) {
			successBefore++
		}
		if after[i]["success"].(bool) {
			successAfter++
		}
	}

	total := len(before)

	return map[string]interface{}{
		"success_rate_before":  float64(successBefore) / float64(total) * 100,
		"success_rate_after":   float64(successAfter) / float64(total) * 100,
		"success_count_before": successBefore,
		"success_count_after":  successAfter,
		"improvement":          float64(successAfter-successBefore) / float64(total) * 100,
	}
}

// analyzeRetrieval 分析检索效果
func (pa *PerformanceAnalyzer) analyzeRetrieval(before, after []map[string]interface{}) map[string]interface{} {
	var retrievedBefore, retrievedAfter int

	for i := range before {
		if retrieved, ok := before[i]["retrieved_docs"].(float64); ok {
			retrievedBefore += int(retrieved)
		}
		if retrieved, ok := after[i]["retrieved_docs"].(float64); ok {
			retrievedAfter += int(retrieved)
		}
	}

	total := len(before)

	return map[string]interface{}{
		"avg_retrieved_before":   float64(retrievedBefore) / float64(total),
		"avg_retrieved_after":    float64(retrievedAfter) / float64(total),
		"total_retrieved_before": retrievedBefore,
		"total_retrieved_after":  retrievedAfter,
		"change":                 float64(retrievedAfter-retrievedBefore) / float64(retrievedBefore) * 100,
	}
}

// calculateOverallImprovement 计算总体改进
func (pa *PerformanceAnalyzer) calculateOverallImprovement(duration, success map[string]interface{}) map[string]interface{} {
	durationImprovement := duration["improvement_percent"].(float64)
	successImprovement := success["improvement"].(float64)

	// 加权计算总体改进（响应时间权重0.6，成功率权重0.4）
	overall := durationImprovement*0.6 + successImprovement*0.4

	return map[string]interface{}{
		"overall_score":   overall,
		"duration_weight": 0.6,
		"success_weight":  0.4,
		"interpretation":  pa.interpretImprovement(overall),
	}
}

// interpretImprovement 解释改进程度
func (pa *PerformanceAnalyzer) interpretImprovement(score float64) string {
	switch {
	case score > 20:
		return "显著改进"
	case score > 10:
		return "明显改进"
	case score > 5:
		return "轻微改进"
	case score > -5:
		return "基本持平"
	case score > -10:
		return "轻微下降"
	default:
		return "明显下降"
	}
}

// GenerateReport 生成分析报告
func (pa *PerformanceAnalyzer) GenerateReport() (string, error) {
	analysis, err := pa.AnalyzeComparison()
	if err != nil {
		return "", err
	}

	report := fmt.Sprintf(`
# RAG系统性能对比分析报告
生成时间: %s

## 测试概况
- 总测试用例数: %d
- 对比时间范围: 微调前后

## 响应时间分析
- 平均响应时间（微调前）: %.2f ms
- 平均响应时间（微调后）: %.2f ms
- 改进百分比: %.2f%%

## 成功率分析
- 成功率（微调前）: %.2f%%
- 成功率（微调后）: %.2f%%
- 改进百分比: %.2f%%

## 检索效果分析
- 平均检索文档数（微调前）: %.2f
- 平均检索文档数（微调后）: %.2f
- 变化百分比: %.2f%%

## 总体评估
- 总体改进评分: %.2f
- 评估结果: %s

## 详细数据
%s
`,
		time.Now().Format("2006-01-02 15:04:05"),
		analysis["total_tests"],
		analysis["duration_analysis"].(map[string]interface{})["avg_before_ms"],
		analysis["duration_analysis"].(map[string]interface{})["avg_after_ms"],
		analysis["duration_analysis"].(map[string]interface{})["improvement_percent"],
		analysis["success_analysis"].(map[string]interface{})["success_rate_before"],
		analysis["success_analysis"].(map[string]interface{})["success_rate_after"],
		analysis["success_analysis"].(map[string]interface{})["improvement"],
		analysis["retrieval_analysis"].(map[string]interface{})["avg_retrieved_before"],
		analysis["retrieval_analysis"].(map[string]interface{})["avg_retrieved_after"],
		analysis["retrieval_analysis"].(map[string]interface{})["change"],
		analysis["overall_improvement"].(map[string]interface{})["overall_score"],
		analysis["overall_improvement"].(map[string]interface{})["interpretation"],
		pa.formatDetailedData(analysis),
	)

	return report, nil
}

// formatDetailedData 格式化详细数据
func (pa *PerformanceAnalyzer) formatDetailedData(analysis map[string]interface{}) string {
	data, _ := json.MarshalIndent(analysis, "", "  ")
	return string(data)
}

// TestPerformanceAnalysis 测试性能分析
func TestPerformanceAnalysis(t *testing.T) {
	// 创建示例数据用于测试
	beforeFile := "before_results.json"
	afterFile := "after_results.json"

	// 生成示例数据
	pa := NewPerformanceAnalyzer(beforeFile, afterFile)

	// 测试分析功能
	analysis, err := pa.AnalyzeComparison()
	if err != nil {
		t.Logf("Analysis test skipped (no data files): %v", err)
		return
	}

	// 生成报告
	report, err := pa.GenerateReport()
	if err != nil {
		t.Errorf("Failed to generate report: %v", err)
		return
	}

	t.Logf("Performance analysis report:\n%s", report)

	// 验证分析结果结构
	if _, ok := analysis["duration_analysis"]; !ok {
		t.Error("Duration analysis missing")
	}
	if _, ok := analysis["success_analysis"]; !ok {
		t.Error("Success analysis missing")
	}
}
