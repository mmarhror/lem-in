# Lem-in

A **pathfinding and ant movement simulation** in Go based on common 42/`lem-in` project rules.

---

## Features

* Reads input from a single `.txt` file specified as the first CLI argument.
* Parses graph data (ants, rooms, links, start/end markers).
* Computes valid paths from start to end.
* Moves ants through paths and prints step-by-step output.
* Handles invalid inputs with clear error messages.

---

## Usage

```bash
go run . fileName.txt
```

Example with a sample input file:

```bash
go run . sample.txt
```

---

## Project Structure

```
lem-in/
├─ go.mod
├─ main.go
└─ funcs/
   ├─ assign.go        # Ant assignment and path movement
   ├─ logic.go         # Path selection and movement logic
   └─ parse.go         # Input parsing and validation
```

---