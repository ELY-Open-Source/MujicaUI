package messaging

import (
	"fmt"
	"time"
)

func mailTestItems(n int) []MailItem {
	at := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	out := make([]MailItem, n)
	for i := range out {
		out[i] = MailItem{ID: fmt.Sprint("m", i), From: fmt.Sprint("Sender ", i), Subject: fmt.Sprint("Subject ", i),
			Snippet: "A short preview", Time: at, Unread: i%2 == 0, Starred: i == 1, Attachments: i % 3}
	}
	return out
}
