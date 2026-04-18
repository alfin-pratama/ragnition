package helper

import (
	"encoding/json"
	"fmt"
)

func ObjectToObject(in any, out any) {
	dataByte, _ := json.Marshal(in)
	_ = json.Unmarshal(dataByte, &out)
}

func ToPgVector(vec []float32) string {
	str := "["
	for i, v := range vec {
		if i > 0 {
			str += ","
		}
		str += fmt.Sprintf("%f", v)
	}
	str += "]"
	return str
}
