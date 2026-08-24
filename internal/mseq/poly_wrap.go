package mseq

import "fmt"

func flattenPolyErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("poly rejected")
}
