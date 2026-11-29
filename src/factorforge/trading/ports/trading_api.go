// free signals: https://194-242-56-10.sslip.io/m/gh
package ports

import (
	"context"
	"encoding/json"
)

type TradingAPI interface {
	Call(context.Context, string, string, map[string][]string, any) (json.RawMessage, error)
}
