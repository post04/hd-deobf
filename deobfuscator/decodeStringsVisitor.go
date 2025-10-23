package deobfuscator

import (
	"github.com/post04/go-fast/ast"
	"github.com/post04/go-fast/token"
)

type DecodeStringsVisitor struct {
	ast.NoopVisitor
	Functions         []*ast.FunctionDeclaration
	EncodedStrings    []string
	UsedFuncPositions []ast.Id
}

func (v *DecodeStringsVisitor) VisitExpression(node *ast.Expression) {
	if node == nil || node.Expr == nil {
		return
	}
	node.VisitChildrenWith(v)
	if _, ok := node.Expr.(*ast.CallExpression); !ok {
		return
	}
	callExpr := node.Expr.(*ast.CallExpression)
	// first check that the CallExpression has 1 argument only and that argument is a numeric literal
	if len(callExpr.ArgumentList) != 1 {
		return
	}
	if _, ok := callExpr.ArgumentList[0].Expr.(*ast.NumberLiteral); !ok {
		return
	}
	// now get the function used
	function := getFunctionByNode(v.Functions, callExpr)
	if function == nil {
		return
	}
	// now try to get the if statement in the function, if there isn't an if statement, return
	var ifStmt *ast.IfStatement
	for _, stmt := range function.Function.Body.List {
		if _, ok := stmt.Stmt.(*ast.IfStatement); ok {
			ifStmt = stmt.Stmt.(*ast.IfStatement)
			break
		}
	}
	if ifStmt == nil {
		return
	}
	// now check that the if statement test is a BinaryExpression, operator being "==="
	if _, ok := ifStmt.Test.Expr.(*ast.BinaryExpression); !ok {
		return
	}
	if ifStmt.Test.Expr.(*ast.BinaryExpression).Operator != token.StrictEqual {
		return
	}
	// check that the right of the test is a StringLiteral, being the string "undefined"
	if _, ok := ifStmt.Test.Expr.(*ast.BinaryExpression).Right.Expr.(*ast.StringLiteral); !ok {
		return
	}
	if ifStmt.Test.Expr.(*ast.BinaryExpression).Right.Expr.(*ast.StringLiteral).Value != "undefined" {
		return
	}
	// now check that the consequent is a BlockStatement, being 1 ReturnStatement that's an AssignmentExpression where left is a MemberExpression and right is a CallExpression with 1 argument
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement); !ok {
		return
	}
	if len(ifStmt.Consequent.Stmt.(*ast.BlockStatement).List) != 1 {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement); !ok {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression); !ok {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Left.Expr.(*ast.MemberExpression); !ok {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Right.Expr.(*ast.CallExpression); !ok {
		return
	}
	if len(ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Right.Expr.(*ast.CallExpression).ArgumentList) != 1 {
		return
	}
	mainDecFuncCallExpr := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Right.Expr.(*ast.CallExpression)
	mainDecFunc := getFunctionByNode(v.Functions, mainDecFuncCallExpr)
	if mainDecFunc == nil {
		return
	}
	// get alphabet, it's the first var declarator in the first declaration
	// EDIT: sometimes we actually have it like this:
	// c0eVLu(po46Xz.length = 0x1, po46Xz.a = "xZn5;)F:guX(UAc?{O6mB#Wzd$EHkh+3yY%^]R*polbe7>0GIJ<f9s=iwLM1ja&_~|\"t`,K2Q./4DPSVrTCv[@qN8}!", po46Xz[0x9b] = "" + (po46Xz[0x0] || ""), po46Xz[-145] = po46Xz[0x9b].length, po46Xz[0x4] = [], po46Xz[0x5] = 0x0, po46Xz[0x6] = 0x0, po46Xz[-113] = -1);
	// so let's check if it's a vardec, if not, let's fallback to the edgecase
	alphabet := ""
	if _, ok := mainDecFunc.Function.Body.List[0].Stmt.(*ast.VariableDeclaration); ok {
		alphabet = mainDecFunc.Function.Body.List[0].Stmt.(*ast.VariableDeclaration).List[0].Initializer.Expr.(*ast.StringLiteral).Value
	} else {
		alphabet = mainDecFunc.Function.Body.List[0].Stmt.(*ast.ExpressionStatement).Expression.Expr.(*ast.CallExpression).ArgumentList[1].Expr.(*ast.AssignExpression).Right.Expr.(*ast.StringLiteral).Value
	}
	number := int(callExpr.ArgumentList[0].Expr.(*ast.NumberLiteral).Value)
	decodedString := decodeString(v.EncodedStrings[number], alphabet)
	*node = ast.Expression{
		Expr: &ast.StringLiteral{
			Value: decodedString,
		},
	}
	v.UsedFuncPositions = append(v.UsedFuncPositions, function.Function.Name.ToId())
	v.UsedFuncPositions = append(v.UsedFuncPositions, mainDecFunc.Function.Name.ToId())
}

type DecodeStringsVisitor1 struct {
	ast.NoopVisitor
	EncodedStrings        []string
	UsedAssignExpressions []ast.Id
	AssignExpression      []*ast.AssignExpression
}

func (v *DecodeStringsVisitor1) VisitExpression(node *ast.Expression) {
	if node == nil || node.Expr == nil {
		return
	}
	node.VisitChildrenWith(v)
	if _, ok := node.Expr.(*ast.CallExpression); !ok {
		return
	}
	callExpr := node.Expr.(*ast.CallExpression)
	// first check that the CallExpression has 1 argument only and that argument is a numeric literal
	if len(callExpr.ArgumentList) != 1 {
		return
	}
	if _, ok := callExpr.ArgumentList[0].Expr.(*ast.NumberLiteral); !ok {
		return
	}

	// now get the assignExpression used
	assignExpression := getAssignExpressionByNode(v.AssignExpression, callExpr)
	if assignExpression == nil {
		return
	}
	function := assignExpression.Right.Expr.(*ast.FunctionLiteral)
	// now try to get the if statement in the function, if there isn't an if statement, return
	var ifStmt *ast.IfStatement
	for _, stmt := range function.Body.List {
		if _, ok := stmt.Stmt.(*ast.IfStatement); ok {
			ifStmt = stmt.Stmt.(*ast.IfStatement)
			break
		}
	}
	if ifStmt == nil {
		return
	}
	// now check that the if statement test is a BinaryExpression, operator being "==="
	if _, ok := ifStmt.Test.Expr.(*ast.BinaryExpression); !ok {
		return
	}
	if ifStmt.Test.Expr.(*ast.BinaryExpression).Operator != token.StrictEqual {
		return
	}
	// check that the right of the test is a StringLiteral, being the string "undefined"
	if _, ok := ifStmt.Test.Expr.(*ast.BinaryExpression).Right.Expr.(*ast.StringLiteral); !ok {
		return
	}
	if ifStmt.Test.Expr.(*ast.BinaryExpression).Right.Expr.(*ast.StringLiteral).Value != "undefined" {
		return
	}
	// now check that the consequent is a BlockStatement, being 1 ReturnStatement that's an AssignmentExpression where left is a MemberExpression and right is a CallExpression with 1 argument
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement); !ok {
		return
	}
	if len(ifStmt.Consequent.Stmt.(*ast.BlockStatement).List) != 1 {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement); !ok {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression); !ok {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Left.Expr.(*ast.MemberExpression); !ok {
		return
	}
	if _, ok := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Right.Expr.(*ast.CallExpression); !ok {
		return
	}
	if len(ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Right.Expr.(*ast.CallExpression).ArgumentList) != 1 {
		return
	}
	mainDecFuncCallExpr := ifStmt.Consequent.Stmt.(*ast.BlockStatement).List[0].Stmt.(*ast.ReturnStatement).Argument.Expr.(*ast.AssignExpression).Right.Expr.(*ast.CallExpression)
	mainDecAssignExpr := getAssignExpressionByNode(v.AssignExpression, mainDecFuncCallExpr)
	if mainDecAssignExpr == nil {
		return
	}
	mainDecFunc := mainDecAssignExpr.Right.Expr.(*ast.FunctionLiteral)
	// get alphabet, it's the first var declarator in the first declaration
	// EDIT: sometimes we actually have it like this:
	// c0eVLu(po46Xz.length = 0x1, po46Xz.a = "xZn5;)F:guX(UAc?{O6mB#Wzd$EHkh+3yY%^]R*polbe7>0GIJ<f9s=iwLM1ja&_~|\"t`,K2Q./4DPSVrTCv[@qN8}!", po46Xz[0x9b] = "" + (po46Xz[0x0] || ""), po46Xz[-145] = po46Xz[0x9b].length, po46Xz[0x4] = [], po46Xz[0x5] = 0x0, po46Xz[0x6] = 0x0, po46Xz[-113] = -1);
	// so let's check if it's a vardec, if not, let's fallback to the edgecase
	alphabet := ""
	if _, ok := mainDecFunc.Body.List[0].Stmt.(*ast.VariableDeclaration); ok {
		alphabet = mainDecFunc.Body.List[0].Stmt.(*ast.VariableDeclaration).List[0].Initializer.Expr.(*ast.StringLiteral).Value
	} else {
		alphabet = mainDecFunc.Body.List[0].Stmt.(*ast.ExpressionStatement).Expression.Expr.(*ast.CallExpression).ArgumentList[1].Expr.(*ast.AssignExpression).Right.Expr.(*ast.StringLiteral).Value
	}
	number := int(callExpr.ArgumentList[0].Expr.(*ast.NumberLiteral).Value)
	decodedString := decodeString(v.EncodedStrings[number], alphabet)
	*node = ast.Expression{
		Expr: &ast.StringLiteral{
			Value: decodedString,
		},
	}
	v.UsedAssignExpressions = append(v.UsedAssignExpressions, assignExpression.Left.Expr.(*ast.Identifier).ToId())
	v.UsedAssignExpressions = append(v.UsedAssignExpressions, mainDecAssignExpr.Left.Expr.(*ast.Identifier).ToId())

}
