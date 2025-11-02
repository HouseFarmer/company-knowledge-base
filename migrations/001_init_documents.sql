-- 创建文档块表
CREATE TABLE document_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID NOT NULL,
    file_name TEXT NOT NULL,
    chunk_text TEXT NOT NULL,
    embedding VECTOR(1024)
);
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
CREATE INDEX ON document_chunks USING ivfflat (embedding vector_cosine_ops);