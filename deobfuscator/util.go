package deobfuscator

import (
	"github.com/post04/go-fast/ast"
)

/*
let decodeString = function(po46Xz) {
    var g92lVj = "JxDeQCTNOFWIKsqPUmMBEA|5[.g3z*)aw6f7~$4!1,?RbnvjGcZ@k2>r^]H&Vdh{#8_/:iS+9Yy%lL}=0p;Xt`<(\"ou",
        aiKbc4x, br6_Vtp, XMuuy5g, abS7yFi, yxKoOT, ky8pHJ6, FSJmEi;
    c0eVLu(aiKbc4x = "" + (po46Xz || ""), br6_Vtp = aiKbc4x.length, XMuuy5g = [], abS7yFi = 0x0, yxKoOT = 0x0, ky8pHJ6 = -1);
    for (FSJmEi = 0x0; FSJmEi < br6_Vtp; FSJmEi++) {
        var TkpKwR8 = g92lVj.indexOf(aiKbc4x[FSJmEi]);
        if (TkpKwR8 === -1) continue;

        if (ky8pHJ6 < 0x0) {
            ky8pHJ6 = TkpKwR8;
        } else {
            c0eVLu(ky8pHJ6 += TkpKwR8 * 0x5b, abS7yFi |= ky8pHJ6 << yxKoOT, yxKoOT += (ky8pHJ6 & 0x1fff) > 0x58 ? 0xd : 0xe);
            do {
                c0eVLu(XMuuy5g.push(abS7yFi & 0xff), abS7yFi >>= 0x8, yxKoOT -= 0x8);
            } while (yxKoOT > 0x7);
            ky8pHJ6 = -1;
        }
    }
    if (ky8pHJ6 > -1) {
        XMuuy5g.push((abS7yFi | ky8pHJ6 << yxKoOT) & 0xff);
    }
    return eqiDN78(XMuuy5g);
};
*/

func decodeString(in, alphabet string) string {
	var idx [256]int
	for i := 0; i < len(idx); i++ {
		idx[i] = -1
	}
	for i := 0; i < len(alphabet); i++ {
		idx[alphabet[i]] = i
	}
	out := make([]byte, 0, len(in))
	var v uint32
	var b uint32
	n := -1
	for i := 0; i < len(in); i++ {
		c := in[i]
		x := -1
		if c < 255 {
			x = idx[c]
		}
		if x == -1 {
			continue
		}
		if n < 0 {
			n = x
		} else {
			n += x * 91
			v |= uint32(n) << b
			if (n & 0x1fff) > 88 {
				b += 13
			} else {
				b += 14
			}
			for b > 7 {
				out = append(out, byte(v&0xff))
				v >>= 8
				b -= 8
			}
			n = -1
		}
	}
	if n > -1 {
		out = append(out, byte((v|uint32(n)<<b)&0xff))
	}
	return string(out)
}

/*
	function shift(lhpj81, kzQxxTH, VyNFGf) {
	  for (VyNFGf = 0x0; VyNFGf < kzQxxTH; VyNFGf++) lhpj81.push(lhpj81.shift());
	  return lhpj81;
	}
*/
func shiftArr(lhpj81 []string, kzQxxTH int) []string {
	for VyNFGf := 0; VyNFGf < kzQxxTH; VyNFGf++ {
		lhpj81 = append(lhpj81, lhpj81[0])
		lhpj81 = lhpj81[1:]
	}
	return lhpj81
}

func getFunctionByNode(functions []*ast.FunctionDeclaration, node *ast.CallExpression) *ast.FunctionDeclaration {
	if _, ok := node.Callee.Expr.(*ast.Identifier); !ok {
		return nil
	}
	callExprID := node.Callee.Expr.(*ast.Identifier).ToId()
	for _, function := range functions {
		if function == nil || function.Function == nil {
			continue
		}
		if function.Function.Name.ToId() == callExprID {
			return function
		}
	}
	return nil
}

func getAssignExpressionByNode(assignExpressions []*ast.AssignExpression, callExpr *ast.CallExpression) *ast.AssignExpression {
	if _, ok := callExpr.Callee.Expr.(*ast.Identifier); !ok {
		return nil
	}
	callExprID := callExpr.Callee.Expr.(*ast.Identifier).ToId()
	for _, assignExpression := range assignExpressions {
		if _, ok := assignExpression.Left.Expr.(*ast.Identifier); !ok {
			return nil
		}

		if assignExpression.Left.Expr.(*ast.Identifier).ToId() == callExprID {
			return assignExpression
		}
	}
	return nil
}
