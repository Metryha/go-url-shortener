package getLink

import (
	"errors"
	"net/http"
)

func GetLink(w http.ResponseWriter, r *http.Request, bd map[string]string) error {
	shortenLink := r.URL.Query().Get("id")
	if shortenLink != "" {
		for value, key := range bd {
			if key == shortenLink {
				http.Redirect(w, r, value, http.StatusFound)
				return nil
			}
		}
	} else {
		return errors.New("Ошибка")
	}
	return errors.New("Идентификатор не найден")
}
