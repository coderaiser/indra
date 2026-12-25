# convert-arrow-to-checker

> Convert function literal to checker

## Example

### ❌ Incorrect

```go
CreateTypeChecker(Checks{
    {"+", func(node ast.Node) bool { return isIdent(node) }},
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
"*.go" = { "type-checker/convert-arrow-to-checker" = "off" }
```
