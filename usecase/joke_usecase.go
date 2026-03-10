package usecase

import (
	"go-practice/domain/model"
	"go-practice/domain/repository"
)


type JokeUsecase struct {
    // JokeRepositoryをフィールドに持つ
		// JokeUseCaseという構造体は
		repo repository.JokeRepository

}

// コンストラクタ:インスタンスを作る
func NewJokeUsecase(repo repository.JokeRepository) *JokeUsecase {
    // repoを受け取ってJokeUsecaseを返す
		// インスタンスを作りみたいな感じ
		return &JokeUsecase{repo: repo}
}

// メソッド
// インスタンスに対して呼ぶ
func (u *JokeUsecase) GetJoke() (*model.Joke, error) {
    // repoのFetch()を呼ぶだけ
		// 必要なものは全部 u （JokeUsecaseのインスタンス）が持ってるから。引数入らない
		return u.repo.Fetch()
}