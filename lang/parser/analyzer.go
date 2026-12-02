package parser

import (
	"fmt"
	"slices"

	"donut/lang"
)

type SemanticType struct {
	Type       TypeId
	ArrayDepth uint
}

var TypeDefault = SemanticType{TypeUnknown, 0}

type Context struct {
	variableStack      []map[string]*Variable
	functionPointer    *FunctionStatement
	functionReturnType SemanticType
}

func NewContext(function *FunctionStatement) *Context {
	return &Context{
		variableStack:   make([]map[string]*Variable, 0),
		functionPointer: function,
	}
}

type Analyzer struct {
	filePath     string
	program      Program
	functions    map[string][]string
	context      *Context
	typeRegister map[string]TypeId
}

func NewAnalyzer(filePath string, program Program) *Analyzer {
	return &Analyzer{
		filePath:  filePath,
		program:   program,
		functions: make(map[string][]string),
		typeRegister: map[string]TypeId{
			StringVoid:    TypeVoid,
			StringInt:     TypeInt,
			StringFloat:   TypeFloat,
			StringBoolean: TypeBoolean,
			StringString:  TypeString,
		},
	}
}

func (a *Analyzer) Analyze() error {
	for index := range a.program.Functions {
		fnStmt := &a.program.Functions[index]
		if err := a.initFunctionAnalyzer(fnStmt); err != nil {
			return err
		}
		if err := a.handleStatement(&fnStmt.Body); err != nil {
			return err
		}
	}
	return nil
}

func (a *Analyzer) initFunctionAnalyzer(fnStmt *FunctionStatement) error {
	a.context = NewContext(fnStmt)
	if err := a.validateFnArgs(fnStmt); err != nil {
		return err
	}
	returnType := a.context.functionPointer.ReturnType
	if expectedType, exists := a.typeRegister[returnType.Type]; exists {
		a.context.functionReturnType = SemanticType{expectedType, uint(returnType.ArrayDepth)}
		return nil
	}
	return a.fail(
		fmt.Sprintf("Unknown return Type '%s' for function '%s'", fnStmt.ReturnType.Type, fnStmt.Name),
		fnStmt.Line,
	)
}

func (a *Analyzer) validateFnArgs(fnStmt *FunctionStatement) error {
	duplicates := make(map[string]struct{})
	for _, arg := range fnStmt.Arguments {
		name := arg.Name.Name
		line := arg.Name.line
		if _, exists := duplicates[name]; exists {
			message := fmt.Sprintf("Reused argument name '%s' in function '%s'", name, fnStmt.Name)
			return a.fail(message, line)
		}
		duplicates[name] = struct{}{}
		if _, exists := a.typeRegister[arg.Type.Type]; !exists {
			return a.fail(fmt.Sprintf("Invalid Argument type for '%s' Argument", name), line)
		}
	}
	return nil
}

func (a *Analyzer) handleStatement(stmt Statement) error {
	var err error = nil
	switch stmt := stmt.(type) {
	case *ExpressionStatement:
		_, err = a.handleExpression(stmt.Expression)
	case *BlockStatement:
		err = a.handleBlockstmt(stmt)
	case *WhileStatement:
		err = a.handleWhileStmt(stmt)
	case *ReturnStatement:
		err = a.handleReturnStmt(stmt)
	case *IfStatement:
		err = a.handleIfStmt(stmt)
	case *PrintStatement:
		// test
		var t SemanticType
		t, err = a.handleExpression(stmt.Expression)
		switch t.Type {
		case TypeInt:
			stmt.ResolvedArgs = "(I)V"
		case TypeFloat:
			stmt.ResolvedArgs = "(F)V"
		case TypeBoolean:
			stmt.ResolvedArgs = "(Z)V"
		case TypeString:
			stmt.ResolvedArgs = "(Ljava/lang/String;)V"
		default:
			stmt.ResolvedArgs = "(Ljava/lang/Object;)V"
		}
	default:
		fmt.Printf("DEV-INFO: Skipped %T Type for typechecking\n", stmt)
	}
	return err
}

func (a *Analyzer) handleBlockstmt(stmt *BlockStatement) error {
	a.context.variableStack = append(a.context.variableStack, make(map[string]*Variable))
	for _, stmt := range stmt.Body {
		if err := a.handleStatement(stmt); err != nil {
			return err
		}
	}
	a.context.variableStack = a.context.variableStack[:len(a.context.variableStack)-1]
	return nil
}

func (a *Analyzer) handleReturnStmt(stmt *ReturnStatement) error {
	exprType, err := a.handleExpression(stmt.Expression)
	if err != nil {
		return err
	}
	stmt.ReturnType = exprType
	fnReturnType := a.context.functionReturnType
	if exprType.Type != fnReturnType.Type || exprType.ArrayDepth != fnReturnType.ArrayDepth {
		return a.fail("Incompatible return type value", stmt.line)
	}
	return nil
}

func (a *Analyzer) handleIfStmt(stmt *IfStatement) error {
	exprType, err := a.handleExpression(stmt.Test)
	if err != nil {
		return err
	}
	if exprType.Type != TypeBoolean || exprType.ArrayDepth != 0 {
		return a.fail("Required a boolean test expression for the if statement", stmt.line)
	}
	err = a.handleStatement(stmt.Consequent)
	if err != nil {
		return err
	}
	if stmt.Alternate != nil {
		return a.handleStatement(stmt.Alternate)
	}
	return nil
}

func (a *Analyzer) handleWhileStmt(stmt *WhileStatement) error {
	exprType, err := a.handleExpression(stmt.Test)
	if err != nil {
		return err
	}
	if exprType.Type != TypeBoolean || exprType.ArrayDepth != 0 {
		return a.fail("Required a boolean test expression for the while loop", stmt.line)
	}
	return a.handleStatement(stmt.Body)
}

func (a *Analyzer) handleExpression(expr Expression) (SemanticType, error) {
	switch expr := expr.(type) {
	case *IntegerLiteral:
		return SemanticType{TypeInt, 0}, nil
	case *FloatLiteral:
		return SemanticType{TypeFloat, 0}, nil
	case *StringLiteral:
		return SemanticType{TypeString, 0}, nil
	case *BooleanLiteral:
		return SemanticType{TypeBoolean, 0}, nil
	case *NullLiteral:
		return SemanticType{TypeVoid, 0}, nil
	case *UnaryExpression:
		return a.handleUnaryExpression(expr)
	case *BinaryExpression:
		return a.handleBinaryExpression(expr)
	case *AssignmentExpression:
		return a.handleAssignmentExpression(expr)
	case *Identifier:
		return a.getIdentifier(expr)
	default:
		panic(fmt.Sprintf("Unhandled Expression Type: %T", expr))
	}
}

func (a *Analyzer) handleAssignmentExpression(expr *AssignmentExpression) (SemanticType, error) {
	rightType, err := a.handleExpression(expr.Right)
	if err != nil {
		return TypeDefault, err
	}
	switch expr.Left.(type) {
	case *Identifier:
		return a.handleVariableAssignment(expr, rightType)
	default:
		panic(fmt.Sprintf("Unhandled Assignment Type: %T", expr.Left))
	}
}

func (a *Analyzer) handleVariableAssignment(expr *AssignmentExpression, rightType SemanticType) (SemanticType, error) {
	left := expr.Left.(*Identifier)
	switch expr.binaryType {
	case t_colonEqual: // new variable
		expr.IsNew = true
		left.Variable = &Variable{
			VarType: rightType,
		}
		a.context.variableStack[len(a.context.variableStack)-1][left.Name] = left.Variable
		return rightType, nil
	case t_equal: // assignment to existing
		leftType, err := a.getIdentifier(left)
		if err != nil {
			return TypeDefault, err
		}
		if leftType != rightType {
			return TypeDefault, a.fail("Assignment type mismatch", expr.line)
		}
		return leftType, nil
	default:
		panic("RUC at parser/analyzer/handleAssignmentExpression: Parser failed to catch this")
	}
}

func (a *Analyzer) handleUnaryExpression(expr *UnaryExpression) (SemanticType, error) {
	right, err := a.handleExpression(expr.Value)
	if right.ArrayDepth != 0 {
		return TypeDefault, a.fail("Unary operation with array is invalid", expr.line)
	}
	if err != nil {
		return TypeDefault, err
	}
	key := UnaryTypeKey{expr.unaryType, right.Type}
	result, exists := unaryRules[key]
	if !exists {
		return TypeDefault, a.fail("Invalid Unary Expression", expr.line)
	}
	expr.TypeInfo = result
	return right, nil
}

func (a *Analyzer) handleBinaryExpression(expr *BinaryExpression) (SemanticType, error) {
	left, err := a.handleExpression(expr.Left)
	if err != nil {
		return TypeDefault, err
	}
	right, err := a.handleExpression(expr.Right)
	if err != nil {
		return TypeDefault, err
	}
	if left.ArrayDepth != 0 || right.ArrayDepth != 0 {
		return TypeDefault, a.fail("Binary operation with array is invalid", expr.line)
	} 
	var exists bool
	key := BinaryTypeKey{left.Type, expr.binaryType, right.Type}
	expr.TypeInfo, exists = binaryRules[key]
	if !exists {
		return TypeDefault, a.fail("Invalid Binary Expression", expr.line)
	}
	return SemanticType{expr.TypeInfo.result, 0}, nil
}

func (a *Analyzer) getIdentifier(id *Identifier) (SemanticType, error) {
	var variable *Variable
	for _, frame := range slices.Backward(a.context.variableStack) {
		var exists bool
		variable, exists = frame[id.Name]
		if exists {
			break
		}
	}
	if variable == nil {
		return TypeDefault, a.fail(fmt.Sprintf("Undefined variable: %s", id.Name), id.line)
	}
	id.Variable = variable
	return variable.VarType, nil
}

func (a *Analyzer) fail(message string, line uint) error {
	return error(lang.CompileError{
		Message:  message,
		FileName: a.filePath,
		Line:     line,
		Col:      0,
	})
}
