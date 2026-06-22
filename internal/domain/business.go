package domain

type Business struct {
	ID          uint    
	Name        string  
	Description string 
	Latitude    float64 
	Longitude   float64 
	Address     string  
	Phone       string  
	Email       string  
}

type BusinessWithDistance struct {
	ID             uint    
	DistanceMeters float64 
}