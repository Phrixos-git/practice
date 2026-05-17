package basic

import (
	"fmt"
	"math"
	"math/rand"
)

var i, j = 1, 2

func main() {

}

func Hello() {
	fmt.Println("Hello World!")
}

func Math_rand() {
	fmt.Println("疑似乱数：", rand.Intn(100))
}

func Math_pi() {
	// 外部パッケージから参照できる公開された名前(export name)は
	// 最初の文字が大文字から始まる
	fmt.Println("円周率：", math.Pi)
}

// 関数の型は引数の後ろに書く
func Add(a_x int, a_y int) int {
	result := a_x + a_y
	return result
}

// なんなら引数の型が連続して同じなら省略できる
func Add2(a_x, a_y int) int {
	result := a_x + a_y
	return result
}

// Multiple resultsというのがある
// 関数の戻り値が2つある。片方を結果、もう片方をエラーとして扱うことができる
func Swap(a_strA, a_strB string) (string, string) {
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
func Split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

/**
 * Variables
 * verステートメントは変数(Variable)を宣言できる
 * 引数リスト同様、複数の変数の最後に型を書くことができる
 */
func Variables() {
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
func Var_w_initializers() {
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
func Short_var_declarations() {
	gg := "ギルティギア"
	fmt.Println(gg)
}

/**
 * Type conversions
 * 型変換のやり方
 * inf→float64→uint
 */
func Typecnv(a_valeue int) (r_int int, r_float float64, r_uint uint) {
	r_int = a_valeue
	r_float = math.Sqrt(float64(r_int * 2))
	r_uint = uint(r_float)
	return
}

/**
 * Type inference
 * 変数の型を明示的に指定しなくても、初期化子から自動的に推測される
 */
func Type_inference() {
	i, j = 42, 2701
	fmt.Println(i, j)
}

/**
 * Numeric Constants
 * 数値定数
 * 定数はmain.goのconstブロックで宣言する
 */
func Needint(a_con int) int           { return a_con*10 + 1 }
func NeedFloat(a_con float64) float64 { return a_con * 0.1 }
