package ae

import "fmt"

func flattenAeErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("ae input rejected")
}
