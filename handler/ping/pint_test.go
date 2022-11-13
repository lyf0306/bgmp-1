package ping

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestMarshal(t *testing.T) {
	type T struct {
		Name string
	}

	tests := []struct {
		name string
	}{
		{
			name: "marshal",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			str := "2"
			var a any
			err := json.Unmarshal([]byte(str), &a)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println(a)
		})
	}
}
