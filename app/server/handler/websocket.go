package handler

import (
	"distributedwebsocket/app/message"
	"log/slog"
	"net/http"
	"sync"

	"github.com/gobwas/ws"
)

func HandleWs(w http.ResponseWriter, r *http.Request) {
	conn, _, _, err := ws.UpgradeHTTP(r, w)
	if err != nil {
		slog.Error(err.Error())
		return
	}
	defer conn.Close()

	wg := r.Context().Value("wg").(*sync.WaitGroup)
	wg.Add(1)

	message.HandleWsConnection(r.Context(), conn)
}
