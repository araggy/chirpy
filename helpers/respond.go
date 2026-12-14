package helpers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func RespondWithBody(writer http.ResponseWriter, code int) {
	statusText := http.StatusText(code)
	if statusText == "" {
		code = 500
	}
	writer.WriteHeader(code)
	fmt.Sprintf("%s\n", http.StatusText(code))
	writer.Write([]byte(http.StatusText(code)))
}

func RespondWithError(writer http.ResponseWriter, code int, payload any) {
	data, err := json.Marshal(payload)

	if err != nil {
		log.Printf("Error marshalling JSON: %s\n", err)
		writer.WriteHeader(500)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(code)
	writer.Write(data)
	return
}

func RespondWithJSON(writer http.ResponseWriter, code int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s\n", err)
		writer.WriteHeader(500)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(code)
	writer.Write(data)
	return
}
