package ae

import "fmt"

var magMemo map[string]float64

func magBind(db float64) {
	key := fmt.Sprintf("%g", db)
	magMemo[key] = db
}
