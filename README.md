# flatratemath-go

Go module for flat-rate vs hourly pricing math on freelance and contract
engagements: the implied hourly rate of a flat quote, the break-even hour
count against an hourly rate, and retainer annualization with cent-rounded
totals.

Part of the [Flat Rate Dev](https://poketdev.com) tool family. Every function
validates its inputs and returns typed errors (`ErrNegative`, `ErrZero`)
instead of negative or nonsensical results.

## Usage

```go
rate, err := flatrate.EffectiveHourly(4800, 60) // $80/hr implied by a $4,800 flat quote
be, err := flatrate.BreakEvenHours(2400, 60)    // 40 billed hours before the flat quote wins
total, err := flatrate.AnnualCost(199.99, 12)   // 2399.88, rounded to whole cents
```

## Install

```
go get github.com/scrapertweeter3-prog/flatratemath-go
```

## Test

```
go test ./...
```

MIT licensed.
