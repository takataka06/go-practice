package jokeapi

import (
	"go-practice/domain/model"
	"net/http"
	"encoding/json"
)
type JsonAPIResponse struct {
	Category string `json:"category"`
	Type     string `json:"type"`
	Setup    string `json:"setup"`
	Delivery string `json:"delivery"`
}

// HTTPリクエストを実際に送る実行役の構造体。今回はフィールド不要だから空でいい。
// APIを叩く実行やく　持つべきデータがない。状態を持たない。
type JokeClient struct{}

// JokeClientにFetch()を生やす
// → 自動的にJokeRepositoryを満たす
func (c *JokeClient) Fetch() (*model.Joke, error) {
	// ここでHTTP GETする
	// https://v2.jokeapi.dev/joke/Any
	resp, err := http.Get("https://v2.jokeapi.dev/joke/Any")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// JSONをGoの構造体に変換する
	var apiResp JsonAPIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}

	// Joke構造体に変換して返す
	joke := &model.Joke{
    Category: apiResp.Category,
		Type:     apiResp.Type,
		Setup:  apiResp.Setup,
		Delivery: apiResp.Delivery,
	}
	return joke, nil
}