# Go Learning Examples

A small collection of Go examples covering basic language features, data structures,
structs, methods, pointers, and bank account operations.

## Prerequisites

- Go 1.23 or later
- A terminal with the Go toolchain available in `PATH`

Verify the installation:

```powershell
go version
```

## Project Structure

| File | Description |
| --- | --- |
| `main.go` | Demonstrates maps, structs, slices, and product methods. |
| `bank.go` | Demonstrates a bank account struct, pointers, deposit, and withdrawal operations. |
| `interfaces.go` | Reserved for interface examples. |
| `go.mod` | Go module definition (`module pggs`). |

## Running the Examples

The repository currently contains two separate `main` functions, so run one example
file at a time. Do not use `go run .` unless duplicate `main` functions are resolved
first.

Run the product example:

```powershell
go run main.go
```

Run the bank account example:

```powershell
go run bank.go
```

## Concepts Covered

### Slices

The examples include:

- Creating slices
- Using `append`
- Reading length and capacity
- Copying slices independently
- Updating slice elements

### Maps

The map example shows:

- Creating a map
- Reading values by key
- Handling missing keys
- Using the comma-ok lookup pattern

### Structs and Methods

The `Employee` and `Product` structs demonstrate field initialization and updates.
Product methods show how to display product information and update a price.

### Pointers and Bank Operations

The `BankAccount` type uses pointer receiver methods so `Deposit` and `Withdraw`
can update the original account:

- Deposits increase the balance.
- Withdrawals decrease the balance.
- Negative or zero withdrawal amounts are rejected.
- Withdrawals larger than the balance are rejected as insufficient funds.

## Example Output

Running `bank.go` produces output similar to:

```text
Account Holder: John Doe
Balance: 5000
Balance after deposit: 7000
Balance after withdrawal: 5500
Current balance after -1000 withdraw: 5500
Insufficient funds
Current balance after 6000 withdraw: 5500
Invalid amount
```

Exact formatting may vary based on the Go toolchain and the example code selected.

## Development

Format source files:

```powershell
gofmt -w *.go
```

Run a specific file:

```powershell
go run bank.go
go run main.go
```