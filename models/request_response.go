package models

// URLRequest represents the incoming JSON body
type URLRequest struct {
	URL       string `json:"url" example:"https://BYFOOD.com/food-EXPeriences?query=abc/"`
	Operation string `json:"operation" example:"all" enums:"redirection,canonical,all"`
}

// URLResponse represents the outgoing JSON body
type URLResponse struct {
	ProcessedURL string `json:"processed_url" example:"https://www.byfood.com/food-experiences"`
}
