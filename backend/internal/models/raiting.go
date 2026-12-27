package models

import "time"

type Raiting struct {
	Id         string    `json:"id"`
	ReceivedId string    `json:"received_id"`
	SentId     string    `json:"sent_id"`
	LastRait   float32   `json:"last_raiting"`
	NewRait    float32   `json:"new_raiting"`
	SkillID    string    `json:"skill_id"`
	Addition   string    `json:"addition"`
	CreatedAt  time.Time `json:"created_at"`
}
type LogicRaitRequest struct {
	ReceivedId string `json:"received_id"`
	SentId     string `json:"sent_id"`
	Mark       int    `json:"mark"`
	Addition   string `json:"addition"`
	SkillID    string `json:"skill_id"`
}

type RaitRequest struct {
	ReceivedId string `json:"received_id"`
	Addition   string `json:"addition"`
	Mark       int    `json:"mark"`
	SkillID    string `json:"skill_id"`
}

type UpdateRaitRequest struct {
	ReceivedId string `json:"received_id"`
	Addition   string `json:"addition"`
	Mark       int    `json:"mark"`
	SkillID    string `json:"skill_id"`
}
