# Go Learning Examples

A collection of beginner-friendly Go examples for practicing slices, maps,
structs, methods, pointers, and bank-account operations.

## Requirements

- Go 1.23 or later
- Windows PowerShell or another terminal with `go` available in `PATH`

Check the installed Go version:

```powershell
go version
```

## Getting Started

Clone or download the repository, open a terminal in the repository directory,
and run an example using the file name as described below.

```powershell
git clone <repository-url>
cd golang
```

## Project Structure

| File | Description |
| --- | --- |
| [`main.go`](main.go) | Runs a product example covering structs, slices, and value-receiver methods. |
| [`bank.go`](bank.go) | Demonstrates `BankAccount` operations using pointer-receiver methods. |
| [`interfaces.go`](interfaces.go) | Placeholder file for future interface examples. |
| [`go.mod`](go.mod) | Defines the module as `pggs` and the Go language version. |

## Running the Examples

This repository has one `main` function in `main.go` and another in `bank.go`.
Run only one file at a time:

```powershell
# Product, struct, and slice example
go run main.go

# Bank account and pointer example
go run bank.go
```

> Do not use `go run .` until the two `main` functions are moved into separate
> packages or combined into a single entry point.

## Product Example

`main.go` demonstrates:

- Defining a `Product` struct with scalar fields and a category slice
- Creating struct values
- Reading and updating struct fields
- Appending a value to a slice
- Creating pointer-free, value-receiver methods
- Displaying product details

The `Product` type contains:

- `Id`
- `Name`
- `Price`
- `InStock`
- `Categories`

`Display` prints the product name, price, and stock status. `UpdatePrice`
currently uses a value receiver, so its price change is not retained by the
original `Product` value. Use a pointer receiver when price changes must update
the caller's object.

Example output:

```text
Product Details:  {101 Laptop 1500 true [Electronics Computers]}
Product Details:  {102 Mobile 3500 false [Electronics Mobile Devices]}
Product: Laptop
Price: 2000
In Stock: true
Updated Product Details:  {101 Laptop 2000 true [Electronics Computers]}
```

## Bank Account Example

[`bank.go`](bank.go) demonstrates a `BankAccount` struct and pointer receiver methods.
Pointer receivers allow `Deposit` and `Withdraw` to modify the original account.

Supported behavior:

- `Deposit` adds a positive amount to the balance.
- `Withdraw` subtracts a valid amount from the balance.
- Zero or negative amounts print `Invalid amount`.
- An amount greater than the balance prints `Insufficient funds`.

Example:

```go
account := BankAccount{
    AccountHolder: "John Doe",
    Balance:       5000.00,
}

account.Deposit(2000)
account.Withdraw(1500)
```

## Learning Topics

### Maps

`main.go` includes commented examples for:

- Creating an integer-to-string map
- Reading a missing key
- Checking whether a lookup succeeded with the comma-ok pattern
- Detecting a nil map

### Slices

The source comments show how to:

- Declare and initialize slices
- Append elements
- Read length and capacity
- Copy slices independently
- Modify copied elements

### Structs and Methods

The examples demonstrate struct initialization, field updates, and both display
and mutation behavior in Go methods.

## Development

Format all Go source files:

```powershell
gofmt -w *.go
```

Check for compile issues in a specific example:

```powershell
go run main.go
go run bank.go
```

Run Go's static checks:

```powershell
go vet main.go
go vet bank.go
```