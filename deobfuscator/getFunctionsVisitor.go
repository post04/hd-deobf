package deobfuscator

import (
	"github.com/post04/go-fast/ast"
	"github.com/post04/go-fast/token"
)

type GetFunctionsVisitor struct {
	ast.NoopVisitor
	Functions []*ast.FunctionDeclaration
}

func (v *GetFunctionsVisitor) VisitFunctionDeclaration(node *ast.FunctionDeclaration) {
	v.Functions = append(v.Functions, node)
	node.VisitChildrenWith(v)
}

type GetFunctionsInIfStmtVisitor struct {
	ast.NoopVisitor
	AssignExpression []*ast.AssignExpression
}

func (v *GetFunctionsInIfStmtVisitor) VisitIfStatement(node *ast.IfStatement) {
	node.VisitChildrenWith(v)
	// check if the test is a unary expression and the operator is "!" and the argument is an identifier
	if _, ok := node.Test.Expr.(*ast.UnaryExpression); !ok {
		return
	}
	if node.Test.Expr.(*ast.UnaryExpression).Operator != token.Not {
		return
	}
	if _, ok := node.Test.Expr.(*ast.UnaryExpression).Operand.Expr.(*ast.Identifier); !ok {
		return
	}
	// now make sure the body is only 1 long and it's an AssignmentExpression
	if len(node.Consequent.Stmt.(*ast.BlockStatement).List) != 1 {
		return
	}
	if _, ok := node.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ExpressionStatement); !ok {
		return
	}
	assignExpr, ok := node.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ExpressionStatement).Expression.Expr.(*ast.AssignExpression)
	if !ok {
		return
	}
	v.AssignExpression = append(v.AssignExpression, assignExpr)
}
