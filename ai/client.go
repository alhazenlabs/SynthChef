package ai

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "net/url"
    "time"
    
    "github.com/ollama/ollama/api"
)

type Client struct {
    client *api.Client
}

func NewClient(host string) *Client {
    // Parse host URL
    hostURL, err := url.Parse(host)
    if err != nil {
        log.Printf("Invalid host URL %s: %v", host, err)
        hostURL, _ = url.Parse("http://localhost:11434")
    }
    
    // FIXED: Create proper HTTP client (NOT nil)
    httpClient := &http.Client{
        Timeout: 120 * time.Second,
    }
    
    // Create Ollama client with proper HTTP client
    ollamaClient := api.NewClient(hostURL, httpClient)
    
    return &Client{client: ollamaClient}
}

func (c *Client) Chat(content string) (string, error) {
    ctx := context.Background()
    
    stream := false
    req := &api.ChatRequest{
        Model:    "llama3.1:8b",
        Messages: []api.Message{
            {
                Role:    "user",
                Content: content,
            },
        },
        Stream: &stream,
    }

    var responseContent string
    
    if err := c.client.Chat(ctx, req, func(resp api.ChatResponse) error {
        // Ollama response is in Message.Content
        if resp.Message.Content != "" {
            responseContent += resp.Message.Content
        }
        return nil
    }); err != nil {
        return "", fmt.Errorf("chat error: %w", err)
    }

    if responseContent == "" {
        return "No response from AI", nil
    }
    
    return responseContent, nil
}
