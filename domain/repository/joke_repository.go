package repository

import "go-practice/domain/model"

type JokeRepository interface {
	Fetch() (*model.Joke, error)
}