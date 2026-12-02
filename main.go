package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type MessageBody struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

func writeJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func messageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		writeJson(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "Method not accepted",
		})
		return
	}

	defer r.Body.Close()

	var messageBody MessageBody
	decoded := json.NewDecoder(r.Body)
	err := decoded.Decode(&messageBody)

	if err != nil {
		writeJson(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "JSON Decode fail",
		})
		return
	}

entry := fmt.Sprintf(
		"Name: %s\nEmail: %s\nMessage: %s\n--------------------\n",
		messageBody.Name,
		messageBody.Email,
		messageBody.Message,
	)

	f, err := os.OpenFile("messages.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": "Failed to save message",
		})
		return
	}
	defer f.Close()

	if _, err := f.WriteString(entry); err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": "Failed to save message",
		})
		return
	}

	writeJson(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": "Message saved successful",
	})

	fmt.Println("Name:", messageBody.Name)
	fmt.Println("Email:", messageBody.Email)
	fmt.Println("Message:", messageBody.Message)

}
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func main() {

	http.HandleFunc("/send-message", messageHandler)
	http.HandleFunc("/", healthHandler)
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	if err := http.ListenAndServe(":"+port, nil); err != nil {

	}

}
