package retriever

import (
	"fmt"

	"company-knowledge-base/internal/domain"
	"company-knowledge-base/internal/repository/pgvector"

	"github.com/jackc/pgx/v4/pgxpool"
)

type VectorRetrieverService struct {
	repo *pgvector.DocumentRepository
}

func NewVectorRetrieverService(pool *pgxpool.Pool) *VectorRetrieverService {
	return &VectorRetrieverService{
		repo: pgvector.NewDocumentRepository(pool),
	}
}

// Retrieve 检索相关文档块
func (s *VectorRetrieverService) Retrieve(embedding []float32, topK int) ([]domain.DocumentChunk, error) {
	// 动态调整检索数量，基于查询复杂度
	adjustedTopK := topK
	if len(embedding) > 1000 { // 复杂查询
		adjustedTopK = topK + 3
	}
	
	chunks, err := s.repo.FindSimilarChunks(embedding, adjustedTopK)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve similar chunks: %w", err)
	}
	
	// 过滤低质量匹配
	return s.filterLowQualityMatches(chunks), nil
}

// filterLowQualityMatches 过滤低质量匹配
func (s *VectorRetrieverService) filterLowQualityMatches(chunks []domain.DocumentChunk) []domain.DocumentChunk {
	if len(chunks) == 0 {
		return chunks
	}
	
	var filtered []domain.DocumentChunk
	for _, chunk := range chunks {
		// 过滤掉太短的文本块
		if len(chunk.Text) < 50 {
			continue
		}
		// 过滤掉包含大量特殊字符的文本块
		if s.containsTooManySpecialChars(chunk.Text) {
			continue
		}
		filtered = append(filtered, chunk)
	}
	
	// 如果过滤后为空，返回原始结果
	if len(filtered) == 0 && len(chunks) > 0 {
		return chunks[:min(3, len(chunks))] // 返回最多3个结果
	}
	
	return filtered
}

// containsTooManySpecialChars 检查是否包含过多特殊字符
func (s *VectorRetrieverService) containsTooManySpecialChars(text string) bool {
	specialChars := 0
	totalChars := len(text)
	
	for _, char := range text {
		if char < 32 || char > 126 { // 非ASCII字符或控制字符
			specialChars++
		}
	}
	
	// 如果特殊字符超过30%，认为是低质量文本
	return float64(specialChars)/float64(totalChars) > 0.3
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
