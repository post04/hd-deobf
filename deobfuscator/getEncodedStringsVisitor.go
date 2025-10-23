package deobfuscator

import (
	"github.com/post04/go-fast/ast"
)

type GetEncodedStringsVisitor struct {
	ast.NoopVisitor
	EncodedStrings []string
	ShiftNumber    int
}

func (v *GetEncodedStringsVisitor) VisitExpression(node *ast.Expression) {
	if node == nil || node.Expr == nil {
		return
	}
	node.VisitChildrenWith(v)

	// make sure the expr is a call expr
	if _, ok := node.Expr.(*ast.CallExpression); !ok {
		return
	}
	callExpr := node.Expr.(*ast.CallExpression)
	// first check if the callExpression has 2 arguments
	if len(callExpr.ArgumentList) != 2 {
		return
	}
	// next check if the first argument is an empty object assignment expression
	if _, ok := callExpr.ArgumentList[0].Expr.(*ast.AssignExpression); !ok {
		return
	}
	if _, ok := callExpr.ArgumentList[0].Expr.(*ast.AssignExpression).Right.Expr.(*ast.ObjectLiteral); !ok {
		return
	}
	if len(callExpr.ArgumentList[0].Expr.(*ast.AssignExpression).Right.Expr.(*ast.ObjectLiteral).Value) != 0 {
		return
	}
	// next check if the second argument is an assignment expression to a callExpression with 2 arguments, first being our array, second being our shift number
	if _, ok := callExpr.ArgumentList[1].Expr.(*ast.AssignExpression); !ok {
		return
	}
	short := callExpr.ArgumentList[1].Expr.(*ast.AssignExpression).Right.Expr
	if _, ok := short.(*ast.CallExpression); !ok {
		return
	}
	if len(short.(*ast.CallExpression).ArgumentList) != 2 {
		return
	}
	if _, ok := short.(*ast.CallExpression).ArgumentList[0].Expr.(*ast.ArrayLiteral); !ok {
		return
	}
	if _, ok := short.(*ast.CallExpression).ArgumentList[1].Expr.(*ast.NumberLiteral); !ok {
		return
	}
	v.ShiftNumber = int(short.(*ast.CallExpression).ArgumentList[1].Expr.(*ast.NumberLiteral).Value)
	for _, x := range short.(*ast.CallExpression).ArgumentList[0].Expr.(*ast.ArrayLiteral).Value {
		v.EncodedStrings = append(v.EncodedStrings, x.Expr.(*ast.StringLiteral).Value)
	}
	node.Expr = nil
}
