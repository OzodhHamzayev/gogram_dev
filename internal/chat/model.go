package chat

type UserChat struct {
	ID          string `json:"id"`
	Person      Person `json:"person"`
	LastMessage string `json:"lastMessage"`
	UnreadCount int    `json:"unreadCount"`
}

type Message struct {
	ID     string `json:"id"`
	ChatID string `json:"chatId"`
	Text   string `json:"text"`
}

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type FoundUser struct {
	ID       int64  `json:"id,string"`
	Name     string `json:"name"`
	Username string `json:"username"`
}
