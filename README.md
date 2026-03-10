# go-till-now

A collection of Go programs from CS 524 — Principles of Programming Languages. This repository explores Go fundamentals: file I/O, data structures, sorting, and idiomatic Go patterns.

---

## Projects

### 1. [Quarterback Passer Rating](./quarterback-stats/)

Reads quarterback statistics from an input file, computes passer rating and completion percentage for each player, and displays a formatted report sorted alphabetically. Highlights the player with the highest passer rating.

- **Concepts:** File input, structs, slices, sorting, formatted output
- **Input:** `firstname lastname completions attempts yards touchdowns interceptions`
- **Output:** Sorted report with passer rating and completion percentage

### 2. [Student Grade Tracker](./student-grade-tracker/)

Reads student grades from an input file, computes averages and letter grades, and prints a report with the highest and lowest performers.

- **Concepts:** Maps, multiple return values, named return values, variadic functions (`...float64`), error handling, `range` on maps
- **Input:** `firstname lastname score1 score2 score3 score4 score5`
- **Output:** Sorted report with averages, letter grades, and best/worst student

---

## About Go

**Go** (Golang) is an open-source, statically typed, compiled language designed at Google in 2007. It emphasizes simplicity, readability, fast compilation, and strong support for concurrency.

### Why Go?

- **Simple syntax** — minimal keywords, easy to learn
- **Fast compilation** — builds large programs in seconds
- **Built-in concurrency** — goroutines and channels
- **Single binary** — no external runtime dependencies
- **Garbage collected** — memory management without manual allocation

---

## Go vs Java

| Aspect                     | Go                                                       | Java                                                                               |
| -------------------------- | -------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| **Type system**            | Static, structural typing; interfaces implicit           | Static, nominal typing; explicit interface implementation                          |
| **Compilation**            | Compiles to native binary                                | Compiles to bytecode; runs on JVM                                                  |
| **Concurrency**            | Goroutines + channels (CSP-style); built-in `go` keyword | Threads, `java.util.concurrent`, CompletableFuture, virtual threads (Project Loom) |
| **Memory**                 | Garbage collected, no manual allocation                  | Garbage collected, similar model                                                   |
| **Inheritance**            | No classes; composition and interfaces                   | Single inheritance, interfaces                                                     |
| **Error handling**         | Explicit error returns (`value, err`)                    | Exceptions (try/catch)                                                             |
| **Null safety**            | No null; `nil` for pointers/slices/maps                  | `null`; Optional for safer handling                                                |
| **Verbosity**              | Shorter, less boilerplate                                | More verbose (e.g., getters/setters, class wrappers)                               |
| **Imports**                | Unused imports cause compile errors                      | Unused imports typically allowed                                                   |
| **Multiple return values** | Native support                                           | Requires wrapper classes or records                                                |

Go is often chosen for services, CLIs, DevOps tools, and microservices where fast builds and simple concurrency matter. Java remains strong in enterprise apps, Android, and large systems with rich libraries and tooling.
