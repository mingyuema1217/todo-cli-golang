# Todo CLI

A command-line todo manager built with Go, focusing on clean layered architecture.

## Installation

```bash
git clone https://github.com/mingyuema1217/todo-cli-golang.git
cd todo-cli
go build -o todo .
```

## Usage

### Add a todo
```bash
todo add "learn go"
# Created todo #1: learn go
```

### List all todos
```bash
todo list
# [ ] #1: learn go
# [x] #2: build todo cli
```

### Mark as done
```bash
todo done 1
# Marked todo #1 as done
```

### Delete a todo
```bash
todo delete 2
# Deleted todo #2
```

### Search by keyword
```bash
todo search go
# [ ] #1: learn go
```

## Configuration

By default, todos are saved to `data/todos.json`. To customize the data path, create `~/.todo/config.json`:

```json
{
  "data_path": "/your/custom/path/todos.json"
}
```

## Project Structure

```
todo-cli/
├── cmd/            # CLI commands (cobra)
├── internal/
│   ├── model/      # Todo data structure
│   ├── service/    # Business logic + unit tests
│   ├── store/      # JSON file persistence
│   └── config/     # Configuration loading
└── main.go         # Dependency injection entry point
```

## Run Tests

```bash
go test ./...
```
