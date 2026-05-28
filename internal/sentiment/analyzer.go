package sentiment

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"

	"google.golang.org/genai"
)

type AIResult struct {
	Score  int    `json:"score"`
	Label  string `json:"label"`
	Reason string `json:"reason"`
}

type Analyzer struct {
	client *genai.Client
}

var model = flag.String("model", "gemini-2.5-flash", "the model name, e.g. gemini-2.5-flash")

func NewAnalyzer(ctx context.Context, apiKey string) (*Analyzer, error) {
	// การสร้าง Client ใน SDK ใหม่ จะใช้โครงสร้าง Config ที่เป็นระเบียบขึ้น
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		return nil, err
	}

	return &Analyzer{client: client}, nil
}

func (a *Analyzer) Close() {}

func (a *Analyzer) AnalyzeText(ctx context.Context, text string) (*AIResult, error) {
	prompt := fmt.Sprintf(`
		Analyze the financial sentiment of this Thai social media text regarding a stock.
		Respond strictly in JSON format matching this schema:
		{
			"score": (integer between 0 and 100, where 0 is extremely panicked/bearish, 50 is neutral, and 100 is extremely bullish/optimistic),
			"label": (string, must be only one of these: "POSITIVE", "NEGATIVE", "NEUTRAL"),
			"reason": (string, brief summary in Thai explaining why you gave this score max 1 sentence)
		}
		
		Text to analyze: "%s"`, text)

	// ใช้โครงสร้างโมเดลยอดนิยม 'gemini-2.5-flash'
	modelName := "gemini-2.5-flash"

	// การเซ็ตค่า ResponseMIMEType เพื่อบังคับผลลัพธ์เป็น JSON จะย้ายมาทำตรงนี้ใน SDK ใหม่
	resp, err := a.client.Models.GenerateContent(ctx, modelName, genai.Text(prompt), &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
	})
	if err != nil {
		return nil, err
	}

	// ใน SDK ใหม่ ข้อความจะดึงออกผ่านฟังก์ชัน .Text() ได้โดยตรง ไม่ต้องวนลูป Parts เองแล้ว!
	jsonText := resp.Text()
	if jsonText == "" {
		return nil, fmt.Errorf("received empty response from Gemini API")
	}

	var result AIResult
	if err := json.Unmarshal([]byte(jsonText), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %v, raw: %s", err, jsonText)
	}

	return &result, nil
}
