package models

import "time"

const (
	// NotificationNewData is delivered as soon as a matching outage is found.
	NotificationNewData = "دیتای جدید"
	// NotificationUpcoming is scheduled shortly before an outage starts.
	NotificationUpcoming = "به زودی"
	// NotificationRemoved is delivered when a previously announced outage
	// disappears from the upstream data before it starts.
	NotificationRemoved = "حذف شده"
)

type Notification struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// Foreign keys to Listener and Event
	ListenerID uint `gorm:"not null;index" json:"listener_id"`
	EventID    uint `gorm:"not null;index" json:"event_id"`

	// Notification payload
	Message string `gorm:"type:text;not null" json:"message"`

	// When the notification was sent
	SentAt time.Time `gorm:"not null" json:"sent_at"`

	// GORM auto-managed timestamp
	CreatedAt time.Time `json:"created_at"`

	// Relationships (preloaded on retrieval)
	Listener *Listener `gorm:"foreignKey:ListenerID;constraint:OnDelete:CASCADE" json:"listener,omitempty"`
	Event    *Event    `gorm:"foreignKey:EventID;constraint:OnDelete:CASCADE" json:"event,omitempty"`

	// Batch holds sibling events merged into this notification because they
	// share the same start time. Not persisted; only populated for
	// NotificationNewData messages, where Event is the first batch member.
	Batch []Event `gorm:"-" json:"-"`
}
