package domain

import "time"

// Item is the core domain entity. The domain layer has no dependencies
// on frameworks, databases, or delivery mechanisms.
type Item struct {
	ID        string
	Name      string
	CreatedAt time.Time
}
