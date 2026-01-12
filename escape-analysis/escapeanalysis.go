package main

/* Escape Analisys
Quando o comando go build -gcflags="-m" roda para a função:

func square(x int) int {
	return x * x
}

Temos o resultado:
# escape-analysis
./ex01.go:8:6: can inline square
./ex01.go:3:6: can inline main
./ex01.go:5:8: inlining call to square

E para a função:

func square(x int) *int {
	y := x * x
	return &y
}

Temos o resultado:
# escape-analysis
./ex01.go:19:6: can inline square
./ex01.go:14:6: can inline main
./ex01.go:16:8: inlining call to square
./ex01.go:20:2: moved to heap: y

Para a função:

func square(x *int) {
	*x = *x * *x
}

Temos o resultado:
# escape-analysis
./ex01.go:37:6: can inline square
./ex01.go:32:6: can inline main
./ex01.go:34:8: inlining call to square
./ex01.go:37:13: x does not escape

Para a função:

func square(x *int) *int {
	y := *x * *x

	return &y
}

Temos o resultado:
# escape-analysis
./ex01.go:51:6: can inline square
./ex01.go:46:6: can inline main
./ex01.go:48:8: inlining call to square
./ex01.go:51:13: x does not escape
./ex01.go:52:2: moved to heap: y

*/

func main() {
	x := 2
	square(&x)
}

func square(x *int) *int {
	y := *x * *x

	return &y
}
