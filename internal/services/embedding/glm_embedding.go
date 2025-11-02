package embedding

import (
	"context"
	"fmt"
	"sync"
	"time"

	"company-knowledge-base/pkg/glm"
)

type GLMEmbeddingService struct {
	client *glm.Client
}

func NewGLMEmbeddingService(client *glm.Client) *GLMEmbeddingService {
	return &GLMEmbeddingService{
		client: client,
	}
}

// GetEmbedding 获取文本向量
func (s *GLMEmbeddingService) GetEmbedding(text string) ([]float32, error) {
	embedding, err := s.client.GetEmbedding(context.Background(), text)
	if err != nil {
		return nil, fmt.Errorf("GLM embedding error: %w", err)
	}
	return embedding, nil
}

// GetBatchEmbedding 批量获取文本向量
func (s *GLMEmbeddingService) GetBatchEmbedding(texts []string) ([][]float32, error) {
	// 限制批量处理数量，避免过多API调用
	const maxBatchSize = 10
	if len(texts) > maxBatchSize {
		texts = texts[:maxBatchSize]
	}
	
	embeddings := make([][]float32, len(texts))
	semaphore := make(chan struct{}, 3) // 并发控制，最多3个并发请求
	errors := make(chan error, len(texts))
	
	var wg sync.WaitGroup
	
	for i, text := range texts {
		wg.Add(1)
		go func(idx int, txt string) {
			defer wg.Done()
			
			semaphore <- struct{}{} // 获取信号量
			defer func() { <-semaphore }() // 释放信号量
			
			embedding, err := s.GetEmbedding(txt)
			if err != nil {
				errors <- fmt.Errorf("text %d: %w", idx, err)
				return
			}
			
			embeddings[idx] = embedding
			
			// 添加延迟以避免API限流
			time.Sleep(200 * time.Millisecond)
		}(i, text)
	}
	
	wg.Wait()
	close(errors)
	
	// 检查是否有错误
	var errorList []error
	for err := range errors {
		errorList = append(errorList, err)
	}
	
	if len(errorList) > 0 {
		return nil, fmt.Errorf("batch embedding failed: %v", errorList)
	}
	
	return embeddings, nil
}
