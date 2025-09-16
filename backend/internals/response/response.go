package response

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Status string      `json:"status"`
	Error  *string     `json:"error"`
	Data   interface{} `json:"data"`
}

func Success(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	response := APIResponse{
		Status: "success",
		Error:  nil,
		Data:   data,
	}
	
	json.NewEncoder(w).Encode(response)
}

func Error(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := APIResponse{
		Status: "error",
		Error:  &message,
		Data:   nil,
	}
	
	json.NewEncoder(w).Encode(response)
}

func Created(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	
	response := APIResponse{
		Status: "success",
		Error:  nil,
		Data:   data,
	}
	
	json.NewEncoder(w).Encode(response)
}