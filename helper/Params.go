package helper

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// GetIDParam extracts uint ID from URL path
func GetIDParam(r *http.Request) uint {
	idStr := mux.Vars(r)["id"]
	id, _ := strconv.ParseUint(idStr, 10, 64)
	return uint(id)
}
