package main

import "encoding/json"

func ConvertToJSON(v interface{}) string {
	res, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return ""
	}

	return string(res)
}
