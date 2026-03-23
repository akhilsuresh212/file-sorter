package sorter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"file-sorter/internal/config"
)

func contains(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func getMediaFiles(targetDir string) ([]string, error) {
	// get all the files with selected extensions

	mediaExtensions := []string{".mp4", ".mov", ".avi", ".mkv", ".flv", ".wmv", ".webm", ".mpeg", ".mpg", ".m4v"}

	files, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, err
	}

	var mediaFiles []string

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		extension := strings.ToLower(filepath.Ext(file.Name()))
		if !contains(mediaExtensions, extension) {
			continue
		}
		mediaFiles = append(mediaFiles, file.Name())
	}

	return mediaFiles, nil
}

type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiRequest struct {
	Model       string          `json:"model"`
	Messages    []openaiMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
}

type openaiResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func generateMediaFiles(files []string) (*config.Config, error) {
	// sent the file name as an array into open API and generate a custom configurations for each file
	// ask chatGPT to use follow the configuration structure we are using for file sorter
	// openAI API is defined in .env file as OPENAI_API_KEY

	if len(files) == 0 {
		return &config.Config{}, nil
	}

	content, err := os.ReadFile(".env")
	if err == nil {
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				os.Setenv(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
			}
		}
	}

	apiKey := os.Getenv("OPEN_AI_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}

	if apiKey == "" {
		return nil, fmt.Errorf("OPEN_AI_API_KEY environment variable is not set")
	}

	prompt := fmt.Sprintf("Here is a list of media file names:\n%s\n\nPlease categorize them into logical directories (e.g., 'Movies', 'TV Shows', 'Tutorials', 'Music Videos', etc.) based on their names.\nReturn the result using the following JSON structure exactly. Do not include markdown code blocks or any other explanation, just the raw JSON:\n{\n  \"sortOptions\": [\n    {\n      \"directory\": \"DirectoryName\",\n      \"include\": {\n        \"filename\": [\"Exact File Name 1\", \"Exact File Name 2\"]\n      }\n    }\n  ]\n}\nEach file must be placed into exactly one directory's filename array. Use the exact file name provided.", strings.Join(files, "\n"))

	reqBody := openaiRequest{
		Model:       "gpt-4o",
		Temperature: 0.1,
		Messages: []openaiMessage{
			{Role: "system", Content: "You are a helpful assistant that categorizes files into directories returning exactly valid JSON strings."},
			{Role: "user", Content: prompt},
		},
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(reqBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call OpenAI API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenAI API error: status %d: %s", resp.StatusCode, string(body))
	}

	var aiResp openaiResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if len(aiResp.Choices) == 0 {
		return nil, fmt.Errorf("OpenAI API returned no choices")
	}

	fmt.Println("OpenAI API response:", aiResp)

	jsonStr := aiResp.Choices[0].Message.Content
	jsonStr = strings.TrimSpace(jsonStr)
	if strings.HasPrefix(jsonStr, "```json") {
		jsonStr = strings.TrimPrefix(jsonStr, "```json")
		jsonStr = strings.TrimSuffix(jsonStr, "```")
	} else if strings.HasPrefix(jsonStr, "```") {
		jsonStr = strings.TrimPrefix(jsonStr, "```")
		jsonStr = strings.TrimSuffix(jsonStr, "```")
	}

	var generatedConfig config.Config
	if err := json.Unmarshal([]byte(jsonStr), &generatedConfig); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAI JSON response: %v\nJSON: %s", err, jsonStr)
	}

	fmt.Println("Generated configuration:", generatedConfig)

	return &generatedConfig, nil
}

func SortMediaFiles(targetDir string, dryRun bool) error {
	files, err := getMediaFiles(targetDir)
	if err != nil {
		return err
	}

	if dryRun {
		return nil
	}

	mediaConfigurations, err := generateMediaFiles(files)
	if err != nil {
		return err
	}

	// get the custom configuration from @generateMediaFiles and use that to copy files
	// use @SortFiles to copy files

	return SortFiles(mediaConfigurations, targetDir, true)
}
