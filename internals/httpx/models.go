package httpx

type ErrorResponse struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
}

type GenericResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data"`
}
