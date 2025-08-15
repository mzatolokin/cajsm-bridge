package output

import (
	"encoding/json"
	"fmt"
)

// Print already mapped payload (list of objects).
func PrintJSON(payload []map[string]any) error {
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}
