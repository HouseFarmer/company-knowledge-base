package generator

import (
	"context"
	"fmt"
	"strings"
	"time"

	"company-knowledge-base/pkg/glm"
)

type GLMGeneratorService struct {
	client *glm.Client
}

func NewGLMGeneratorService(client *glm.Client) *GLMGeneratorService {
	return &GLMGeneratorService{
		client: client,
	}
}

// GenerateAnswer 生成答案
func (s *GLMGeneratorService) GenerateAnswer(question string, contexts []string) (string, error) {
	prompt := s.buildPrompt(question, contexts)

	// 根据查询复杂度设置不同的超时时间
	timeout := s.determineTimeout(question, len(contexts))

	var answer string
	var err error

	if timeout > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		answer, err = s.client.GenerateChat(ctx, prompt)
	} else {
		answer, err = s.client.GenerateChat(context.Background(), prompt)
	}

	if err != nil {
		return "", fmt.Errorf("failed to generate answer: %w", err)
	}

	return answer, nil
}

// determineTimeout 根据查询复杂度和上下文数量确定超时时间
func (s *GLMGeneratorService) determineTimeout(question string, contextCount int) time.Duration {
	// 简单查询：5秒
	// 中等复杂度：15秒
	// 复杂查询：30秒

	// 基于问题长度和关键词判断复杂度
	questionLength := len(question)

	// 复杂查询关键词
	complexKeywords := []string{"如何", "为什么", "分析", "比较", "步骤", "措施", "策略", "优化"}

	isComplex := false
	for _, keyword := range complexKeywords {
		if strings.Contains(question, keyword) {
			isComplex = true
			break
		}
	}

	if questionLength > 50 || isComplex || contextCount > 5 {
		return 30 * time.Second // 复杂查询
	} else if questionLength > 20 || contextCount > 3 {
		return 15 * time.Second // 中等复杂度
	}

	return 5 * time.Second // 简单查询
}

// buildPrompt 构建提示词
func (s *GLMGeneratorService) buildPrompt(question string, contexts []string) string {
	var prompt strings.Builder

	// 专业的企业知识库助手角色定义
	prompt.WriteString("你是一个专业的企业知识库AI助手，请基于以下上下文信息回答问题。\n\n")

	// 添加上下文信息，按相关性排序
	if len(contexts) > 0 {
		prompt.WriteString("## 相关上下文信息\n")
		for i, context := range contexts {
			// 计算上下文相关性分数
			relevanceScore := s.calculateContextRelevance(context, question)
			prompt.WriteString(fmt.Sprintf("### 上下文片段 %d (相关性: %.2f)\n", i+1, relevanceScore))
			
			// 压缩上下文，提取关键信息
			compressedContext := s.compressContext(context, 200) // 限制为200字符
			prompt.WriteString(fmt.Sprintf("%s\n\n", compressedContext))
		}
	} else {
		prompt.WriteString("## 上下文信息\n")
		prompt.WriteString("当前没有找到相关的上下文信息。\n\n")
	}

	// 问题部分
	prompt.WriteString("## 用户问题\n")
	prompt.WriteString(fmt.Sprintf("%s\n\n", question))

	// 详细的回答要求
	prompt.WriteString("## 回答要求\n")
	prompt.WriteString("1. 优先使用高相关性上下文信息\n")
	prompt.WriteString("2. 如果上下文信息不足，请明确说明\n")
	prompt.WriteString("3. 避免编造不存在的信息\n")
	prompt.WriteString("4. 提供具体、准确的回答\n")
	prompt.WriteString("5. 如果涉及多个方面，请分点说明\n")
	prompt.WriteString("6. 语言专业、简洁、易于理解\n\n")

	prompt.WriteString("请基于以上要求给出最佳回答。")

	return prompt.String()
}

// calculateContextRelevance 计算上下文与问题的相关性
func (s *GLMGeneratorService) calculateContextRelevance(context, question string) float64 {
	// 简单的关键词匹配算法
	questionWords := strings.Fields(question)
	contextWords := strings.Fields(context)
	
	if len(questionWords) == 0 || len(contextWords) == 0 {
		return 0.0
	}
	
	// 计算关键词匹配度
	matchCount := 0
	for _, qWord := range questionWords {
		if len(qWord) > 2 { // 忽略过短的词
			for _, cWord := range contextWords {
				if strings.Contains(strings.ToLower(cWord), strings.ToLower(qWord)) {
					matchCount++
					break
				}
			}
		}
	}
	
	return float64(matchCount) / float64(len(questionWords))
}

// compressContext 压缩上下文，提取关键信息
func (s *GLMGeneratorService) compressContext(context string, maxLength int) string {
	if len(context) <= maxLength {
		return context
	}
	
	// 提取前maxLength个字符，并确保句子完整
	compressed := context[:maxLength]
	lastPeriod := strings.LastIndex(compressed, ".")
	if lastPeriod > maxLength/2 {
		compressed = compressed[:lastPeriod+1]
	}
	
	return compressed + "..."
}
