// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package api

import (
	"context"
	"net/http"
	"time"
)

func contextTimeout(r *http.Request, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), d)
}
