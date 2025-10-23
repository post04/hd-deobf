package deobfuscator

import (
	"regexp"

	"github.com/post04/go-fast/ast"
	"github.com/post04/go-fast/generator"
	"github.com/post04/go-fast/parser"
	"github.com/post04/go-fast/resolver"
	"github.com/post04/go-fast/transform/simplifier"
)

var (
	prettyRegex = regexp.MustCompile(`[    ]+\n[    ]+\n`)
)

func Deobfuscate(JS string) (string, error) {

	parsed, err := parser.ParseFile(JS)
	if err != nil {
		return "", err
	}
	JS = parsed.Body[0].Stmt.(*ast.ExpressionStatement).Expression.Expr.(*ast.CallExpression).Callee.Expr.(*ast.CallExpression).ArgumentList[1].Expr.(*ast.StringLiteral).Value
	JS = "function a(){" + JS + "}"
	parsed, err = parser.ParseFile(JS)
	if err != nil {
		return "", err
	}
	simplifier.Simplify(parsed, true)
	resolver.Resolve(parsed)

	// get all needed functions

	getFunctionsVisitor := &GetFunctionsVisitor{}
	getFunctionsVisitor.V = getFunctionsVisitor
	parsed.VisitChildrenWith(getFunctionsVisitor)

	getFunctionsInIfStmtVisitor := &GetFunctionsInIfStmtVisitor{}
	getFunctionsInIfStmtVisitor.V = getFunctionsInIfStmtVisitor
	parsed.VisitChildrenWith(getFunctionsInIfStmtVisitor)

	// get the encoded strings array + the shift number

	getEncodedStringsVisitor := &GetEncodedStringsVisitor{}
	getEncodedStringsVisitor.V = getEncodedStringsVisitor
	parsed.VisitChildrenWith(getEncodedStringsVisitor)

	// shift the array

	shiftedArr := shiftArr(getEncodedStringsVisitor.EncodedStrings, getEncodedStringsVisitor.ShiftNumber)

	// decode the strings

	decodeStringsVisitor := &DecodeStringsVisitor{
		Functions:      getFunctionsVisitor.Functions,
		EncodedStrings: shiftedArr,
	}
	decodeStringsVisitor.V = decodeStringsVisitor
	parsed.VisitChildrenWith(decodeStringsVisitor)

	decodeStringsVisitor1 := &DecodeStringsVisitor1{
		EncodedStrings:   shiftedArr,
		AssignExpression: getFunctionsInIfStmtVisitor.AssignExpression,
	}
	decodeStringsVisitor1.V = decodeStringsVisitor1
	parsed.VisitChildrenWith(decodeStringsVisitor1)

	// remove unused functions

	removeUnusedFunctionsVisitor := &RemoveUnusedFunctionsVisitor{
		UsedFuncPositions: decodeStringsVisitor.UsedFuncPositions,
	}
	removeUnusedFunctionsVisitor.V = removeUnusedFunctionsVisitor
	parsed.VisitChildrenWith(removeUnusedFunctionsVisitor)

	// base64 decoder

	base64DecoderVisitor := &Base64DecoderVisitor{
		Functions: getFunctionsVisitor.Functions,
	}
	base64DecoderVisitor.V = base64DecoderVisitor
	parsed.VisitChildrenWith(base64DecoderVisitor)

	// string concat

	stringConcatVisitor := &StringConcatVisitor{}
	stringConcatVisitor.V = stringConcatVisitor
	parsed.VisitChildrenWith(stringConcatVisitor)

	return prettyRegex.ReplaceAllString(generator.Generate(parsed), ""), nil
}
