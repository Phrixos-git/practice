package main

import (
	"fmt"
	"go-prc/basic"
)

const (
	// 1bitから100bitまでシフトする数値定数を生成
	// 1の後に0が100個続く2進数です。
	BIG = 1 << 100
	// 右に99個シフトすると、1<<1、つまり2を生成
	SMALL = BIG >> 99
)

var i, j = 1, 2

func main() {
	basic.Hello()
	basic.Math_rand()
	basic.Math_pi()
	fmt.Println("1 + 1 =", basic.Add(1, 1))
	fmt.Println("21 + 33 =", basic.Add2(21, 33))
	l_a, l_b := basic.Swap("太陽", "月")
	fmt.Println("swap(\"太陽\", \"月\") =", l_a, l_b)
	l_x, l_y := basic.Split(100)
	fmt.Println("split(100) =", l_x, l_y)
	basic.Variables()
	basic.Var_w_initializers()
	fmt.Println(i, j)
	basic.Short_var_declarations()
	l_int, l_float, l_uint := basic.Typecnv(1)
	fmt.Println(l_int, l_float, l_uint)
	fmt.Println(basic.Needint(SMALL))
	fmt.Println(basic.NeedFloat(SMALL))
	fmt.Println(basic.NeedFloat(BIG))
	//fmt.Println(basic.Needint(BIG))・・・型のないint型定数の枠をオーバーフローしている

}
