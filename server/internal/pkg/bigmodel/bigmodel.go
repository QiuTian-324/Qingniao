// Package bigmodel 封装智谱 BigModel（open.bigmodel.cn）的 OpenAI 兼容接口：
// 模型列表、流式对话（含思维链）与文生图。
package bigmodel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client 是智谱 BigModel 客户端。Key 为空时视为未启用。
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// New 创建客户端。智谱为国内直连服务，这里显式不走系统代理，
// 避免本机代理异常（如 CONNECT 502）拖垮 AI 模块。
func New(baseURL, apiKey string) *Client {
	tr := &http.Transport{
		Proxy:                 nil,
		MaxIdleConns:          50,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 90 * time.Second,
	}
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:  strings.TrimSpace(apiKey),
		http:    &http.Client{Transport: tr},
	}
}

// Enabled 是否配置了 API Key。
func (c *Client) Enabled() bool { return c != nil && c.apiKey != "" }

// APIError 上游返回的错误。Code 为智谱业务错误码（如 1113 余额不足、1211 模型不存在）。
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("bigmodel %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("bigmodel %d: %s", e.Status, e.Message)
}

type rawAPIError struct {
	Error *struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func errorCode(v any) string {
	switch c := v.(type) {
	case nil:
		return ""
	case string:
		return c
	case float64:
		return fmt.Sprintf("%.0f", c)
	default:
		return fmt.Sprint(c)
	}
}

func parseAPIError(status int, raw []byte) error {
	var eb rawAPIError
	_ = json.Unmarshal(raw, &eb)
	code, msg := "", ""
	if eb.Error != nil {
		code = errorCode(eb.Error.Code)
		msg = eb.Error.Message
	}
	if msg == "" {
		msg = strings.TrimSpace(string(raw))
		if len(msg) > 300 {
			msg = msg[:300]
		}
	}
	return &APIError{Status: status, Code: code, Message: msg}
}

func (c *Client) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json, text/event-stream")
	return c.http.Do(req)
}

// ---------- 模型列表 ----------

// Model 是 /models 返回的一个模型（智谱只返回 id / created / owned_by）。
type Model struct {
	ID      string
	Created int64
}

// ListModels 拉取账号可见的模型 id 列表。
func (c *Client) ListModels(ctx context.Context) ([]Model, error) {
	resp, err := c.do(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(resp.StatusCode, raw)
	}
	var out struct {
		Data []struct {
			ID      string `json:"id"`
			Created int64  `json:"created"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("parse models: %w", err)
	}
	models := make([]Model, 0, len(out.Data))
	for _, m := range out.Data {
		if strings.TrimSpace(m.ID) != "" {
			models = append(models, Model{ID: m.ID, Created: m.Created})
		}
	}
	return models, nil
}

// ---------- 对话 ----------

// ContentPart 多模态消息片段。
type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL 图片地址，支持 https 或 data:image/...;base64,xxx。
type ImageURL struct {
	URL string `json:"url"`
}

// Message 对话消息。Content 为 string（纯文本）或 []ContentPart（多模态）。
type Message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// ChatRequest 一次流式对话请求。
type ChatRequest struct {
	Model     string
	Messages  []Message
	MaxTokens int
	// Thinking："" 表示不下发（用模型默认）；"enabled" / "disabled" 显式开关。
	Thinking string
}

// Usage token 用量。
type Usage struct {
	PromptTokens     int
	CompletionTokens int
}

// Chunk 流式输出片段。
type Chunk struct {
	Content   string
	Reasoning string
	Done      bool
	Usage     *Usage
	Err       error
}

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// ChatStream 发起流式对话。请求失败（HTTP 非 200）会直接返回 error；
// 成功则返回 channel，读完或出错后 channel 关闭。
func (c *Client) ChatStream(ctx context.Context, req ChatRequest) (<-chan Chunk, error) {
	body := map[string]any{
		"model":    req.Model,
		"messages": req.Messages,
		"stream":   true,
		// 让最后一个 chunk 带上 token 用量
		"stream_options": map[string]any{"include_usage": true},
	}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	if req.Thinking != "" {
		body["thinking"] = map[string]string{"type": req.Thinking}
	}

	resp, err := c.do(ctx, http.MethodPost, "/chat/completions", body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		return nil, parseAPIError(resp.StatusCode, raw)
	}

	ch := make(chan Chunk, 32)
	go func() {
		defer close(ch)
		defer resp.Body.Close()

		reader := bufio.NewReaderSize(resp.Body, 64<<10)
		for {
			line, err := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "data:") {
				payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
				if payload == "[DONE]" {
					select {
					case ch <- Chunk{Done: true}:
					case <-ctx.Done():
					}
					return
				}
				if payload != "" {
					var sc streamChunk
					if uerr := json.Unmarshal([]byte(payload), &sc); uerr == nil {
						if sc.Error != nil {
							select {
							case ch <- Chunk{Err: &APIError{Status: http.StatusBadGateway, Code: errorCode(sc.Error.Code), Message: sc.Error.Message}}:
							case <-ctx.Done():
							}
							return
						}
						ck := Chunk{}
						if len(sc.Choices) > 0 {
							ck.Content = sc.Choices[0].Delta.Content
							ck.Reasoning = sc.Choices[0].Delta.ReasoningContent
						}
						if sc.Usage != nil {
							ck.Usage = &Usage{PromptTokens: sc.Usage.PromptTokens, CompletionTokens: sc.Usage.CompletionTokens}
						}
						if ck.Content != "" || ck.Reasoning != "" || ck.Usage != nil {
							select {
							case ch <- ck:
							case <-ctx.Done():
								return
							}
						}
					}
				}
			}
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				if ctx.Err() == nil {
					select {
					case ch <- Chunk{Err: err}:
					case <-ctx.Done():
					}
				}
				return
			}
		}
	}()
	return ch, nil
}

// ---------- 文生图 ----------

// ImageRequest 文生图请求。
type ImageRequest struct {
	Model  string
	Prompt string
	Size   string
}

// ImageResult 文生图结果。智谱返回临时图片 URL（约 24 小时有效），
// 需要再调用 FetchImage 下载后落库。
type ImageResult struct {
	URL string
	B64 string
}

// GenerateImage 调用 /images/generations 生成图片。
func (c *Client) GenerateImage(ctx context.Context, req ImageRequest) ([]ImageResult, error) {
	size := req.Size
	if size == "" {
		size = "1024x1024"
	}
	body := map[string]any{
		"model":  req.Model,
		"prompt": req.Prompt,
		"size":   size,
	}
	resp, err := c.do(ctx, http.MethodPost, "/images/generations", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(resp.StatusCode, raw)
	}
	var out struct {
		Data []struct {
			URL string `json:"url"`
			B64 string `json:"b64_json"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("parse images: %w", err)
	}
	res := make([]ImageResult, 0, len(out.Data))
	for _, d := range out.Data {
		if d.URL != "" || d.B64 != "" {
			res = append(res, ImageResult{URL: d.URL, B64: d.B64})
		}
	}
	if len(res) == 0 {
		return nil, errors.New("bigmodel: empty image result")
	}
	return res, nil
}

// FetchImage 下载上游生成的图片（智谱返回的临时 URL），返回图片内容与 Content-Type。
func (c *Client) FetchImage(ctx context.Context, url string) ([]byte, string, error) {
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return nil, "", fmt.Errorf("bigmodel: invalid image url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", &APIError{Status: resp.StatusCode, Message: "download generated image failed"}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 {
		return nil, "", errors.New("bigmodel: empty image data")
	}
	return data, resp.Header.Get("Content-Type"), nil
}
