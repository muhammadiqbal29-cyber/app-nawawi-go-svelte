package nilai

import "net/http"

func GetNilaiTasmiV2MasalHandler(w http.ResponseWriter, r *http.Request) {
	GetNilaiTasmiMasalHandler(w, r)
}
