package nilai

import "net/http"

func GetNilaiTahsinV2BySiswaHandler(w http.ResponseWriter, r *http.Request) {
	GetNilaiTahsinBySiswaHandler(w, r)
}

func AutosaveNilaiTahsinDetailV2Handler(w http.ResponseWriter, r *http.Request) {
	AutosaveNilaiTahsinDetailHandler(w, r)
}

func SaveTahsinV2JilidHandler(w http.ResponseWriter, r *http.Request) {
	SaveTahsinJilidHandler(w, r)
}

func SaveCatatanTahsinV2Handler(w http.ResponseWriter, r *http.Request) {
	SaveCatatanTahsinHandler(w, r)
}

func ResetNilaiTahsinV2Handler(w http.ResponseWriter, r *http.Request) {
	ResetNilaiTahsinHandler(w, r)
}
