package retriever

import "company-knowledge-base/internal/domain"

// RetrieverService 定义检索服务接口
type RetrieverService interface {
	// Retrieve 根据查询向量检索最相关的文档片段
	Retrieve(queryEmbedding []float32, topK int) ([]domain.DocumentChunk, error)
}
