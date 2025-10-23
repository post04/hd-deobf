package deobfuscator

import (
	"slices"

	"github.com/post04/go-fast/ast"
	"github.com/post04/go-fast/token"
)

type RemoveUnusedFunctionsVisitor struct {
	ast.NoopVisitor
	UsedFuncPositions []ast.Id
}

func (v *RemoveUnusedFunctionsVisitor) VisitFunctionDeclaration(node *ast.FunctionDeclaration) {
	node.VisitChildrenWith(v)
	if slices.Contains(v.UsedFuncPositions, node.Function.Name.ToId()) {
		*node = ast.FunctionDeclaration{}
		return
	}
}

func (v *RemoveUnusedFunctionsVisitor) VisitIfStatement(node *ast.IfStatement) {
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
	_, ok := node.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ExpressionStatement).Expression.Expr.(*ast.AssignExpression)
	if !ok {
		return
	}
	*node = ast.IfStatement{}
}
