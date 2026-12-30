package chat

import "fmt"


func GenerateDirectKey(userA, userB int64) string {
	if userA > userB {
		userA, userB = userB, userA
	}

    return fmt.Sprintf("%d:%d", userA, userB)
}
