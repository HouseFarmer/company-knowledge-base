package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"company-knowledge-base/internal/domain"
	"company-knowledge-base/internal/repository/pgvector"
	"company-knowledge-base/internal/services/embedding"
	"company-knowledge-base/internal/services/generator"
	"company-knowledge-base/internal/services/parser"
	"company-knowledge-base/internal/services/retriever"

	"github.com/google/uuid"
)

type Handler struct {
	documentRepo     *pgvector.DocumentRepository
	embeddingService embedding.EmbeddingService
	parserService    parser.DocumentParserService
	retrieverService retriever.RetrieverService
	generatorService generator.GeneratorService
	logger           *log.Logger
}

func NewHandler(
	documentRepo *pgvector.DocumentRepository,
	embeddingService embedding.EmbeddingService,
	parserService parser.DocumentParserService,
	retrieverService retriever.RetrieverService,
	generatorService generator.GeneratorService,
	logger *log.Logger,
) *Handler {
	return &Handler{
		documentRepo:     documentRepo,
		embeddingService: embeddingService,
		parserService:    parserService,
		retrieverService: retrieverService,
		generatorService: generatorService,
		logger:           logger,
	}
}

// UploadHandler 处理文档上传
func (h *Handler) UploadHandler(w http.ResponseWriter, r *http.Request) {
	// 限制上传大小
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10MB

	// 解析表单
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	// 获取文件
	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Invalid file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "upload-*.tmp")
	if err != nil {
		h.logger.Printf("Failed to create temp file: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	// 保存文件内容
	if _, err := io.Copy(tempFile, file); err != nil {
		h.logger.Printf("Failed to save file: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 解析文档内容
	content, mimeType, err := h.parserService.ParseDocument(tempFile.Name())
	if err != nil {
		h.logger.Printf("Failed to parse document: %v", err)
		http.Error(w, "Failed to parse document", http.StatusInternalServerError)
		return
	}

	// 分块文本
	chunks := h.parserService.ChunkText(content, 500)

	// 生成向量
	embeddings, err := h.embeddingService.GetBatchEmbedding(chunks)
	if err != nil {
		h.logger.Printf("Failed to generate embeddings: %v", err)
		http.Error(w, "Failed to generate embeddings", http.StatusInternalServerError)
		return
	}

	// 准备文档块
	documentID := uuid.New()
	docChunks := make([]domain.DocumentChunk, len(chunks))
	for i, chunk := range chunks {
		docChunks[i] = domain.DocumentChunk{
			DocumentID: documentID.String(),
			FileName:   handler.Filename,
			Text:       chunk,
			Embedding:  embeddings[i],
		}
	}

	// 存储到数据库
	h.logger.Printf("Storing %d chunks for document %s", len(docChunks), documentID)

	// 调用repository存储文档块
	if err := h.documentRepo.StoreDocumentChunks(documentID, handler.Filename, docChunks); err != nil {
		h.logger.Printf("Failed to store document chunks: %v", err)
		http.Error(w, "Failed to store document", http.StatusInternalServerError)
		return
	}

	// 返回成功响应
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"document_id": documentID,
		"file_name":   handler.Filename,
		"mime_type":   mimeType,
		"chunk_count": len(chunks),
	})
}

// AskHandler 处理问答请求
func (h *Handler) AskHandler(w http.ResponseWriter, r *http.Request) {
	// 解析请求
	var request struct {
		Question string `json:"question"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.Question == "" {
		http.Error(w, "Question is required", http.StatusBadRequest)
		return
	}

	// 生成问题向量
	questionEmbedding, err := h.embeddingService.GetEmbedding(request.Question)
	if err != nil {
		h.logger.Printf("Failed to generate question embedding: %v", err)
		http.Error(w, "Failed to process question", http.StatusInternalServerError)
		return
	}

	// 检索相关文档块（优化为3个，提高响应速度）
	chunks, err := h.retrieverService.Retrieve(questionEmbedding, 3)
	if err != nil {
		h.logger.Printf("Failed to retrieve documents: %v", err)
		http.Error(w, "Failed to retrieve documents", http.StatusInternalServerError)
		return
	}

	// 提取并优化上下文文本
	contexts := h.optimizeContexts(chunks)

	// 生成答案
	answer, err := h.generatorService.GenerateAnswer(request.Question, contexts)
	if err != nil {
		h.logger.Printf("Failed to generate answer: %v", err)
		http.Error(w, "Failed to generate answer", http.StatusInternalServerError)
		return
	}

	// 返回响应
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"question": request.Question,
		"answer":   answer,
		"contexts": contexts,
	})
}

// GetConversationsHandler 获取对话列表
func (h *Handler) GetConversationsHandler(w http.ResponseWriter, r *http.Request) {
	conversations, err := h.documentRepo.GetRecentConversations(r.Context(), 20)
	if err != nil {
		h.logger.Printf("Failed to get conversations: %v", err)
		http.Error(w, "Failed to get conversations", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"conversations": conversations,
	})
}

// GetConversationHistoryHandler 获取特定对话的历史消息
func (h *Handler) GetConversationHistoryHandler(w http.ResponseWriter, r *http.Request) {
	// 获取查询参数
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" || sessionID == "null" || sessionID == "undefined" {
		http.Error(w, "session_id is required", http.StatusBadRequest)
		return
	}

	// 获取对话历史
	messages, err := h.documentRepo.GetConversationHistory(r.Context(), sessionID, 50)
	if err != nil {
		h.logger.Printf("Failed to get conversation history: %v", err)
		http.Error(w, "Failed to get conversation history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"messages": messages,
	})
}

// ChatHandler 处理带历史上下文的聊天请求
func (h *Handler) ChatHandler(w http.ResponseWriter, r *http.Request) {
	// 解析请求
	var request domain.ChatRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.Question == "" {
		http.Error(w, "Question is required", http.StatusBadRequest)
		return
	}

	// 生成或获取会话ID
	sessionID := request.SessionID
	if sessionID == "" || sessionID == "null" || sessionID == "undefined" || request.NewSession {
		sessionID = uuid.New().String()
	}

	// 获取对话历史
	var conversationHistory []domain.ConversationMessage
	if !request.NewSession && sessionID != "" {
		history, err := h.documentRepo.GetConversationHistory(r.Context(), sessionID, 10)
		if err != nil {
			h.logger.Printf("Failed to get conversation history: %v", err)
		} else {
			conversationHistory = history
		}
	}

	// 如果是新会话，创建对话记录
	if request.NewSession || len(conversationHistory) == 0 {
		title := request.Question
		if len(title) > 50 {
			title = title[:50] + "..."
		}
		_, err := h.documentRepo.CreateConversation(r.Context(), sessionID, title)
		if err != nil {
			h.logger.Printf("Failed to create conversation: %v", err)
		}
	}

	// 生成问题向量
	questionEmbedding, err := h.embeddingService.GetEmbedding(request.Question)
	if err != nil {
		h.logger.Printf("Failed to generate question embedding: %v", err)
		http.Error(w, "Failed to process question", http.StatusInternalServerError)
		return
	}

	// 检索相关文档块
	chunks, err := h.retrieverService.Retrieve(questionEmbedding, 5)
	if err != nil {
		h.logger.Printf("Failed to retrieve documents: %v", err)
		http.Error(w, "Failed to retrieve documents", http.StatusInternalServerError)
		return
	}

	// 提取上下文文本
	contexts := make([]string, len(chunks))
	for i, chunk := range chunks {
		contexts[i] = chunk.Text
	}

	// 构建包含历史对话的提示词
	prompt := h.buildChatPrompt(request.Question, contexts, conversationHistory)

	// 生成答案
	answer, err := h.generatorService.GenerateAnswer(request.Question, []string{prompt})
	if err != nil {
		h.logger.Printf("Failed to generate answer: %v", err)
		http.Error(w, "Failed to generate answer", http.StatusInternalServerError)
		return
	}

	// 保存用户消息
	if err := h.documentRepo.AddMessage(r.Context(), sessionID, sessionID, "user", request.Question); err != nil {
		h.logger.Printf("Failed to save user message: %v", err)
	}

	// 保存助手消息
	if err := h.documentRepo.AddMessage(r.Context(), sessionID, sessionID, "assistant", answer); err != nil {
		h.logger.Printf("Failed to save assistant message: %v", err)
	}

	// 返回响应
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(domain.ChatResponse{
		Question:  request.Question,
		Answer:    answer,
		Contexts:  contexts,
		SessionID: sessionID,
		Conversation: append(conversationHistory,
			domain.ConversationMessage{
				Role:    "user",
				Content: request.Question,
			},
			domain.ConversationMessage{
				Role:    "assistant",
				Content: answer,
			},
		),
	})
}

// buildChatPrompt 构建包含历史对话的提示词
func (h *Handler) buildChatPrompt(question string, contexts []string, history []domain.ConversationMessage) string {
	var promptBuilder strings.Builder

	promptBuilder.WriteString("你是一个企业知识库助手，请根据以下上下文信息回答问题。同时考虑之前的对话历史来提供连贯的回答。\n\n")

	// 添加上下文信息
	if len(contexts) > 0 {
		promptBuilder.WriteString("相关上下文信息：\n")
		for i, context := range contexts {
			promptBuilder.WriteString(fmt.Sprintf("上下文片段 %d:\n%s\n\n", i+1, context))
		}
	}

	// 添加对话历史
	if len(history) > 0 {
		promptBuilder.WriteString("对话历史：\n")
		for _, msg := range history {
			role := "用户"
			if msg.Role == "assistant" {
				role = "助手"
			}
			promptBuilder.WriteString(fmt.Sprintf("%s: %s\n", role, msg.Content))
		}
		promptBuilder.WriteString("\n")
	}

	promptBuilder.WriteString(fmt.Sprintf("当前问题：%s\n\n请给出准确、简洁且考虑对话历史的回答：", question))

	return promptBuilder.String()
}

// optimizeContexts 优化上下文文本
func (h *Handler) optimizeContexts(chunks []domain.DocumentChunk) []string {
	const maxContextLength = 4000 // 最大上下文长度
	const maxChunks = 5           // 最大上下文块数

	var contexts []string
	currentLength := 0

	for i, chunk := range chunks {
		if i >= maxChunks {
			break
		}

		chunkText := strings.TrimSpace(chunk.Text)
		if len(chunkText) == 0 {
			continue
		}

		// 如果添加这个块会超过最大长度，则截断或跳过
		if currentLength+len(chunkText) > maxContextLength {
			remainingLength := maxContextLength - currentLength
			if remainingLength > 100 { // 至少保留100字符
				chunkText = chunkText[:remainingLength] + "..."
				contexts = append(contexts, chunkText)
			}
			break
		}

		contexts = append(contexts, chunkText)
		currentLength += len(chunkText)
	}

	return contexts
}
