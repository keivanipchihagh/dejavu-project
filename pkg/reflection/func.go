package reflection

import (
	"runtime"
	"strings"
)

func GetCallerFuncName(depth int) string {
	pc, _, _, _ := runtime.Caller(1 + depth)
	strs := strings.Split(runtime.FuncForPC(pc).Name(), ".")
	return strs[len(strs)-1]
}
