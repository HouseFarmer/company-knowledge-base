package domain

// Document 表示上传的文档
type Document struct {
	ID       string
	FileName string
	Size     int64
	MimeType string
}

// DocumentChunk 表示文档的一个分块
type DocumentChunk struct {
	ID         string
	DocumentID string
	FileName   string
	Text       string
	Embedding  []float32
}

// QueryResult 表示检索结果
type QueryResult struct {
	Question string
	Answer   string
	Contexts []string
}

// Conversation 表示对话会话
type Conversation struct {
	ID        string
	SessionID string
	CreatedAt int64
	Title     string
}

// ConversationMessage 表示对话消息
type ConversationMessage struct {
	ID             string
	ConversationID string
	SessionID      string
	Role           string // "user" 或 "assistant"
	Content        string
	Timestamp      int64
}

// ChatRequest 表示聊天请求
type ChatRequest struct {
	Question    string `json:"question"`
	SessionID   string `json:"session_id"`
	NewSession  bool   `json:"new_session"`
}

// ChatResponse 表示聊天响应
type ChatResponse struct {
	Question     string   `json:"question"`
	Answer       string   `json:"answer"`
	Contexts     []string `json:"contexts"`
	SessionID    string   `json:"session_id"`
	Conversation []ConversationMessage `json:"conversation"`
}
