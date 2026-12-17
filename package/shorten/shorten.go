package shorten

import (
	"math/rand"
	"net/http"
)

func Shorten(w http.ResponseWriter, r *http.Request, bd map[string]string) (string, string, string) {
	url := r.URL.Query().Get("url")
	result := getKey()
	_, isOk := bd[url]
	if len(bd) == 0 {
		bd[url] = result
		return "", result, url
	}
	for _, value := range bd {
		for {
			if result == value {
				result = getKey()
			} else {
				break
			}
		}
		if isOk == true {
			return "ошибка", "", ""
		} else {
			continue
		}
	}
	bd[url] = result
	return "", result, url
}

func getKey() string {
	alphabet := "abcdefghijklmnopqrstuvwxyz"
	letters := string(alphabet[rand.Intn(len(alphabet))])
	for i := 0; i < 5; i++ {
		letter := string(alphabet[rand.Intn(len(alphabet))])
		letters += letter
	}
	return letters
}
