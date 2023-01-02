package db

import (
	"fmt"
	"hash/fnv"
)

func IdGen(domain, recType string) uint {
	h := fnv.New32a()
	s := fmt.Sprintf("%s:%s", domain, recType)
	_, _ = h.Write([]byte(s))
	return uint(h.Sum32())
}
