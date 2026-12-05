package httpx

import (
	"net/http"
)

type Func[Req, Resp any] func(r *http.Request, req Req) (Resp, error)

type Empty struct{}

func Handle[Req, Resp any](status int, fn Func[Req, Resp]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req Req
		if _, empty := any(req).(Empty); !empty {
			if err := Decode(w, r, &req); err != nil {
				WriteError(w, r, err)
				return
			}
		}

		resp, err := fn(r, req)
		if err != nil {
			WriteError(w, r, err)
			return
		}

		if status == http.StatusNoContent {
			w.WriteHeader(status)
			return
		}
		WriteJSON(w, status, resp)
	}
}
