package chat

import (
	"context"
	"fmt"
)

type ChatService struct {
	repo *ChatRepository
}

func NewChatService(repo *ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func GenerateDirectKey(userA, userB int64) string {
	if userA > userB {
		userA, userB = userB, userA
	}

	return fmt.Sprintf("%d:%d", userA, userB)
}

func (s *ChatService) SearchUserByUsername(ctx context.Context, search string) ([]FoundUser, error) {
	return s.repo.SearchUserFromDB(ctx, search)
}
