# Implementation Decisions

## 1. Maps and slices

In `library/library.go`, `Library` stores books in a `map[string]Book` because the book ID is what `AddBook`, `BorrowBook`, and `ReturnBook` use to find an entry. With a slice, those methods would have to scan the books to find a matching ID. In `bank/bank.go`, `BankAccount` stores transactions in a `[]Transaction` so that each successful operation can be appended in the order it happened. A map would require a separate key for each transaction and an extra step to display the history in order.

## 2. Pointer receiver

`Deposit` in `bank/bank.go` uses a `*BankAccount` receiver because it updates the account's `Balance` and assigns the updated slice back to `transactions`. A value receiver would copy the account, so those field updates would be lost when the method returned. A simple check is to deposit `100` into a new account, then choose Balance and Transaction history. With the pointer receiver, the balance should be `100.00` and the history should contain one deposit. With a value receiver, the balance should still be `0.00` and the history should be empty.

## 3. Employee interface

In `company/company.go`, `Company` stores both employee types in a `map[uint64]Employee`. `ListEmployees` loops over the map and calls `GetDetails()` through the `Employee` interface. Go calls the method for the concrete type stored in each entry. `FullTimeEmployee.GetDetails()` shows the monthly salary, while `PartTimeEmployee.GetDetails()` shows the hourly rate and hours worked.

## 4. Listing books in insertion order

Go does not guarantee the order of iteration over `Library.books`, so I would add an `insertionOrder []string` field to `Library`. In `AddBook`, I would append the ID to that slice after the duplicate check and the successful insertion into the map. I would change `ListAvailableBooks` to loop through the IDs in `insertionOrder`, look up each book in `books`, and include it only if `IsBorrowed` is false. This keeps lookup by ID and shows available books in the order they were originally added.