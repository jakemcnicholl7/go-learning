curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": "1 + 2" }'
echo "expected solution: 3"
echo ""

curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": "(1) - (2 + 18)" }'
echo "expected solution: -19"
echo ""

curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": "2^2^2" }'
echo "expected solution: 16"
echo ""

curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": "1*-1" }'
echo "expected solution: -1"
echo ""

curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": "(2 + 18)/5 + 4*12 - 13*(24-23)" }'
echo "expected solution: 39"
echo ""

curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": "0.5 * 2" }'
echo "expected solution: 1" 
echo ""

curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": "((2 + 18)/5 + 4*12 - 13*(24-23))^2 - (1/10.5)^-1* 2" }'
echo "expected solution: 1500"
echo ""

curl -X POST http://localhost:8080/calculate \
    -H "ContentType: application/json" \
    -d '{ "expression": " - (1/10)^-1 * 2" }'
echo "expected solution: -20"
echo ""