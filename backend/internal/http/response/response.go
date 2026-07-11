package response

// Standart API response formatı (SPEC §3.5): { success, data, message }.
type Envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}
