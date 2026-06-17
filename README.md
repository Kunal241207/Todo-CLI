# Todo CLI

A fast, minimal command-line todo manager written in Go. Todos are persisted locally in a `todos.json` file.

## Installation

```bash
git clone https://github.com/Kunal241207/Todo-CLI.git
```

## Usage

```bash
go run . [command]
```

| Command | Description | 
|---|---|
| `go run . -add` | Add a new todo | 
| `go run . -list` | List all todos | 
| `go run . -edit` | Edit a todo by id | 
| `go run . -toggle` | Toggle completion by id | 
| `go run . -del` | Delete a todo by id |

## Example

```bash
$ go run . -add "Buy groceries"
✓ Todo added: #1 Buy groceries

$ go run . -add "Walk the dog"
✓ Todo added: #2 Walk the dog

$ go run . -toggle 1
✓ Todo #1 marked checked

$ go run . -list
 # | Title          | Completed | Created At                    | Completed At
 1 | Buy groceries  | ✅        | Wed, 17 Jun 2026 16:57:13 IST | Wed, 17 Jun 2026 17:00:00 IST
 2 | Walk the dog   | ❌        | Wed, 17 Jun 2026 16:58:22 IST |

$ go run . -edit 2:Walk the cat
✓ Todo #2 updated: Walk the dog → Walk the cat

$ go run . -del 1
✓ Todo deleted: #1 Buy groceries
```

## NOTE

If you run:
```bash
go build -o todo .
```
Then you can use `./todo [command]` instead of `go run . [command]`