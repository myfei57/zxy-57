package console

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

func decodeBody(w http.ResponseWriter, req *http.Request, target any) bool {
	decoder := json.NewDecoder(req.Body)
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return false
	}
	return true
}

func (s *Server) remainingByCar(buildingID string) map[string]int {
	out := map[string]int{}
	for _, cab := range s.cabins(buildingID) {
		out[cab.ID] = s.app.Quota.Remaining(cab.ID, buildingID)
	}
	return out
}
