package main

import (
	"fmt"
	"net/http"
	"urlshortener/package/getLink"
	"urlshortener/package/shorten"
)

var BdUrl = make(map[string]string)

func main() {
	http.HandleFunc("/shorten", shortenCall)
	http.HandleFunc("/check", getLinkCall)
	http.ListenAndServe(":8080", nil)
}

func shortenCall(w http.ResponseWriter, r *http.Request) {
	err, shortLink, _ := shorten.Shorten(w, r, BdUrl)

	if err != "" {
		fmt.Fprint(w, "ошибка: ", err)
	} else if shortLink != "" {
		fmt.Fprint(w, "Вы успешено создали уникальный идификатор, ", shortLink)
	}
}
func getLinkCall(w http.ResponseWriter, r *http.Request) {
	err := getLink.GetLink(w, r, BdUrl)

	if err != nil {
		fmt.Fprint(w, "Ошибка: ", err)
		return
	}
}
