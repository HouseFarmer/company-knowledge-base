package generator

// GeneratorService 定义答案生成服务接口
type GeneratorService interface {
	// GenerateAnswer 根据问题和上下文生成答案
	GenerateAnswer(question string, contexts []string) (string, error)
}
