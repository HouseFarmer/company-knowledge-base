package embedding

// EmbeddingService 定义文本嵌入服务接口
type EmbeddingService interface {
	// GetEmbedding 获取单个文本的嵌入向量
	GetEmbedding(text string) ([]float32, error)

	// GetBatchEmbedding 批量获取文本的嵌入向量
	GetBatchEmbedding(texts []string) ([][]float32, error)
}
