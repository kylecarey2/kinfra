package util

import "strconv"

func NetworkAlias(name, service string) string {
	return name + "-" + strconv.Itoa(len(name)) + "-" + service
}
