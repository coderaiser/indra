# remove-useless-colon

> Remove useless colon of type checker

## Example

### ❌ Incorrect

```go
CreateTypeChecker(Checks{
    {"+:", isIdent},
})
```

### ✅ Correct

```go
CreateTypeChecker(Checks{
    {"+", isIdent},
})
```

## Configuration

```toml
[match]
"*.go" = { "type-checker/remove-useless-colon" = "off" }
```
