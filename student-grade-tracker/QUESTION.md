# Student Grade Tracker

## Overview

Build a program that reads student grades from an input file, computes each student's average and letter grade, and prints a formatted report. This practice introduces **maps**, **multiple return values**, **error handling**, and **variadic functions**.

---

## New Go Concepts You Will Use

| Concept                | What It Is                                                      |
| ---------------------- | --------------------------------------------------------------- |
| `map`                  | Key-value store, like a dictionary in Python or HashMap in Java |
| Multiple return values | Functions returning more than one value                         |
| Named return values    | Naming your return variables in the function signature          |
| Variadic function      | A function that accepts any number of arguments (`...float64`)  |
| `range` on a map       | Looping over key-value pairs                                    |
| `errors.New()`         | Creating a custom error message                                 |

---

## Input File Format

Each line has one student:

```
firstname lastname score1 score2 score3 score4 score5
```

**Example:**

```
Alice Johnson 88 92 79 95 84
Bob Smith 70 65 80 72 68
Maria Garcia 95 98 100 92 97
Tom Lee 55 60 50 58 62
```

---

## What the Program Does

- Prompt the user for the input file name
- Read each student and their 5 test scores
- Compute the **average score** for each student
- Assign a **letter grade** using a map (see below)
- Find the student with the **highest average**
- Find the student with the **lowest average**
- Print a sorted report (alphabetical by last name)

---

## Grade Map

Use a `map[string]float64` to define grade cutoffs:

```
A  = 90 and above
B  = 80 and above
C  = 70 and above
D  = 60 and above
F  = below 60
```

---

## Functions to Write

### 1. `average(scores ...float64) float64`

- Use a **variadic parameter** (`...float64`) to accept any number of scores
- Return the average
- This is new — in Go, `...float64` means "one or more float64 values"

### 2. `letterGrade(avg float64, grades map[string]float64) string`

- Accept the average and the grades map
- Return the correct letter grade string

### 3. `readStudents(filename string) ([]Student, error)`

- Return two values: the student slice AND an error
- Return a **custom error** using `errors.New()` if the file has fewer than 1 student

### 4. `findBest(students []Student) (best Student, worst Student)`

- Use **named return values** — declare the return variable names in the signature
- Return both the best and worst student in one call

### 5. `printReport(students []Student)`

- Sort and print the formatted report

---

## Expected Output Format

```
Enter the name of your input file: students.txt

STUDENT GRADE REPORT --- 4 STUDENTS FOUND
HIGHEST AVERAGE: Johnson, Alice (91.6 - A)
LOWEST  AVERAGE: Lee, Tom (57.0 - F)

  STUDENT NAME           : Average  Grade
-------------------------------------------
  Garcia, Maria          :  96.4     A
  Johnson, Alice         :  91.6     A
  Lee, Tom               :  57.0     F
  Smith, Bob             :  71.0     C

End of Program
```

---

## Sample Input File (`students.txt`)

```
Alice Johnson 88 92 79 95 84
Bob Smith 70 65 80 72 68
Maria Garcia 95 98 100 92 97
Tom Lee 55 60 50 58 62
```

---

## Hints

**Declaring a map:**

```go
grades := map[string]float64{
    "A": 90.0,
    "B": 80.0,
    "C": 70.0,
    "D": 60.0,
}
```

**Variadic function call:**

```go
// Passing a slice into a variadic function - use "..." to unpack it
scores := []float64{88, 92, 79}
avg := average(scores...)
```

**Named return values:**

```go
// You can name return values and just use "return" at the end
func minMax(nums []float64) (min float64, max float64) {
    min = nums[0]
    max = nums[0]
    for _, n := range nums {
        if n < min { min = n }
        if n > max { max = n }
    }
    return // returns min and max automatically
}
```

**Custom error:**

```go
import "errors"

return nil, errors.New("no students found in file")
```

---

## Allowed Imports

`bufio`, `errors`, `fmt`, `os`, `sort`, `strconv`, `strings`
