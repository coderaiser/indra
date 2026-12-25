# reverse-comparison

> Reverse negated comparison of type checker

## Example

### ❌ Incorrect

```go
CreateTypeChecker(Checks{
    {"+: Args.length -> !", "<", 3},
})
```

### ✅ Correct

```go
CreateTypeChecker(Checks{
    {"+: Args.length", ">=", 3},
})
```

## Configuration

```toml
[match]
"*.go" = { "type-checker/reverse-comparison" = "off" }
```
