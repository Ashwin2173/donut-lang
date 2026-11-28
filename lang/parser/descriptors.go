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
	case "void":
		return arrayNotation + "V"
	case "float":
		return arrayNotation + "F"
	case "int":
		return arrayNotation + "I"
	case "bool":
		return arrayNotation + "Z"
	case "string":
		return arrayNotation + "Ljava/lang/String;"
	default:
		return fmt.Sprintf("%sL%s;", arrayNotation, rawType)
	}
}
