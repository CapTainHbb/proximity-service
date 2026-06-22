package business

import "gorm.io/gorm"



type Business struct {
	gorm.Model
	Name        string 	
	Description string 	
	Latitude    float64 
	Longitude   float64 
	Address     string 	
	Phone       string 	
	Email       string 
}