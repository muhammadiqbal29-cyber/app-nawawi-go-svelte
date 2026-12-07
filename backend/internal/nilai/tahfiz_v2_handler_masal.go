package nilai

import "net/http"

func GetNilaiTahfizV2MasalHandler(w http.ResponseWriter, r *http.Request) {
	GetNilaiTahfizMasalHandler(w, r)
}
