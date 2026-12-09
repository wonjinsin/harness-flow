package httpresponse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	appLog "example.com/architecture-handbook/internal/pkg/logger"
)

type Body struct {
	Message string `json:"message"`
	Result  any    `json:"result"`
}

type StandardResponse struct {
	TransactionID string `json:"transaction_id"`
	ResponseCode  string `json:"response_code"`
	Body
}

func Respond(w http.ResponseWriter, r *http.Request, status int, body Body) {
	id := appLog.TransactionID(r.Context())
	envelope := StandardResponse{
		TransactionID: id, ResponseCode: fmt.Sprintf("%04d", status), Body: body,
	}
	data, err := json.Marshal(envelope)
	if err != nil {
		appLog.FromContext(r.Context()).Error("response encoding failed", "error_type", fmt.Sprintf("%T", err))
		status = http.StatusInternalServerError
		data = []byte(`{"transaction_id":` + strconv.Quote(id) +
			`,"response_code":"0500","message":"Internal server error","result":null}`)
		w.Header().Del("Location")
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := w.Write(data); err != nil {
		appLog.FromContext(r.Context()).Debug("response delivery failed", "error_type", fmt.Sprintf("%T", err))
	}
}
