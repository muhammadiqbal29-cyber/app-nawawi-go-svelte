package nilai

import "net/http"

type tasmiDetailV2Payload = tasmiDetailPayload

func SetJuzTasmiV2Handler(w http.ResponseWriter, r *http.Request) {
	SetJuzTasmiHandler(w, r)
}

func GetNilaiTasmiV2BySiswaHandler(w http.ResponseWriter, r *http.Request) {
	GetNilaiTasmiBySiswaHandler(w, r)
}

func AutosaveNilaiTasmiDetailV2Handler(w http.ResponseWriter, r *http.Request) {
	AutosaveNilaiTasmiDetailHandler(w, r)
}
