package domain


type Business struct {
	ID          uint 	`json:"id"`
	Name        string 	`json:"name"`
	Description string 	`json:"description"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Address     string 	`json:"address"`
	Phone       string 	`json:"phone"`
	Email       string 	`json:"email"`
}