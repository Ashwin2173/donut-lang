package compiler

import (
	"fmt"
	"strings"

	"donut/lang/parser"
)

func parseType(rawType string, arrayDepth uint) string {
	arrayNotation := ""
	if arrayDepth > 0 {
		arrayNotation = strings.Repeat("[", int(arrayDepth))
	}
	switch rawType {
	case parser.StringVoid:
		return arrayNotation + "V"
	case parser.StringFloat:
		return arrayNotation + "F"
	case parser.StringInt:
		return arrayNotation + "I"
	case parser.StringBoolean:
		return arrayNotation + "Z"
	case parser.StringString:
		return arrayNotation + "Ljava/lang/String;"
	default:
		return fmt.Sprintf("%sL%s;", arrayNotation, rawType)
	}
}

func getFunctionDescriptor(function *parser.FunctionStatement) string {
	returnType := function.ReturnType
	parsedReturnType := parseType(returnType.Type, returnType.ArrayDepth)
	parsedArgs := []string{}
	for _, arg := range function.Arguments {
		parsedArgs = append(parsedArgs, parseType(arg.Type.Type, arg.Type.ArrayDepth))
	}
	return fmt.Sprintf("(%s)%s", strings.Join(parsedArgs, ""), parsedReturnType)
}
