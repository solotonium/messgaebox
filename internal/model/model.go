package model

import "time"

type Message struct {
	ID            string    `json:"id" firestore:"-"`
	Body          string    `json:"body" firestore:"body"`
	Tag           string    `json:"tag" firestore:"tag"`
	State         string    `json:"state" firestore:"state"`
	CreatedAt     time.Time `json:"created_at" firestore:"created_at"`
	CreatedBy     string    `json:"created_by" firestore:"created_by"`
	LastUpdatedAt time.Time `json:"last_updated_at,omitzero" firestore:"last_updated_at,omitzero"`
	LastUpdatedBy string    `json:"last_updated_by,omitempty" firestore:"last_updated_by,omitempty"`
}
