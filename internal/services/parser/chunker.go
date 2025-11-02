package parser

import (
	"strings"
	"unicode"
)

// ChunkText 将文本分割成块
func (s *DocumentParserService) ChunkText(text string, chunkSize int) []string {
	var chunks []string

	// 先按句子分割
	sentences := splitSentences(text)

	currentChunk := ""
	for _, sentence := range sentences {
		// 如果当前块加上新句子不会超过大小，则添加
		if len(currentChunk)+len(sentence) <= chunkSize {
			currentChunk += sentence + " "
		} else {
			// 当前块已满，保存并开始新块
			if currentChunk != "" {
				chunks = append(chunks, strings.TrimSpace(currentChunk))
			}
			currentChunk = sentence + " "
		}
	}

	// 添加最后一个块
	if currentChunk != "" {
		chunks = append(chunks, strings.TrimSpace(currentChunk))
	}

	return chunks
}

// splitSentences 将文本分割成句子
func splitSentences(text string) []string {
	var sentences []string
	start := 0

	for i, r := range text {
		if isSentenceEnd(r) {
			// 检查下一个字符是否是空格或结束
			if i+1 >= len(text) || unicode.IsSpace(rune(text[i+1])) {
				sentence := text[start : i+1]
				sentences = append(sentences, strings.TrimSpace(sentence))
				start = i + 1
			}
		}
	}

	// 添加最后一句
	if start < len(text) {
		sentences = append(sentences, strings.TrimSpace(text[start:]))
	}

	return sentences
}

// isSentenceEnd 判断字符是否是句子结束符
func isSentenceEnd(r rune) bool {
	return r == '.' || r == '!' || r == '?' || r == '。' || r == '！' || r == '？'
}
