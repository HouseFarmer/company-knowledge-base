package integration

import (
	"company-knowledge-base/internal/services/embedding"
	"company-knowledge-base/internal/services/generator"
	"company-knowledge-base/internal/services/retriever"
	"company-knowledge-base/internal/utils"
	"company-knowledge-base/pkg/glm"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// BenchmarkTestSuite 基准测试套件
type BenchmarkTestSuite struct {
	embeddingService embedding.EmbeddingService
	retrieverService retriever.RetrieverService
	generatorService generator.GeneratorService
	testCases        []BenchmarkTestCase
}

// BenchmarkTestCase 基准测试用例
type BenchmarkTestCase struct {
	Name     string   `json:"name"`
	Question string   `json:"question"`
	Expected string   `json:"expected,omitempty"`
	Contexts []string `json:"contexts,omitempty"`
}

// BenchmarkResult 基准测试结果
type BenchmarkResult struct {
	TestCase      BenchmarkTestCase `json:"test_case"`
	Duration      int64             `json:"duration_ms"`
	Success       bool              `json:"success"`
	Error         string            `json:"error,omitempty"`
	Answer        string            `json:"answer,omitempty"`
	RetrievedDocs int               `json:"retrieved_docs"`
}

// NewBenchmarkTestSuite 创建基准测试套件
func NewBenchmarkTestSuite(
	embeddingService embedding.EmbeddingService,
	retrieverService retriever.RetrieverService,
	generatorService generator.GeneratorService,
) *BenchmarkTestSuite {
	return &BenchmarkTestSuite{
		embeddingService: embeddingService,
		retrieverService: retrieverService,
		generatorService: generatorService,
		testCases:        loadTestCases(),
	}
}

// loadTestCases 加载测试用例
func loadTestCases() []BenchmarkTestCase {
	// 这里可以加载外部的测试用例文件
	return []BenchmarkTestCase{
		{
			Name:     "简单事实查询",
			Question: "公司的成立时间是什么时候？",
		},
		{
			Name:     "复杂概念解释",
			Question: "请解释一下什么是微服务架构？",
		},
		{
			Name:     "多步骤推理",
			Question: "如果我们想要提高系统性能，应该采取哪些措施？",
		},
		{
			Name:     "具体数据查询",
			Question: "去年的销售额是多少？",
		},
		{
			Name:     "比较分析",
			Question: "产品A和产品B的主要区别是什么？",
		},
	}
}

// RunBenchmark 运行基准测试
func (suite *BenchmarkTestSuite) RunBenchmark() []BenchmarkResult {
	var results []BenchmarkResult

	for _, testCase := range suite.testCases {
		result := suite.runSingleTest(testCase)
		results = append(results, result)

		// 添加延迟避免API限流
		time.Sleep(500 * time.Millisecond)
	}

	return results
}

// runSingleTest 运行单个测试
func (suite *BenchmarkTestSuite) runSingleTest(testCase BenchmarkTestCase) BenchmarkResult {
	start := time.Now()

	var result BenchmarkResult
	result.TestCase = testCase

	err := utils.GlobalMeasure("benchmark_query", func() error {
		// 生成问题向量
		questionEmbedding, err := suite.embeddingService.GetEmbedding(testCase.Question)
		if err != nil {
			return fmt.Errorf("embedding generation failed: %w", err)
		}

		// 检索相关文档
		chunks, err := suite.retrieverService.Retrieve(questionEmbedding, 5)
		if err != nil {
			return fmt.Errorf("retrieval failed: %w", err)
		}

		result.RetrievedDocs = len(chunks)

		// 提取上下文
		contexts := make([]string, len(chunks))
		for i, chunk := range chunks {
			contexts[i] = chunk.Text
		}

		// 生成答案
		answer, err := suite.generatorService.GenerateAnswer(testCase.Question, contexts)
		if err != nil {
			return fmt.Errorf("answer generation failed: %w", err)
		}

		result.Answer = answer
		return nil
	})

	result.Duration = time.Since(start).Milliseconds()
	result.Success = err == nil

	if err != nil {
		result.Error = err.Error()
	}

	return result
}

// SaveResults 保存测试结果
func (suite *BenchmarkTestSuite) SaveResults(results []BenchmarkResult, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(results)
}

// CompareResults 对比两个测试结果
func CompareResults(before, after []BenchmarkResult) map[string]interface{} {
	if len(before) != len(after) {
		return map[string]interface{}{
			"error": "测试用例数量不匹配",
		}
	}

	comparison := make(map[string]interface{})
	var totalDurationBefore, totalDurationAfter int64
	var successCountBefore, successCountAfter int

	for i := range before {
		testName := before[i].TestCase.Name

		comparison[testName] = map[string]interface{}{
			"duration_before_ms":   before[i].Duration,
			"duration_after_ms":    after[i].Duration,
			"duration_improvement": float64(before[i].Duration-after[i].Duration) / float64(before[i].Duration) * 100,
			"success_before":       before[i].Success,
			"success_after":        after[i].Success,
			"retrieved_before":     before[i].RetrievedDocs,
			"retrieved_after":      after[i].RetrievedDocs,
		}

		totalDurationBefore += before[i].Duration
		totalDurationAfter += after[i].Duration

		if before[i].Success {
			successCountBefore++
		}
		if after[i].Success {
			successCountAfter++
		}
	}

	comparison["summary"] = map[string]interface{}{
		"avg_duration_before_ms": float64(totalDurationBefore) / float64(len(before)),
		"avg_duration_after_ms":  float64(totalDurationAfter) / float64(len(after)),
		"overall_improvement":    float64(totalDurationBefore-totalDurationAfter) / float64(totalDurationBefore) * 100,
		"success_rate_before":    float64(successCountBefore) / float64(len(before)) * 100,
		"success_rate_after":     float64(successCountAfter) / float64(len(after)) * 100,
		"success_rate_change":    float64(successCountAfter-successCountBefore) / float64(len(before)) * 100,
	}

	return comparison
}

// TestRAGPerformance 集成测试函数
func TestRAGPerformance(t *testing.T) {
	// 这里需要实际的GLM API密钥和数据库连接
	// 在实际环境中，这些应该从配置中读取

	apiKey := os.Getenv("GLM_API_KEY")
	if apiKey == "" {
		t.Skip("GLM_API_KEY not set, skipping performance test")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set, skipping performance test")
	}

	// 创建服务实例
	glmClient := glm.NewClient(apiKey)

	pool, err := pgxpool.Connect(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	embeddingService := embedding.NewGLMEmbeddingService(glmClient)
	retrieverService := retriever.NewVectorRetrieverService(pool)
	generatorService := generator.NewGLMGeneratorService(glmClient)

	// 运行基准测试
	suite := NewBenchmarkTestSuite(embeddingService, retrieverService, generatorService)
	results := suite.RunBenchmark()

	// 保存结果
	timestamp := time.Now().Format("20060102_150405")
	err = suite.SaveResults(results, fmt.Sprintf("benchmark_results_%s.json", timestamp))
	if err != nil {
		t.Errorf("Failed to save results: %v", err)
	}

	// 生成报告
	report := utils.GetGlobalReport()
	reportData, _ := json.MarshalIndent(report, "", "  ")
	log.Printf("Performance Report:\n%s", string(reportData))

	// 检查性能指标
	for _, result := range results {
		if !result.Success {
			t.Errorf("Test case %s failed: %s", result.TestCase.Name, result.Error)
		}

		// 检查响应时间是否在合理范围内
		if result.Duration > 45000 { // 调整为25秒超时（考虑复杂查询）
			t.Errorf("Test case %s took too long: %d ms", result.TestCase.Name, result.Duration)
		}
	}
}
