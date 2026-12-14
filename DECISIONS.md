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


