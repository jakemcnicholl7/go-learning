package expression

import "strconv"
import "log"



type Expression struct {
	Text string
	ThisExpression *Expression
	NextExpression *Expression
	Operation Operation 
}


func (e *Expression) Solve() float64 {
	log.Printf("Processing expression '%s'", e.Text)
	e.removeOuterBracketsIfPresent()
	log.Printf("Sanitised expression '%s'", e.Text)
	f, err := strconv.ParseFloat(e.Text, 64)
	if err == nil {
		return f
	}
	orderedOperators := []Operation{Add{}, Substract{}, Divide{}, Multiply{}, Power{}}

	for _, operator := range orderedOperators {
	 	successfullySplit := e.splitExpression(operator)
		if successfullySplit {
			log.Printf("Successfully split expression into %s and %s with delimeter %s", e.ThisExpression.Text, e.NextExpression.Text, string(operator.getDelimeter()))
			break
		}
	}
	return e.Operation.execute(e.ThisExpression, e.NextExpression)
}


func (e *Expression) removeOuterBracketsIfPresent() {
	for e.isExpressionEnclosedByBrackets() {
		if e.Text[0] == '-' {
			e.Text = "-" + e.Text[2:len(e.Text) - 1]
		} else {
			e.Text = e.Text[1:len(e.Text) - 1]
		}
	}
	return
}

func (e *Expression) isExpressionEnclosedByBrackets() bool {
	if len(e.Text) < 3 {
		return false
	}
	bracketCount := 0
	for i := 0; i < len(e.Text) - 1; i++ {
		char := e.Text[i]
		if (i == 0 && char == '-') {
			continue
		}
		if char == '(' {
			bracketCount++
		}
		if char == ')' {
			bracketCount--
		}
		if bracketCount <= 0 {
			return false
		}
	}
	return true
}


func (e *Expression) splitExpression(operator Operation) (bool) {
	text := e.Text
	delimeter := operator.getDelimeter()
	bracketCount := 0
	var previousChar byte

	for i := 0; i < len(text); i++ {
		if i >= 1 {
			previousChar = text[i - 1]
		} else {
			previousChar = text[i]
		}
		char := text[i]

		if char == '(' {
			bracketCount++
			continue
		}
		if char == ')' {
			bracketCount--
			continue
		}

		if isDelimeter(previousChar) && char == '-' {
			log.Printf("Previuos char '%s' is delimeter at index '%d'", string(previousChar), i)
			continue
		}

		if char == delimeter && bracketCount == 0 {
			e.Operation = operator
			e.ThisExpression = &Expression{Text: text[0:i]}
			e.NextExpression = &Expression{Text: text[i+1:]}
			return true
		}

	}
	return false
}

func isDelimeter(ch byte) bool {
	delimeters := map[byte]bool{
			'*': true, 
			'-': true, 
			'/': true, 
			'+': true,
			'^': true,
	}
	_, exists := delimeters[ch]
	return exists
}