package expression

import "math"


type Operation interface {
	execute(e1 *Expression, e2 *Expression) float64
	getDelimeter() byte
}


type Add struct {}
func (a Add) execute(e1 *Expression, e2 *Expression) float64 {
	return e1.Solve() + e2.Solve()
}
func (a Add) getDelimeter() byte {
	return '+'
}


type Substract struct {}
func (a Substract) execute(e1 *Expression, e2 *Expression) float64 {
	return e1.Solve() - e2.Solve()
}
func (a Substract) getDelimeter() byte {
	return '-'
}

type Divide struct {}
func (a Divide) execute(e1 *Expression, e2 *Expression) float64 {
	return e1.Solve() / e2.Solve()
}
func (a Divide) getDelimeter() byte {
	return '/'
}

type Multiply struct {}
func (a Multiply) execute(e1 *Expression, e2 *Expression) float64 {
	return e1.Solve() * e2.Solve()
}
func (a Multiply) getDelimeter() byte {
	return '*'
}

type Power struct {}
func (a Power) execute(e1 *Expression, e2 *Expression) float64 {
	return math.Pow(e1.Solve(), e2.Solve())
}
func (a Power) getDelimeter() byte {
	return '^'
}
