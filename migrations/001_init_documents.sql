-- 创建文档块表
CREATE TABLE document_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID NOT NULL,
    file_name TEXT NOT NULL,
    chunk_text TEXT NOT NULL,
    embedding VECTOR(1024)
);

-- 创建向量索引
CREATE INDEX ON document_chunks USING ivfflat (embedding vector_cosine_ops);