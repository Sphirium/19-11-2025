package models

// LinkStatus хранит результат проверки одной ссылки
type LinkStatus struct {
	URL    string `json:"url"`
	Status string `json:"status"` // "available", "unavailable"
	Code   int    `json:"code"`   // HTTP код
}

// TaskResult хранит результаты проверки набора ссылок
type TaskResult struct {
	ID     int          `json:"id"`
	Links  []LinkStatus `json:"links"`
	Status string       `json:"status"` // "processing", "done"
}
