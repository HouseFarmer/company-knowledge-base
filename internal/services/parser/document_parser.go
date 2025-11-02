package parser

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/go-tika/tika"
)

type DocumentParserService struct {
	tikaClient *tika.Client
}

func NewDocumentParserService(tikaServerURL string) *DocumentParserService {
	return &DocumentParserService{
		tikaClient: tika.NewClient(nil, tikaServerURL),
	}
}

// ParseDocument 解析文档内容
func (s *DocumentParserService) ParseDocument(filePath string) (string, string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// 获取MIME类型
	mimeType, err := s.detectMIMEType(file)
	if err != nil {
		return "", "", fmt.Errorf("failed to detect MIME type: %w", err)
	}

	// 重置文件指针
	if _, err := file.Seek(0, 0); err != nil {
		return "", "", fmt.Errorf("failed to seek file: %w", err)
	}

	// 使用Tika解析内容
	content, err := s.tikaClient.Parse(context.Background(), file)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse document: %w", err)
	}

	// 清理内容
	cleanedContent := cleanContent(content)

	return cleanedContent, mimeType, nil
}

// detectMIMEType 检测文件MIME类型
func (s *DocumentParserService) detectMIMEType(file *os.File) (string, error) {
	// 获取当前文件位置
	originalPos, err := file.Seek(0, 1) // 获取当前位置
	if err != nil {
		return "", fmt.Errorf("failed to get file position: %w", err)
	}

	// 重置到文件开头
	if _, err := file.Seek(0, 0); err != nil {
		return "", fmt.Errorf("failed to seek to file start: %w", err)
	}

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// 恢复原始文件位置
	if _, err := file.Seek(originalPos, 0); err != nil {
		return "", fmt.Errorf("failed to restore file position: %w", err)
	}

	// 如果文件为空，返回默认类型
	if n == 0 {
		return "application/octet-stream", nil
	}

	mimeType := http.DetectContentType(buffer[:n])

	// 对于某些类型，使用文件扩展名进行二次验证
	ext := filepath.Ext(file.Name())
	if mimeType == "application/octet-stream" && ext != "" {
		if mime := mime.TypeByExtension(ext); mime != "" {
			mimeType = mime
		}
	}

	return mimeType, nil
}

// cleanContent 清理解析后的内容
func cleanContent(content string) string {
	// 移除多余的空格和换行
	content = strings.ReplaceAll(content, "\r", "")
	content = strings.ReplaceAll(content, "\n\n", "\n")
	content = strings.TrimSpace(content)

	// 移除HTML标签（如果存在）
	if strings.Contains(content, "<") && strings.Contains(content, ">") {
		content = removeHTMLTags(content)
	}

	return content
}

// removeHTMLTags 移除HTML标签
func removeHTMLTags(content string) string {
	var result strings.Builder
	var inTag bool

	for _, r := range content {
		if r == '<' {
			inTag = true
		} else if r == '>' {
			inTag = false
		} else if !inTag {
			result.WriteRune(r)
		}
	}

	return result.String()
}
