package main

import "fmt"

func main() {

    // -------------------------
    // Level 1 – Variables
    // -------------------------

    fmt.Println("LEVEL 1")

    // 1️⃣ Create and Print Variables
    name := "Kristina"
    age := 26
    height := 1.60
    isStudent := true

    fmt.Println("Name:", name)
    fmt.Println("Age:", age)
    fmt.Println("Height:", height)
    fmt.Println("Is Student:", isStudent)

    fmt.Println("-----")

    // 2️⃣ Swap Two Numbers
    a := 5
    b := 10

    fmt.Println("Before swap:", a, b)

    a, b = b, a

    fmt.Println("After swap:", a, b)

    fmt.Println("-----")

    // 3️⃣ Rectangle Area
    width := 5
    rectHeight := 10

    area := width * rectHeight

    fmt.Println("Rectangle Area:", area)

    fmt.Println("-----")

    // -------------------------
    // Level 2 – Functions
    // -------------------------

    fmt.Println("LEVEL 2")

    greet("Giorgi")

    sumResult := sum(4, 6)
    fmt.Println("Sum:", sumResult)

    multiplyResult := multiply(2, 3, 4)
    fmt.Println("Multiply:", multiplyResult)

    fmt.Println("-----")

    // -------------------------
    // Level 3 – If Statements
    // -------------------------

    fmt.Println("LEVEL 3")

    checkNumber(7)

    checkAge(20)

    maxResult := max(12, 8)
    fmt.Println("Max number:", maxResult)

    fmt.Println("-----")

    // -------------------------
    // Level 4 – Calculator
    // -------------------------

    fmt.Println("LEVEL 4")

    calc := calculator(10, 5, "+")
    fmt.Println("Calculator result:", calc)

    fmt.Println("-----")

    // -------------------------
    // Extra Logic
    // -------------------------

    fmt.Println("FizzBuzz:", analyzeNumber(15))

    salary := netSalary(3000)
    fmt.Println("Net salary:", salary)

    div := divide(10, 2)
    fmt.Println("Divide result:", div)

    gradeResult := grade(85)
    fmt.Println("Grade:", gradeResult)

    stability := stabilityCheck(10000, 3000)
    fmt.Println("Stable profit:", stability)

    compoundResult := compound(1000, 0.10, 3)
    fmt.Println("Compound result:", compoundResult)

    trading := canTrade(2000, 200)
    fmt.Println("Can trade:", trading)

}

// -------------------------
// Level 2 Functions
// -------------------------

func greet(name string) {
    fmt.Println("Hello,", name)
}

func sum(a int, b int) int {
    return a + b
}

func multiply(a int, b int, c int) int {
    return a * b * c
}

// -------------------------
// Level 3 Functions
// -------------------------

func checkNumber(number int) {

    if number%2 == 0 {
        fmt.Println("Even")
    } else {
        fmt.Println("Odd")
    }

}

func checkAge(age int) {

    if age >= 18 {
        fmt.Println("Adult")
    } else {
        fmt.Println("Minor")
    }

}

func max(a int, b int) int {

    if a > b {
        return a
    }

    return b
}

// -------------------------
// Calculator
// -------------------------

func calculator(a int, b int, operator string) int {

    if operator == "+" {
        return a + b
    }

    if operator == "-" {
        return a - b
    }

    if operator == "*" {
        return a * b
    }

    if operator == "/" {
        return a / b
    }

    return 0
}

// -------------------------
// FizzBuzz
// -------------------------

func analyzeNumber(n int) string {

    if n%3 == 0 && n%5 == 0 {
        return "FizzBuzz"
    }

    if n%3 == 0 {
        return "Fizz"
    }

    if n%5 == 0 {
        return "Buzz"
    }

    return "None"
}

// -------------------------
// Salary Calculator
// -------------------------

func netSalary(gross float64) float64 {

    if gross >= 5000 {
        return gross * 0.80
    }

    if gross >= 2000 {
        return gross * 0.90
    }

    return gross * 0.95
}

// -------------------------
// Divide with validation
// -------------------------

func divide(a, b float64) float64 {

    if b == 0 {
        fmt.Println("Cannot divide by zero")
        return 0
    }

    return a / b
}

// -------------------------
// Grade system
// -------------------------

func grade(score int) string {

    if score < 0 || score > 100 {
        return "Invalid"
    }

    if score >= 90 {
        return "A"
    }

    if score >= 80 {
        return "B"
    }

    if score >= 70 {
        return "C"
    }

    if score >= 60 {
        return "D"
    }

    return "F"
}

// -------------------------
// Profit stability
// -------------------------

func stabilityCheck(totalProfit float64, biggestDay float64) bool {

    if biggestDay >= totalProfit*0.45 {
        return false
    }

    return true
}

// -------------------------
// Compound interest
// -------------------------

func compound(principal float64, rate float64, years int) float64 {

    if rate <= 0 || years <= 0 {
        return principal
    }

    for i := 0; i < years; i++ {
        principal = principal * (1 + rate)
    }

    return principal
}

// -------------------------
// Trading rule
// -------------------------

func canTrade(balance float64, dailyLoss float64) bool {

    if balance > 1000 && dailyLoss < 500 && balance > dailyLoss {
        return true
    }

    return false
}