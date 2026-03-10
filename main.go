package main

import (
    "net/http"
		"go-practice/infrastructure/jokeapi"
		"go-practice/usecase"
		"go-practice/handler"
)

func main() {
    // 1. 各層のインスタンスを作る
    client  := &jokeapi.JokeClient{}
    usecase := usecase.NewJokeUsecase(client)
    handler := handler.NewJokeHandler(usecase)

    // 2. ルーティング
    http.HandleFunc("/joke", handler.GetJoke)

    // 3. サーバー起動
    http.ListenAndServe(":8080", nil)
}