# merge-tuples

> Merge tuple of type checker

## Example

### ❌ Incorrect

```go
CreateTypeChecker(Checks{
    {"+: Fun", isIdent},
})
```

### ✅ Correct

```go
CreateTypeChecker(Checks{
    {"+: Fun -> Ident"},
})
```

## Configuration

```toml
[match]
"*.go" = { "type-checker/merge-tuples" = "off" }
```
