package pgvector

import (
	"context"
	"fmt"
	"strings"
	"time"

	"company-knowledge-base/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

// ConversationRepository 对话存储接口
type ConversationRepository interface {
	CreateConversation(ctx context.Context, sessionID string, title string) (*domain.Conversation, error)
	AddMessage(ctx context.Context, conversationID string, sessionID string, role string, content string) error
	GetConversationHistory(ctx context.Context, sessionID string, limit int) ([]domain.ConversationMessage, error)
	GetRecentConversations(ctx context.Context, limit int) ([]domain.Conversation, error)
}

type DocumentRepository struct {
	pool *pgxpool.Pool
}

func (r *DocumentRepository) FindSimilarChunksWithLowerThreshold(ctx context.Context, queryEmbedding []float32, topK int) ([]domain.DocumentChunk, error) {
	panic("unimplemented")
}

func NewDocumentRepository(pool *pgxpool.Pool) *DocumentRepository {
	return &DocumentRepository{pool: pool}
}

// formatVector 将float32切片格式化为pgvector兼容的字符串
// formatVector 将float32切片格式化为pgvector兼容的字符串（正确版本）
func formatVector(vector []float32) string {
	if len(vector) == 0 {
		return "[]" // 空向量
	}

	var builder strings.Builder
	builder.WriteString("[") // 使用方括号开始

	for i, v := range vector {
		if i > 0 {
			builder.WriteString(",")
		}
		builder.WriteString(fmt.Sprintf("%.6f", v)) // 保持精度
	}

	builder.WriteString("]") // 使用方括号结束
	return builder.String()
}

// StoreDocumentChunks 存储文档分块
func (r *DocumentRepository) StoreDocumentChunks(documentID uuid.UUID, fileName string, chunks []domain.DocumentChunk) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 准备批量插入
	batch := &pgx.Batch{}

	for _, chunk := range chunks {
		batch.Queue(
			`INSERT INTO document_chunks (id, document_id, file_name, chunk_text, embedding) 
			 VALUES ($1, $2, $3, $4, $5)`,
			uuid.New(),
			documentID,
			fileName,
			chunk.Text,
			formatVector(chunk.Embedding),
		)
	}

	// 执行批量操作
	br := tx.SendBatch(ctx, batch)

	// 检查所有操作是否成功
	for i := 0; i < batch.Len(); i++ {
		_, err := br.Exec()
		if err != nil {
			br.Close()
			return fmt.Errorf("failed to insert chunk %d: %w", i, err)
		}
	}

	// 关闭batch结果
	if err := br.Close(); err != nil {
		return fmt.Errorf("failed to close batch: %w", err)
	}

	// 提交事务
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// FindSimilarChunks 查找相似文本块
func (r *DocumentRepository) FindSimilarChunks(embedding []float32, topK int) ([]domain.DocumentChunk, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := r.pool.Query(ctx,
		`SELECT id, document_id, file_name, chunk_text 
		 FROM document_chunks 
		 ORDER BY embedding <=> $1 
		 LIMIT $2`,
		formatVector(embedding), topK)

	if err != nil {
		return nil, fmt.Errorf("failed to query similar chunks: %w", err)
	}
	defer rows.Close()

	var chunks []domain.DocumentChunk
	for rows.Next() {
		var chunk domain.DocumentChunk
		if err := rows.Scan(
			&chunk.ID,
			&chunk.DocumentID,
			&chunk.FileName,
			&chunk.Text,
		); err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return chunks, nil
}

// CreateConversation 创建对话会话
func (r *DocumentRepository) CreateConversation(ctx context.Context, sessionID string, title string) (*domain.Conversation, error) {
	if title == "" {
		title = "新对话"
	}

	conversation := &domain.Conversation{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		CreatedAt: time.Now().Unix(),
		Title:     title,
	}

	_, err := r.pool.Exec(ctx,
		"INSERT INTO conversations (id, session_id, created_at, title) VALUES ($1, $2, $3, $4)",
		conversation.ID, conversation.SessionID, conversation.CreatedAt, conversation.Title,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create conversation: %w", err)
	}

	return conversation, nil
}

// AddMessage 添加对话消息
func (r *DocumentRepository) AddMessage(ctx context.Context, conversationID string, sessionID string, role string, content string) error {
	_, err := r.pool.Exec(ctx,
		"INSERT INTO conversation_messages (id, conversation_id, session_id, role, content, timestamp) VALUES ($1, $2, $3, $4, $5, $6)",
		uuid.New().String(), conversationID, sessionID, role, content, time.Now().Unix(),
	)

	if err != nil {
		return fmt.Errorf("failed to add message: %w", err)
	}

	return nil
}

// GetConversationHistory 获取对话历史
func (r *DocumentRepository) GetConversationHistory(ctx context.Context, sessionID string, limit int) ([]domain.ConversationMessage, error) {
	if limit <= 0 {
		limit = 10
	}

	rows, err := r.pool.Query(ctx,
		"SELECT id, conversation_id, session_id, role, content, timestamp FROM conversation_messages WHERE session_id = $1 ORDER BY timestamp DESC LIMIT $2",
		sessionID, limit,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query conversation history: %w", err)
	}
	defer rows.Close()

	var messages []domain.ConversationMessage
	for rows.Next() {
		var msg domain.ConversationMessage
		err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.SessionID, &msg.Role, &msg.Content, &msg.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, msg)
	}

	// 反转顺序，使最新的消息在最后
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// GetRecentConversations 获取最近对话
func (r *DocumentRepository) GetRecentConversations(ctx context.Context, limit int) ([]domain.Conversation, error) {
	if limit <= 0 {
		limit = 10
	}

	rows, err := r.pool.Query(ctx,
		"SELECT DISTINCT ON (session_id) id, session_id, created_at, title FROM conversations ORDER BY session_id, created_at DESC LIMIT $1",
		limit,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query recent conversations: %w", err)
	}
	defer rows.Close()

	var conversations []domain.Conversation
	for rows.Next() {
		var conv domain.Conversation
		err := rows.Scan(&conv.ID, &conv.SessionID, &conv.CreatedAt, &conv.Title)
		if err != nil {
			return nil, fmt.Errorf("failed to scan conversation: %w", err)
		}
		conversations = append(conversations, conv)
	}

	return conversations, nil
}

// RunMigrations 运行数据库迁移
func RunMigrations(dbURL string) error {
	ctx := context.Background()

	// 创建临时连接运行迁移
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer conn.Close(ctx)

	// 检查pgvector扩展是否存在，如果不存在则创建
	var extensionExists bool
	err = conn.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT FROM pg_extension 
			WHERE extname = 'vector'
		)`).Scan(&extensionExists)

	if err != nil {
		return fmt.Errorf("failed to check vector extension: %w", err)
	}

	if !extensionExists {
		// 尝试创建pgvector扩展
		_, err = conn.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS vector`)
		if err != nil {
			return fmt.Errorf("failed to create vector extension: %w", err)
		}
	}

	// 检查所有需要的表是否存在
	var tablesExist bool
	err = conn.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_name = 'document_chunks'
		) AND EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_name = 'conversations'
		) AND EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_name = 'conversation_messages'
		)`).Scan(&tablesExist)

	if err != nil {
		return fmt.Errorf("failed to check table existence: %w", err)
	}

	if tablesExist {
		return nil // 所有表都已存在，无需迁移
	}

	// 创建表
	_, err = conn.Exec(ctx, `
		CREATE TABLE conversations (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			session_id TEXT NOT NULL,
			created_at BIGINT NOT NULL,
			title TEXT NOT NULL
		);
		
		CREATE TABLE conversation_messages (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			conversation_id UUID NOT NULL,
			session_id TEXT NOT NULL,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			timestamp BIGINT NOT NULL
		);
		
		CREATE INDEX idx_conversation_messages_session_id ON conversation_messages(session_id);
		CREATE INDEX idx_conversation_messages_timestamp ON conversation_messages(timestamp);
	`)

	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}
