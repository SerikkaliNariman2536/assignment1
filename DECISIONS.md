# Implementation Decisions

## 1. Maps and slices
In `library/library.go`, `Library` stores books in a `map[string]Book` because the book ID is what `AddBook`, `BorrowBook`, and `ReturnBook` use to find an entry. With a slice, those methods would have to scan the books to find a matching ID. In `bank/bank.go`, `BankAccount` stores transactions in a `[]Transaction` so that each successful operation can be appended in the order it happened. A map would require a separate key for each transaction and an extra step to display the history in order.

## 2. Pointer receiver
`Deposit` in `bank/bank.go` uses a `*BankAccount` receiver because it updates the account's `Balance` and assigns the updated slice back to `transactions`. A value receiver would copy the account, so those field updates would be lost when the method returned. A simple check is to deposit `100` into a new account, then choose Balance and Transaction history. With the pointer receiver, the balance should be `100.00` and the history should contain one deposit. With a value receiver, the balance should still be `0.00` and the history should be empty.

## 3. Employee interface
In `company/company.go`, `Company` stores both employee types in a `map[uint64]Employee`. `ListEmployees` loops over the map and calls `GetDetails()` through the `Employee` interface. Go calls the method for the concrete type stored in each entry. `FullTimeEmployee.GetDetails()` shows the monthly salary, while `PartTimeEmployee.GetDetails()` shows the hourly rate and hours worked.

## 4. Listing books in insertion order
Go does not guarantee the order of iteration over `Library.books`, so I would add an `insertionOrder []string` field to `Library`. In `AddBook`, I would append the ID to that slice after the duplicate check and the successful insertion into the map. I would change `ListAvailableBooks` to loop through the IDs in `insertionOrder`, look up each book in `books`, and include it only if `IsBorrowed` is false. This keeps lookup by ID and shows available books in the order they were originally added.

## 5. Checkpoint feedback
My partner, Arnur, said the program worked as expected and did not suggest any fixes. During the Shapes exercise, I temporarily added a square with side length `5` to the `[]Shape` in `shapes/shapes.go`. The program printed an area of `25.00` and a perimeter of `20.00` for the new square. I reverted the temporary change after the exercise.

## Checkpoint – week 2 practice, 19.12.2026

Nariman Serikkali, SE-2536. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: did not find the bug, 0 hint(s) – Deposit loses its star.
- Change race: How many are out? – 3/3 tests in 1:33.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | I ran go run ., opened all four menu items, and exited with 0. go vet ./... produced no output.                     |
| 2   | Library errors       | Passed | Adding B1 twice returned "Error: book with ID B1 already exists". Borrowing X9 returned "Error: book X9 not found". |
| 3   | Shapes 3-4-5         | Passed | The 3-4-5 triangle printed area 6.00 and perimeter 12.00.                                                           |
| 4   | Bank edge cases      | Passed | The bank rejected a deposit of 0 and a withdrawal of 150. The history showed only the successful deposit of 100.    |

- The clearest name, and why: ListAvailableBooks clearly says that the method returns only books that are available to borrow.
- The least clear name, and why: The receiver name l in BorrowBook is easy to mistake for the digit 1. The name library would be clearer.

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

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                          | Req. | Topic                 | Result | My prediction                | Did what A1 asks |
| ----------------------------- | ---- | --------------------- | ------ | ---------------------------- | ---------------- |
| The star that does not matter | L3   | Pointer receivers     | ✓      | –                            | yes              |
| A book that is not there      | L4   | Errors and edge cases | ✓      | book with ID X9 doesnt exist | yes              |
| Overdraft                     | B3   | Errors and edge cases | ✓      | Error: insufficient funds    | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                    | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []Transaction                                                                   | ✓      |
| The exact error message when you borrow a book that does not exist.            | Error: book X9 not found                                                                     | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, and RunMenu all use a *BankAccount receiver.                  | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | reflect.TypeOf(figure).Name() gets the concrete type name, and fmt.Printf prints it with %s. | ✓      |
| Key type and value type of the map in Company.                                 | The key type is uint64, and the value type is Employee (map[uint64]Employee).                | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)