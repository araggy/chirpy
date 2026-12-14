package helpers

import (
	"strings"
)

func CensorProfane(body string) string {
	profaneWords := [3]string{"kerfuffle", "sharbert", "fornax"}
	bodySplit := strings.Split(body, " ")

	for i, word := range bodySplit {
		for _, profaneWord := range profaneWords {
			if strings.ToLower(word) == profaneWord {
				bodySplit[i] = "****"
			}
		}
	}

	result := strings.Join(bodySplit, " ")
	return result
}
