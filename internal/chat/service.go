package chat

import (
	"context"
	"errors"
	"fmt"
	"gogram/internal/models"
)

var ErrSelfChat = errors.New("cannot chat with yourself")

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

func (s *ChatService) OpenPrivateChat(ctx context.Context, userA, userB int64) (chatID int64, created bool, err error) {
	if userA == userB {
		return 0, false, ErrSelfChat
	}
	exists, err := s.repo.UserExists(ctx, userB)
	if err != nil {
		return 0, false, err
	}

	if !exists {
		return 0, false, models.ErrNotFound
	}

	directKey := GenerateDirectKey(userA, userB)

	chatID, err = s.repo.GetPrivateChat(ctx, directKey)
	if !errors.Is(err, models.ErrNotFound) {
		return chatID, false, err
	}

	chatID, err = s.repo.CreateDirectChat(ctx, userA, userB, directKey)
	if errors.Is(err, models.ErrNotFound) {
		chatID, err := s.repo.GetPrivateChat(ctx, directKey)
		return chatID, false, err
	}

	if err != nil {
		return 0, false, err
	}
	return chatID, true, nil

}
