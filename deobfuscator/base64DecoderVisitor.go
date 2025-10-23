package deobfuscator

import (
	"encoding/base64"

	"github.com/post04/go-fast/ast"
)

type Base64DecoderVisitor struct {
	ast.NoopVisitor

	Functions []*ast.FunctionDeclaration
}

func (v *Base64DecoderVisitor) VisitExpression(node *ast.Expression) {
	if node == nil || node.Expr == nil {
		return
	}
	node.VisitChildrenWith(v)
	if _, ok := node.Expr.(*ast.CallExpression); !ok {
		return
	}
	callExpr := node.Expr.(*ast.CallExpression)
	// first check if the callExpression has 1 argument
	if len(callExpr.ArgumentList) != 1 {
		return
	}
	// next check if the argument is a string literal
	if _, ok := callExpr.ArgumentList[0].Expr.(*ast.StringLiteral); !ok {
		return
	}
	// now get the function used
	function := getFunctionByNode(v.Functions, callExpr)
	if function == nil {
		return
	}
	// now check if the function is our base64 decoder function
	if len(function.Function.Body.List) != 1 {
		return
	}

	returnStmt, ok := function.Function.Body.List[0].Stmt.(*ast.ReturnStatement)
	if !ok {
		return
	}

	if _, ok := returnStmt.Argument.Expr.(*ast.CallExpression); !ok {
		return
	}

	// check if the callExpression has 1 argument
	if len(returnStmt.Argument.Expr.(*ast.CallExpression).ArgumentList) != 1 {
		return
	}
	// check if object name is `window`
	if _, ok := returnStmt.Argument.Expr.(*ast.CallExpression).Callee.Expr.(*ast.MemberExpression); !ok {
		return
	}
	if _, ok := returnStmt.Argument.Expr.(*ast.CallExpression).Callee.Expr.(*ast.MemberExpression).Object.Expr.(*ast.Identifier); !ok {
		return
	}
	if returnStmt.Argument.Expr.(*ast.CallExpression).Callee.Expr.(*ast.MemberExpression).Object.Expr.(*ast.Identifier).Name != "window" {
		return
	}
	// check if property name is `atob`
	if _, ok := returnStmt.Argument.Expr.(*ast.CallExpression).Callee.Expr.(*ast.MemberExpression).Property.Prop.(*ast.ComputedProperty); !ok {
		return
	}
	if _, ok := returnStmt.Argument.Expr.(*ast.CallExpression).Callee.Expr.(*ast.MemberExpression).Property.Prop.(*ast.ComputedProperty).Expr.Expr.(*ast.StringLiteral); !ok {
		return
	}
	if returnStmt.Argument.Expr.(*ast.CallExpression).Callee.Expr.(*ast.MemberExpression).Property.Prop.(*ast.ComputedProperty).Expr.Expr.(*ast.StringLiteral).Value != "atob" {
		return
	}
	// now base64 decode the string
	decoded, err := base64.StdEncoding.DecodeString(callExpr.ArgumentList[0].Expr.(*ast.StringLiteral).Value)
	if err != nil {
		return
	}
	*node = ast.Expression{
		Expr: &ast.StringLiteral{
			Value: string(decoded),
		},
	}
}
