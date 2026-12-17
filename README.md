# Assignment 1 – Go Basics

One Go module (`github.com/d0kus/assignment1`) with a top-level console menu in `main.go` and four packages:
- `library` — book collection management (`map[string]Book`, methods, console menu)
- `shapes` — geometric shapes behind the `Shape` interface (`Rectangle`, `Circle`, `Square`, `Triangle`)
- `company` — employee management behind the `Employee` interface (`FullTimeEmployee`, `PartTimeEmployee`)
- `bank` — bank account simulation with validation and transaction history (`[]string`)

## How to Run

From the project root directory:

```bash
go run .
```

To check the code with `go vet`:

```bash
go vet ./...
```

---

## Sample Sessions

### Exercise 1 – Library Management System

```text
=== MENU === 
1) Library  2) Shapes  3) Company  4) Bank  0) Exit
> 1

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 1
Enter ID> B1
Enter Title> The Go Programming Language
Enter Author> Donovan
Book added successfully

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 1
Enter ID> B1
Enter Title> Duplicate Book
Enter Author> Someone
Error: book with id B1 already exists

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 2
Enter ID> B7
Error: book with id B7 does not exist

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 4
[B1] The Go Programming Language by Donovan

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 2
Enter ID> B1
Book borrowed successfully

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 4
No books found

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 3
Enter ID> B1
Book returned successfully

--- Library ---
1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back
> 0
```

### Exercise 2 – Shapes & Interfaces

```text
=== MENU === 
1) Library  2) Shapes  3) Company  4) Bank  0) Exit
> 2
Rectangle  area: 18.00  perimeter: 18.00
Circle     area: 78.54  perimeter: 31.42
Square     area: 16.00  perimeter: 16.00
Triangle   area: 6.00  perimeter: 12.00
```

### Exercise 3 – Employee Management System

```text
=== MENU === 
1) Library  2) Shapes  3) Company  4) Bank  0) Exit
> 3
Part-Time [ID: 1] Ban - Hourly rate: 8.00 * hours worked: 96.00 = Sal: 768.00
Full-time [ID: 2] Doge - Monthly salary: 1020.00
```

### Exercise 4 – Bank Account Simulation

```text
=== MENU === 
1) Library  2) Shapes  3) Company  4) Bank  0) Exit
> 4

--- Bank ---
1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back
> 1
Enter deposit amount
> 0
error: amount must be greater than zero, your amount is 0.00

--- Bank ---
1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back
> 1
Enter deposit amount
> 100
Deposit successful, balance: 100

--- Bank ---
1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back
> 2
Enter withdraw amount
> 150
error: not enough balance, balance: 100.00

--- Bank ---
1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back
> 2
Enter withdraw amount
> 40
Withdraw successful, balance: 60

--- Bank ---
1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back
> 3
Balance: 60.00

--- Bank ---
1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back
> 4
1. ([Ban]Deposit: 100.00, balance: 100.00)
2. ([Ban]Withdraw: 40.00, balance: 60.00)

--- Bank ---
1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back
> 0
```
