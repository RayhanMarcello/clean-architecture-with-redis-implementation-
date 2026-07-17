package pkg

import (
	"encoding/json"
	"net/http"
)

func BindJson(r *http.Request, dest any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dest)
}
