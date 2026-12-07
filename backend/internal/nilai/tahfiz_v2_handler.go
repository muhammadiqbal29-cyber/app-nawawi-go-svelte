package nilai

import "net/http"

type tahfizDetailV2Payload = tahfizDetailPayload

func SetJuzTahfizV2Handler(w http.ResponseWriter, r *http.Request) {
	SetJuzTahfizHandler(w, r)
}

func GetNilaiTahfizV2BySiswaHandler(w http.ResponseWriter, r *http.Request) {
	GetNilaiTahfizBySiswaHandler(w, r)
}

func SaveSambungAyatTahfizV2Handler(w http.ResponseWriter, r *http.Request) {
	SaveSambungAyatTahfizHandler(w, r)
}

func AutosaveNilaiTahfizDetailV2Handler(w http.ResponseWriter, r *http.Request) {
	AutosaveNilaiTahfizDetailHandler(w, r)
}
