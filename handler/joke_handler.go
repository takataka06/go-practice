package handler

import (
		"encoding/json"
		"go-practice/usecase"
		"net/http"
)

type JokeHandler struct {
    usecase *usecase.JokeUsecase
}

func NewJokeHandler(usecase *usecase.JokeUsecase) *JokeHandler {
    // usecaseと同じパターン！
		return &JokeHandler{usecase: usecase}
}

func (h *JokeHandler) GetJoke(w http.ResponseWriter, r *http.Request) {
    joke, err := h.usecase.GetJoke()
    if err != nil {
        // エラーの場合500を返す
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    // JSONで返す
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(joke)
}