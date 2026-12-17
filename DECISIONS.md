# Decisions

## 1. Map in `Library` vs. Slice in `BankAccount`

In `library/library.go`, `Library` stores books in `Books map[string]Book` keyed by `Book.ID`.
A map fits this job because `AddBook`, `BorrowBook`, and `ReturnBook` all looking for a specific book by ID in O(1) time and
easily check for duplicates with `_, exists := l.Books[b.ID]`.

In `bank/bank.go`, `BankAccount` stores history in `Transactions []string` because transactions must keep chronological order and allow repeated operations with identical amounts.
If these collections were swapped, looking up a book by ID in a slice would require a linear loop on every borrow, return, or duplicate check,
while putting transactions in a map would lose their chronological order and require unique keys for every entry.

## 2. Method That Requires a Pointer Receiver

In `bank/bank.go`, `Deposit(amount float64) error` (and `Withdraw`) must have a pointer receiver `(c *BankAccount)` because it modifies `c.Balance` and appends to `c.Transactions`.
With a value receiver `(c BankAccount)`, Go passes a copy of the `BankAccount` struct into `Deposit`,
so `c.Balance += amount` and `append` only update that temporary copy and lost it when the method returns.
I checked this by temporarily changing `(c *BankAccount)` to `(c BankAccount)` on `Deposit`, depositing `100`,
and then choosing `3) Balance` and `4) Transaction history` — the balance was `0.00` and the history printed `No transactions yet`.
Restoring the pointer receiver `(c *BankAccount)` made both `GetBalance()` and `GetTransactions()` reflect the updated account state.

## 3. How `Company.ListEmployees()` Prints Different Employee Types

In `company/company.go`, `Company.Employees` has type `map[uint64]Employee`, where `Employee` is an interface defining `GetDetails() string`.
Both `FullTimeEmployee` and `PartTimeEmployee` implement `Employee` by defining their own `GetDetails() string` methods.
Inside `ListEmployees()`, the loop iterates over `c.Employees` and calls `emp.GetDetails()` on each interface value without checking its concrete type.
At runtime, Go dispatches the call to the concrete method stored inside each `Employee` value,
printing `MonthlySalary` for `FullTimeEmployee` and `HourlyRate * HoursWorked` for `PartTimeEmployee`.

## 4. Change Request: Listing Available Books in Insertion Order

In `library`, `ListAvailableBooks()` currently ranges over `l.Books` (`map[string]Book`), whose iteration order in Go is randomized.
To return available books in the order they were added, I would add an `Order []string` field to the `Library` struct.`.
In `AddBook(b Book) error`, after storing `l.Books[b.ID] = b`, I would record the ID with `l.Order = append(l.Order, b.ID)`.
Then in `ListAvailableBooks() []Book`, I would loop over `for _, id := range l.Order`, fetch `book := l.Books[id]`

## 5. Checkpoint

## Checkpoint – week 2 practice, 17.12.2026

Diyar, SE-2507. Reviewer: Abdrakhman.

### Summary

- Ping-pong: answered 3 card(s) (✓ 2, ~ 1, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 0:20, 0 hint(s) – Borrowed but not saved.
- Change race: How many are out? – 3/3 tests in 0:03.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: books not found
- The least clear name, and why: a lot

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Ping-pong cards I answered

| Card                  | Req. | Topic              | Result | My prediction | Did what A1 asks |
| --------------------- | ---- | ------------------ | ------ | ------------- | ---------------- |
| Which GetDetails?     | C5   | Interfaces         | ✓      | –             | yes              |
| One loop, four shapes | S3   | Interfaces         | ✓      | –             | yes              |
| Lowercase it          | P1   | Packages and names | ✓      | –             | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                          | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                              | ✓      |
| The exact error message when you borrow a book that does not exist.            | book with id ... does not exist                    | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | deposit withdraw                                   | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | by another function shapeName with switch s.(type) | ✓      |
| Key type and value type of the map in Company.                                 | uint64 Employee interface                          | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

changed bank receiver from c to a like account and visual fixes


