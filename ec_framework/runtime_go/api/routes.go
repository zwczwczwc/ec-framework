package api

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	submitIngress http.HandlerFunc,
	queryIngress http.HandlerFunc,
	supplementalIngress http.HandlerFunc,
	resultIngress http.HandlerFunc,
	cancelIngress http.HandlerFunc,
) {
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/ingress", submitIngress)
	mux.HandleFunc("/ingress/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case len(r.URL.Path) >= len("/ingress/") && r.Method == http.MethodPost && r.URL.Path[len(r.URL.Path)-len("/supplemental"):] == "/supplemental":
			supplementalIngress(w, r)
		case len(r.URL.Path) >= len("/ingress/") && r.Method == http.MethodPost && r.URL.Path[len(r.URL.Path)-len("/result"):] == "/result":
			resultIngress(w, r)
		case len(r.URL.Path) >= len("/ingress/") && r.Method == http.MethodPost && r.URL.Path[len(r.URL.Path)-len("/cancel"):] == "/cancel":
			cancelIngress(w, r)
		default:
			queryIngress(w, r)
		}
	})
}
