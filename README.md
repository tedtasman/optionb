# Option B
*The second best option for creating a CLI in Go*

## What is this?
A Go package to abstract a bit of the work of creating a CLI. The "B" in "Option B" stands for both "second choice" and the bitmask implementation of boolean flags.

## How is this different from Cobra?
[Cobra](https://github.com/spf13/cobra) is Option A: the first best option for creating a CLI in Go. It has more features, more support, and a better developer experience. Option B is built around a philosophy of simplicity in implementation, not use. With Option B you get a tiny dependency and imperative options. In exchange you have to pick up a bit more boilerplate work. If you've ever felt that Cobra is too heavy or declarative flags make you unhappy, try Option B.
