package parser

import (
	"fmt"
	"strings"
)

func parseType(rawType string, arrayDepth int) string {
	arrayNotation := ""
	if arrayDepth > 0 {
		arrayNotation = strings.Repeat("[", arrayDepth)
	}
	switch rawType {
	case StringVoid:
		return arrayNotation + "V"
	case StringFloat:
		return arrayNotation + "F"
	case StringInt:
		return arrayNotation + "I"
	case StringBoolean:
		return arrayNotation + "Z"
	case StringString:
		return arrayNotation + "Ljava/lang/String;"
	default:
		return fmt.Sprintf("%sL%s;", arrayNotation, rawType)
	}
}
