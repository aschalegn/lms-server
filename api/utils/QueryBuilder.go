package utils

import (
	"fmt"
	"strings"
)

func CreateDynamicQuery(query string, params ...interface{}) string {
	query = strings.Replace(query, "?", "%v", -1)
	return fmt.Sprintf(query, params...)
}
