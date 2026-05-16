package main

import (
	"fmt"
	"math"
	"math/rand"
)

var i, j = 1, 2

func main() {
	hello()
	math_rand()
	math_pi()
	fmt.Println("1 + 1 =", add(1, 1))
	fmt.Println("21 + 33 =", add2(21, 33))
	l_a, l_b := swap("太陽", "月")
	fmt.Println("swap(\"太陽\", \"月\") =", l_a, l_b)
	l_x, l_y := split(100)
	fmt.Println("split(100) =", l_x, l_y)
	variables()
	var_w_initializers()
	fmt.Println(i, j)
	short_var_declarations()
}

func hello() {
	fmt.Println("Hello World!")
}

func math_rand() {
	fmt.Println("疑似乱数：", rand.Intn(100))
}

func math_pi() {
	// 外部パッケージから参照できる公開された名前(export name)は
	// 最初の文字が大文字から始まる
	fmt.Println("円周率：", math.Pi)
}

// 関数の型は引数の後ろに書く
func add(a_x int, a_y int) int {
	result := a_x + a_y
	return result
}

// なんなら引数の型が連続して同じなら省略できる
func add2(a_x, a_y int) int {
	result := a_x + a_y
	return result
}

// Multiple resultsというのがある
// 関数の戻り値が2つある。片方を結果、もう片方をエラーとして扱うことができる
func swap(a_strA, a_strB string) (string, string) {
	return a_strB, a_strA
}

/**
 * Named return values
 * 戻り値に名前を付けることによって以下の利点がある
 * 1.  **動初期化**: 関数の開始時にその型のゼロ値で初期化されます。
 * 2.  **ドキュメント化**: 戻り値が何を意味するのかをシグネチャ上で明示できます。
 * 3.  **Bare (Naked) Return**: `return` 引数を省略すると、その時点の名前付き戻り値変数の値が返されます。
 * 注意としては短い関数で使用すること。長いと可読性が失われる。
 */
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

/**
 * Variables
 * verステートメントは変数(Variable)を宣言できる
 * 引数リスト同様、複数の変数の最後に型を書くことができる
 */
func variables() {
	var C int          // デフォルト0
	var goo, gooo bool // デフォルトfalse

	fmt.Println(C, goo, gooo)
}

/**
 * Variables with initializers
 * var宣言では、変数ごとに初期化子を与えられる
 * 初期化子を与えられている場合、型を省略できる
 *
 */
func var_w_initializers() {
	var C = 1
	var goo, gooo = true, false
	var gg = "文字列"

	fmt.Println(C, goo, gooo, gg)
}

/**
 * Short variable declarations
 * 関数の中で、var宣言の代わりに「:=」を使用することで暗黙的な型宣言ができる。
 * 関数外では利用できない。
 */
func short_var_declarations() {
	gg := "ギルティギア"
	fmt.Println(gg)
}

//TODO: Type conversionsから
// A Tour of Go
