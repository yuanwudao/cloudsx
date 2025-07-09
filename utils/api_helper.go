package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	BaseURL      = "https://api.wqitong.com"
	Timeout      = 10 * time.Second
	ContentType  = "application/json"
	UserAgent    = "Go-CloudsX-Client/1.0"
)

// API响应结构
type APIResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// APIClient API客户端
type APIClient struct {
	baseURL    string
	client     *http.Client
	headers    map[string]string
	debug      bool
}

// NewApiClient 创建新的API客户端
func NewApiClient() *APIClient {
	return &APIClient{
		baseURL: BaseURL,
		client: &http.Client{
			Timeout: Timeout,
		},
		headers: make(map[string]string),
		debug:   false,
	}
}

// SetBaseURL 设置基础URL
func (c *APIClient) SetBaseURL(url string) *APIClient {
	c.baseURL = url
	return c
}

// SetTimeout 设置请求超时时间
func (c *APIClient) SetTimeout(timeout time.Duration) *APIClient {
	c.client.Timeout = timeout
	return c
}

// SetHeader 添加请求头
func (c *APIClient) SetHeader(key, value string) *APIClient {
	c.headers[key] = value
	return c
}

// SetDebug 设置调试模式
func (c *APIClient) SetDebug(debug bool) *APIClient {
	c.debug = debug
	return c
}

// PostJSON 发送JSON格式的POST请求
func (c *APIClient) PostJSON(route string, params interface{}) (*APIResponse, error) {
	// 构建完整URL
	url := fmt.Sprintf("%s%s", c.baseURL, route)
	
	// 序列化请求参数
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("序列化请求参数失败: %v", err)
	}
	
	if c.debug {
		fmt.Printf("请求URL: %s\n", url)
		fmt.Printf("请求参数: %s\n", string(jsonData))
	}
	
	// 创建请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	
	// 设置请求头
	req.Header.Set("Content-Type", ContentType)
	req.Header.Set("User-Agent", UserAgent)
	
	// 添加自定义请求头
	for key, value := range c.headers {
		req.Header.Set(key, value)
	}
	
	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()
	
	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %v", err)
	}
	
	if c.debug {
		fmt.Printf("响应状态码: %d\n", resp.StatusCode)
		fmt.Printf("响应内容: %s\n", string(body))
	}
	
	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP请求失败，状态码: %d，响应: %s", resp.StatusCode, string(body))
	}
	
	// 解析JSON响应
	var apiResp APIResponse
	err = json.Unmarshal(body, &apiResp)
	if err != nil {
		return nil, fmt.Errorf("解析响应JSON失败: %v，响应内容: %s", err, string(body))
	}
	
	return &apiResp, nil
}