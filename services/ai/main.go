package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type AiAssistane struct {
	Provider string
	APIKEY   string
	BaseUrl  string
}

type GeminiResponse struct {
	Candidates []GeminiResponseCandidates `json:"candidates"`
}

type Part struct {
	Text string `json:"text"`
}

type GeminiResponseCandidates struct {
	Content Content `json:"content"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

func (a *AiAssistane) SendRequest() {
	value := map[string]any{
		"contents": []any{
			map[string]any{
				"parts": []map[string]any{
					{
						"text": "Explain how AI works in a few words",
					},
				},
			},
		},
	}

	body, _ := json.Marshal(value)
	url := fmt.Sprintf("%s?key=%s", a.BaseUrl, a.APIKEY)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		log.Println(err.Error())
		return
	}
	client := http.Client{}
	response, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	var responseData GeminiResponse
	err = json.NewDecoder(response.Body).Decode(&responseData)
	if err != nil {
		panic(err)
	}

	log.Println(responseData.Candidates)
}
