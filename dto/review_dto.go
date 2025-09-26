package dto

type ReviewResponse struct {
	Score   uint   `json:"score"`
	Comment string `json:"comment"`
}
